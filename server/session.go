package server

import (
	"sync"
	"time"
	"fmt"
	"encoding/json"

	"errors"
	"sync/atomic"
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
	SendChannel chan OutgoingMessage

	Sequence *int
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
func(sesh *Session) OpenWS() error {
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

	sequence := atomic.LoadInt32(&sesh.status)

	var gateway string
	// Get the gateway to use for the Websocket connection
	if sequence != 0 && sesh.SessionID != "" && sesh.ResumeGatewayUrl != "" {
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
	mt, message, err := sesh.Conn.ReadMessage()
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

	var h helloOp
	if err = json.Unmarshal(message, &h); err != nil {
		err = fmt.Errorf("error unmarshalling helloOp, %s", err)
		return err
	}

	//------------------------------------------------------
	// Now we send either an Op 2 Identity 
	// if this is a brand new
	// connection or Op 6 Resume if we are resuming 
	// an existing connection.
	//------------------------------------------------------
	if sesh.SessionID == "" && sequence == 0 {
		// Send Op 2 Identity Packet
		err = sesh.identify()
		if err != nil {
			err = fmt.Errorf("error sending identify packet to gateway, %s, %s", sesh.Gateway, err)
			return err
		}
	} else {
		// Send Op 6 Resume Packet
		p := resumePacket{}
		p.Op = 6
		p.Data.Token = sesh.Token
		p.Data.SessionID = sesh.SessionID
		p.Data.Sequence = sequence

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
	mt, m, err = sesh.wsConn.ReadMessage()
	if err != nil {
		return err
	}
	e, err = s.onEvent(mt, m)
	if err != nil {
		return err
	}
	if e.Type != `READY` && e.Type != `RESUMED` {
		// This is not fatal, but it does not follow their API documentation.
		s.log(LogWarning, "Expected READY/RESUMED, instead got:\n%#v\n", e)
	}
	s.log(LogInformational, "First Packet:\n%#v\n", e)

	s.log(LogInformational, "We are now connected to Discord, emitting connect event")
	s.handleEvent(connectEventType, &Connect{})

	//------------------------------------------------------
	// A VoiceConnections map is a hard requirement for Voice.
	// XXX: can this be moved to when opening a voice connection?
	//------------------------------------------------------
	if s.VoiceConnections == nil {
		s.log(LogInformational, "creating new VoiceConnections map")
		s.VoiceConnections = make(map[string]*VoiceConnection)
	}

	//------------------------------------------------------
	// Create listening chan outside of listen, as it needs to happen inside the
	// mutex lock and needs to exist before calling heartbeat and listen
	// go rountines.
	//------------------------------------------------------
	s.listening = make(chan interface{})

	//------------------------------------------------------v
	// Start sending heartbeats and reading messages from Discord.
	//------------------------------------------------------
	go s.heartbeat(s.wsConn, s.listening, h.HeartbeatInterval)
	go s.listen(s.wsConn, s.listening)

	s.log(LogInformational, "exiting")
	return nil



}