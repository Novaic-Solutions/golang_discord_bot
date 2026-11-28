package server

import (
	"sync"
	"time"
	"fmt"
	"encoding/json"
	"sync/atomic"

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

	Sequence *int64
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
		Sequence  int64  `json:"seq"`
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
	if *sesh.Sequence != 0 && sesh.SessionID != "" && sesh.ResumeGatewayUrl != "" {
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
	if sesh.SessionID == "" && *sesh.Sequence == 0 {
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
		p.Data.Sequence = *sesh.Sequence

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

// FailedHeartbeatAcks is the Number of heartbeat intervals to wait until forcing a connection restart.
const FailedHeartbeatAcks time.Duration = 5 * time.Millisecond
//-----------------------------------------------------------------------------------
// heartbeat sends regular heartbeats to Discord so it knows the client
// is still connected.  If you do not send these heartbeats Discord will
// disconnect the websocket connection after a few seconds.
//-----------------------------------------------------------------------------------
func (sesh *Session) heartbeat(wsConn *websocket.Conn, listening <-chan interface{}, heartbeatIntervalMsec time.Duration) {

	sesh.SendLogEvent("info", "Heartbeat called")

	if listening == nil || wsConn == nil {
		return
	}

	var err error
	ticker := time.NewTicker(heartbeatIntervalMsec * time.Millisecond)
	defer ticker.Stop()

	for {
		sesh.RLock()
		last := sesh.LastHeartbeatAck
		sesh.RUnlock()
		sequence := atomic.LoadInt64(sesh.Sequence)
		sesh.SendLogEvent("debug", fmt.Sprintf("sending gateway websocket heartbeat seq %d", sequence))
		sesh.socketMutex.Lock()
		sesh.LastHeartbeatAck = time.Now().UTC()
		err = wsConn.WriteJSON(heartbeatOp{1, sequence})
		sesh.socketMutex.Unlock()
		if err != nil || time.Now().UTC().Sub(last) > (heartbeatIntervalMsec*FailedHeartbeatAcks) {
			if err != nil {
				sesh.SendLogEvent("error", fmt.Sprintf("Heartbeat: error sending heartbeat to gateway %s, %s", sesh.Gateway, err))
			} else {
				sesh.SendLogEvent("error", fmt.Sprintf("Heartbeat: haven't gotten a heartbeat ACK in %v, triggering a reconnection", time.Now().UTC().Sub(last)))
			}
			sesh.Close()
			sesh.reconnect()
			return
		}

		select {
		case <-ticker.C:
			// continue loop and send heartbeat
		case <-listening:
			return
		}
	}
}

//-----------------------------------------------------------------------------------------------------
// reconnect attempts to re-establish a connection to the Discord gateway.
// It will retry with exponential backoff until it either succeeds or is
// no longer allowed to reconnect.
//-----------------------------------------------------------------------------------------------------
func (sesh *Session) reconnect() {

	sesh.SendLogEvent("info", "called")

	var err error

	if sesh.ShouldReconnectOnError {

		wait := time.Duration(1)

		for {
			sesh.SendLogEvent("info", "trying to reconnect to gateway")

			err = sesh.Open()
			if err == nil {
				sesh.SendLogEvent("info", "successfully reconnected to gateway")

				// I'm not sure if this is actually needed.
				// if the gw reconnect works properly, voice should stay alive
				// However, there seems to be cases where something "weird"
				// happens.  So we're doing this for now just to improve
				// stability in those edge cases.
				if sesh.ShouldReconnectVoiceOnSessionError {
					sesh.RLock()
					defer sesh.RUnlock()
					for _, v := range sesh.VoiceConnections {

						sesh.SendLogEvent("info", fmt.Sprintf("reconnecting voice connection to guild %s", v.GuildID))
						go v.reconnect()

						// This is here just to prevent violently spamming the
						// voice reconnects
						time.Sleep(1 * time.Second)
					}
				}
				return
			}

			// Certain race conditions can call reconnect() twice. If this happens, we
			// just break out of the reconnect loop
			if err == ErrWSAlreadyOpen {
				sesh.SendLogEvent("info", "Websocket already exists, no need to reconnect")
				return
			}

			sesh.SendLogEvent("error", fmt.Sprintf("error reconnecting to gateway, %s", err))

			<-time.After(wait * time.Second)
			wait *= 2
			if wait > 600 {
				wait = 600
			}
		}
	}
}

//-----------------------------------------------------------------------------------------------------
// Close closes a websocket and stops all listening/heartbeat goroutines.
// TODO: Add support for Voice WS/UDP
//-----------------------------------------------------------------------------------------------------
func (sesh *Session) Close() error {
	return sesh.CloseWithCode(websocket.CloseNormalClosure)
}

//-----------------------------------------------------------------------------------------------------
// CloseWithCode closes a websocket using the provided closeCode and stops all
// listening/heartbeat goroutines.
// TODO: Add support for Voice WS/UDP connections
//-----------------------------------------------------------------------------------------------------
func (sesh *Session) CloseWithCode(closeCode int) (err error) {

	sesh.SendLogEvent("info", "called")
	sesh.Lock()
	

	if sesh.listening != nil {
		sesh.SendLogEvent("info", "Closing: closing listening channel")
		close(sesh.listening)
			sesh.listening = nil
		}
		
	// TODO: Close all active Voice Connections too
	// this should force stop any reconnecting voice channels too

	if sesh.wsConn != nil {

		sesh.SendLogEvent("info", "Closing: sending close frame")
		// To cleanly close a connection, a client should send a close
		// frame and wait for the server to close the connection.
		sesh.wsMutex.Lock()
		err := sesh.wsConn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(closeCode, ""))
		sesh.wsMutex.Unlock()
		if err != nil {
			sesh.SendLogEvent("info", fmt.Sprintf("Closing: error closing websocket, %s", err))
		}

		// TODO: Wait for Discord to actually close the connection.
		time.Sleep(1 * time.Second)

		sesh.SendLogEvent("info", "Closing: closing gateway websocket")
		err = sesh.wsConn.Close()
		if err != nil {
			sesh.SendLogEvent("info", fmt.Sprintf("Closing: error closing websocket, %s", err))
		}

		sesh.wsConn = nil
	}

	sesh.Unlock()

	sesh.SendLogEvent("info", "Closing: emit disconnect event")
	sesh52.handleEvent(disconnectEventType, &Disconnect{})

	return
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