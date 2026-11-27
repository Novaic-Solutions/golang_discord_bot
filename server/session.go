package server

import (
	"sync"
	"time"
	"fmt"
	"encoding/json"

	"errors"
	"github.com/gorilla/websocket"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)


var ErrWSAlreadyOpen = errors.New("web socket already opened")

var ErrWSNotFound = errors.New("no websocket connection exists")

var ErrWSShardBounds = errors.New("ShardID must be less than ShardCount")


type Session struct {
	sync.RWMutex

	Token string
	ShouldReconnectOnError bool

	Identify events.SendIdentify

	status int32

	LastHeartbeatAck time.Time
	NextHeartbeatInterval time.Time

	Dialer *websocket.Dialer
	Conn   *websocket.Conn

	LoggerChannel chan LoggerEvent
	HandlerChannel chan IncomingEvent
	ListenerChannel chan interface{}
	SendChannel chan OutgoingMessage

	Sequence int
	ResumeGatewayUrl string
	Gateway string
	SessionID string
	socketMutex sync.Mutex
}

type heartbeatOp struct {
	Op   int   `json:"op"`
	Data int64 `json:"d"`
}

type helloOp struct {
	HeartbeatInterval time.Duration `json:"heartbeat_interval"`
}

type ResumeEvent struct {
	Op   int `json:"op"`
	Data struct {
		Token     string `json:"token"`
		SessionID string `json:"session_id"`
		Sequence  int  `json:"seq"`
	} `json:"d"`
}


//-----------------------------------------------------------------------------
//      Send log event
//-----------------------------------------------------------------------------
func(sesh *Session) SendLogEvent(level, message string) {
	sesh.LoggerChannel <- LoggerEvent{
		Level:   level,
		Message: message,
	}
}

//-----------------------------------------------------------------------------
//      Create a websocket connection to Discord
//      See: https://discord.com/developers/docs/topics/gateway#connecting
//-----------------------------------------------------------------------------
func(sesh *Session) OpenWS(wg *sync.WaitGroup) error {
	sesh.SendLogEvent("info", "Opening WebSocket connection")

	var err error

	//------------------------------------------------------
	// Prevent Open or other major Session functions from
	// being called while Open is still running.
	//------------------------------------------------------
	sesh.Lock()
	defer sesh.Unlock()

	//------------------------------------------------------
	// Check if a WebSocket connection already exists
	//------------------------------------------------------
	if sesh.Conn != nil {
		return ErrWSAlreadyOpen
	}

	var gateway string
	// Get the gateway to use for the Websocket connection
	if sesh.Sequence != 0 && sesh.SessionID != "" && sesh.ResumeGatewayUrl != "" {
		sesh.SendLogEvent("debug", "using resume gateway "+sesh.ResumeGatewayUrl)
		gateway = sesh.ResumeGatewayUrl
	} else {
		if sesh.Gateway == "" {
			sesh.Gateway = "wss://gateway.discord.gg/?v=10&encoding=json"
		}

		gateway = sesh.Gateway
	}

	gateway += "?v=10&encoding=json"

	//------------------------------------------------------
	// Connect to the WebSocket
	//------------------------------------------------------
	sesh.SendLogEvent("info", "Connecting to Gateway")
	sesh.Conn, _, err = sesh.Dialer.Dial(gateway, nil)
	if err != nil {
		sesh.SendLogEvent("error", "Failed to connect to Gateway: "+err.Error())
		sesh.Gateway = ""
		sesh.Conn = nil
		return err
	}

	sesh.SendLogEvent("info", "Successfully connected to Gateway")

	//------------------------------------------------------
	// Set close handler for the WebSocket connection
	//------------------------------------------------------
	sesh.Conn.SetCloseHandler(func(code int, text string) error {
		return nil
	})

	//------------------------------------------------------
	// Defer function that will close and clean up 
	// the websocket should an error occurs
	//------------------------------------------------------
	defer func() {
		if err != nil {
			sesh.Conn.Close()
			sesh.Conn = nil
		}
	}()

	//------------------------------------------------------
	// The first response from Discord 
	// should be an Op 10 (Hello) Packet.
	// When processed by onEvent the heartbeat 
	// goroutine will be started.
	//------------------------------------------------------
	_, message, err := sesh.Conn.ReadMessage()
	if err != nil {
		return err
	}

	eventObj, err := sesh.OnEvent(message)
	if err != nil {
		return err
	}
	if eventObj.Op != 10 {
		err = fmt.Errorf("expecting Op 10, got Op %d instead", eventObj.Op)
		return err
	}
	sesh.SendLogEvent("info", "Op 10 Hello Packet received from Discord")
	sesh.LastHeartbeatAck = time.Now().UTC()

	var helloEvent helloOp
	if err = json.Unmarshal(message, &helloEvent); err != nil {
		err = fmt.Errorf("error unmarshalling helloOp, %s", err)
		return err
	}

	//------------------------------------------------------
	// Now we send either an Op 2 Identity 
	// if this is a brand new
	// connection or Op 6 Resume if we are resuming 
	// an existing connection.
	//------------------------------------------------------
	if sesh.SessionID == "" && sesh.Sequence == 0 {
		// Send Op 2 Identity Packet
		err = sesh.identify()
		if err != nil {
			err = fmt.Errorf("error sending identify packet to gateway, %s, %s", sesh.Gateway, err)
			return err
		}
	} else {
		// Send Op 6 Resume Packet
		p := ResumeEvent{}
		p.Op = 6
		p.Data.Token = sesh.Token
		p.Data.SessionID = sesh.SessionID
		p.Data.Sequence = sesh.Sequence

		sesh.SendLogEvent("info", "sending resume packet to gateway")
		sesh.Lock()
		err = sesh.Conn.WriteJSON(p)
		sesh.Unlock()
		if err != nil {
			err = fmt.Errorf("error sending gateway resume packet, %s, %s", sesh.Gateway, err)
			return err
		}
	}

	//------------------------------------------------------
	// Now Discord should send us a READY or RESUMED packet.
	//------------------------------------------------------
	_, message, err = sesh.Conn.ReadMessage()
	if err != nil {
		return err
	}

	event, err := sesh.OnEvent(message)
	if err != nil {
		return err
	}

	if event.T != "READY" && event.T != "RESUMED" {
		// This is not fatal, but it does not follow their API documentation.
		sesh.SendLogEvent("warning", fmt.Sprintf("Expected READY/RESUMED, instead got:\n%#v\n", event))
	} else {
		readyEvent := new(events.ReadyEvent)
		err = json.Unmarshal([]byte(*event.D), &readyEvent)
		if err != nil {
			sesh.SendLogEvent("error", fmt.Sprintf("Error unmarshaling READY event: %v", err))
		}
	}
	sesh.SendLogEvent("info", fmt.Sprintf("First Packet:\n%#v\n", event))

	sesh.SendLogEvent("info", "We are now connected to Discord, emitting connect event")

	//------------------------------------------------------
	// Create listening chan outside of listen, as it needs to happen inside the
	// mutex lock and needs to exist before calling heartbeat and listen
	// go rountines.
	//------------------------------------------------------
	sesh.ListenerChannel = make(chan interface{})

	//------------------------------------------------------v
	// Start sending heartbeats and reading messages from Discord.
	//------------------------------------------------------
	wg.Go(func() {
		sesh.heartbeat(sesh.Conn, sesh.ListenerChannel, helloEvent.HeartbeatInterval)
	})

	wg.Go(func() {
		sesh.listen(sesh.Conn, sesh.ListenerChannel)
	})

	sesh.SendLogEvent("info", "exiting")
	return nil
}

//-----------------------------------------------------------------------------------
// listen polls the websocket connection for events, it will stop when the
// listening channel is closed, or an error occurs.
//-----------------------------------------------------------------------------------
func (sesh *Session) listen(wsConn *websocket.Conn, listening <-chan interface{}) {

	sesh.SendLogEvent("info", "Listen() called")

	for {

		messageType, message, err := wsConn.ReadMessage()

		if err != nil {

			// Detect if we have been closed manually. If a Close() has already
			// happened, the websocket we are listening on will be different to
			// the current session. because its recreated when open is called.
			sesh.RLock()
			sameConnection := sesh.Conn == wsConn
			sesh.RUnlock()

			if sameConnection {

				sesh.SendLogEvent("warning", fmt.Sprintf("error reading from gateway %s websocket, %s", sesh.Gateway, err))
				// There has been an error reading, close the websocket so that
				// OnDisconnect event is emitted.
				err := sesh.Close()
				if err != nil {
					sesh.SendLogEvent("warning", fmt.Sprintf("error closing session connection, %s", err))
				}

				sesh.SendLogEvent("info", "calling reconnect() now")
				sesh.reconnect()
			}

			return
		}

		select {

		case <-listening:
			return

		default:
			sesh.onEvent(messageType, message)

		}
	}
}

//-----------------------------------------------------------------------------------
// heartbeat sends regular heartbeats to Discord so it knows the client
// is still connected.  If you do not send these heartbeats Discord will
// disconnect the websocket connection after a few seconds.
//-----------------------------------------------------------------------------------
func (s *Session) heartbeat(wsConn *websocket.Conn, listening <-chan interface{}, heartbeatIntervalMsec time.Duration) {

	s.log(LogInformational, "called")

	if listening == nil || wsConn == nil {
		return
	}

	var err error
	ticker := time.NewTicker(heartbeatIntervalMsec * time.Millisecond)
	defer ticker.Stop()

	for {
		s.RLock()
		last := s.LastHeartbeatAck
		s.RUnlock()
		sequence := atomic.LoadInt64(s.sequence)
		s.log(LogDebug, "sending gateway websocket heartbeat seq %d", sequence)
		s.wsMutex.Lock()
		s.LastHeartbeatSent = time.Now().UTC()
		err = wsConn.WriteJSON(heartbeatOp{1, sequence})
		s.wsMutex.Unlock()
		if err != nil || time.Now().UTC().Sub(last) > (heartbeatIntervalMsec*FailedHeartbeatAcks) {
			if err != nil {
				s.log(LogError, "error sending heartbeat to gateway %s, %s", s.gateway, err)
			} else {
				s.log(LogError, "haven't gotten a heartbeat ACK in %v, triggering a reconnection", time.Now().UTC().Sub(last))
			}
			s.Close()
			s.reconnect()
			return
		}
		s.Lock()
		s.DataReady = true
		s.Unlock()

		select {
		case <-ticker.C:
			// continue loop and send heartbeat
		case <-listening:
			return
		}
	}
}



//-----------------------------------------------------------------------------------------------------
func (sesh *Session) identify() error {
	sesh.SendLogEvent("debug", "Identify() Called")

	botToken := fmt.Sprintf("Bot %s", sesh.Token)
	properties := events.IdentifyConnection{
		Os:      "linux",
		Browser: "disco",
		Device:  "disco",	
	}

	// Construct and send the Identify payload to the server
	identityPayload := events.SendIdentify{
		Token: botToken,
		Properties: properties,
		Intents: 53608447,
	}

	identBytes, _ := json.Marshal(identityPayload)
	var rawBytes json.RawMessage = json.RawMessage(identBytes)
	payload := GatewayPayload{
		Op: 2,
		D:  &rawBytes,
	}
	//payloadBytes, _ := json.Marshal(payload)

	// TODO: This is a temporary block of code to help
	// maintain backwards compatibility
	if sesh.Token != "" && sesh.Identify.Token == "" {
		sesh.Identify.Token = sesh.Token
	}
	// Send Identify packet to Discord

	//sesh.SendLogEvent("debug", "Identify Packet: \n%#v", payload)
	sesh.socketMutex.Lock()
	err := sesh.Conn.WriteJSON(payload)
	sesh.socketMutex.Unlock()

	return err
}