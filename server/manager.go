package server

import (
	"encoding/json"
	"fmt"
	"context"
	"time"
	"sync"
	"github.com/gorilla/websocket"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)


const (
	UnknownError = 4000
	UnknownOpcode = 4001
	DecodeError = 4002
	NotAuthenticated = 4003
	AuthenticationFailed = 4004
	AlreadyAuthenticated = 4005
	InvalidSeq = 4007
	RateLimited = 4008
	SessionTimedOut = 4009
	InvalidShard = 4010
	ShardingRequired = 4011
	InvalidApiVersion = 4012
	InvalidIntents = 4013
	DisallowedIntents = 4014
)

//---------------
type HelloEvent struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

//-----------------
// type 1 -> session_id
// type 2 -> sequence
// type 3 -> resume_url
// type 4 -> reset
// type 5 -> stopped routine   data -> routine name as string
type ServerEvent struct {
	Type int
	Data any
}

//-------------------------
type Manager struct {
	Connection *websocket.Conn
	Mutex *sync.Mutex
	WaitGroup *sync.WaitGroup
	Ctx context.Context
	Token string
	SessionId string
	Sequence *int
	ResumeUrl string
	LoggerChan chan LoggerEvent
	ListenerChan chan ListenerEvent
	EventHandler chan IncomingEvent
	HeartbeatChan chan HeartbeatEvent
	SendChan chan OutgoingMessage
	ServerChan chan ServerEvent
}

//-------------------------
func NewManager(ctx context.Context, wg *sync.WaitGroup) *Manager {
	token := ""
	sequence := new(int)
	sessionId := ""
	resumeUrl := ""

	writeMutex := new(sync.Mutex)
	// outbound message channel for sending messages to the server
	sendChan := make(chan OutgoingMessage, 100)
	// inbound dispatch events channel
	eventHandler := make(chan IncomingEvent, 100)
	// heartbeat channel
	heartbeatChan := make(chan HeartbeatEvent, 20)
	// listener event channel
	listenerChan := make(chan ListenerEvent, 20)
	// server manager chan
	serverChan := make(chan ServerEvent, 20)

	return &Manager{
		Ctx: ctx,
		Token: token,
		Sequence: sequence,
		SessionId: sessionId,
		ResumeUrl: resumeUrl,
		SendChan: sendChan,
		EventHandler: eventHandler,
		HeartbeatChan: heartbeatChan,
		ListenerChan: listenerChan,
		ServerChan: serverChan,
		Mutex: writeMutex,
		WaitGroup: wg,
		LoggerChan: make(chan LoggerEvent, 100),
	}
}

//------------------------------------------------------------------------------------
//     Check error code
//------------------------------------------------------------------------------------
func CheckErrorCode(err *websocket.CloseError) ServerEvent {
	fmt.Println("CheckErrorCode: Received close error with code:", err.Code)
	switch err.Code {
	case 1006,4000,4001,4002,4003,4005,4007,4008,4009:
		return ServerEvent{Type: 4, Data: true}
	case 4004,4010,4011,4012,4013,4014:
		return ServerEvent{Type: 4, Data: false}
	default:
		return ServerEvent{Type: 4, Data: true}
	}
}

//------------------------------------------------------------------------------------
//     Send Identify payload to the server to authenticate the connection
//------------------------------------------------------------------------------------
func(man *Manager) CreateIdentifyEvent() OutgoingMessage {
	botToken := fmt.Sprintf("Bot %s", man.Token)
	properties := events.IdentifyConnection{
		Os:      "linux",
		Browser: "disco",
		Device:  "disco",	
	}
	intents := 53608447
	// Construct and send the Identify payload to the server
	identityPayload := events.SendIdentify{
		Token: &botToken,
		Properties: &properties,
		Intents: &intents,
	}

	identBytes, _ := json.Marshal(identityPayload)
	var rawBytes json.RawMessage = json.RawMessage(identBytes)
	payload := GatewayPayload{
		Op: 2,
		D:  &rawBytes,
	}
	payloadBytes, _ := json.Marshal(payload)
	
	identityMessage := OutgoingMessage{
		Type:   "Identify",
		Data: payloadBytes,
	}
	return identityMessage
}

//------------------------------------------------------------------------------------
//     Make a new connection object to the server
//------------------------------------------------------------------------------------
func(man *Manager) CreateConnection(url string) error {
	man.Log("INFO", "CreateConnection: Creating connection to the gateway...")

	gatewayURL := url
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		man.Log("ERROR", fmt.Sprintf("CreateConnection: Error creating connection: %v", err))
		return err
	}
	man.Connection = connection
	return nil
}

//------------------------------------------------------------------------------------
//     Resume the connection
//------------------------------------------------------------------------------------
func(man *Manager) Resume() error {
	man.Log("INFO", "Resume: Attempting to resume connection...")

	newConnection, _, err := websocket.DefaultDialer.Dial(man.ResumeUrl, nil)
	if err != nil {
		man.Log("ERROR", fmt.Sprintf("Resume: Error creating new connection: %v", err))
		return err
	}

	man.Connection = newConnection

	resumePayload := fmt.Sprintf(`{"op":6,"d":{"session_id":"%s","seq":%d,"token":"%s"}}`, man.SessionId, *man.Sequence, man.Token)
	data := []byte(resumePayload)
	sendErr := man.Connection.WriteMessage(websocket.TextMessage, data)

	if sendErr != nil {
		man.Log("ERROR", fmt.Sprintf("Resume: Error sending resume payload: %v", sendErr))	
		return sendErr
	}

	return nil
}


func(serv *Manager) Log(level, message string) {
	serv.LoggerChan <- LoggerEvent{
		Level:   level,
		Message: message,
	}
}

//------------------------------------------------------------------------------------
//     Start Go Routines
//------------------------------------------------------------------------------------
func(serv *Manager) StartGoRoutines() {
	serv.Log("INFO", "ServerManager: Starting goroutines...")

	logger := NewLogger(serv.Ctx, serv.LoggerChan)

	sender := Sender{
		Ctx: serv.Ctx,
		WriteMutex: serv.Mutex,
		Connection: serv.Connection,
		LoggerChan: serv.LoggerChan,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}
	listener := Listener{
		Ctx: serv.Ctx,
		Connection: serv.Connection,
		LoggerChan: serv.LoggerChan,
		ListenerChan: serv.ListenerChan,
		EventHandler: serv.EventHandler,
		HeartbeatChan: serv.HeartbeatChan,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}
	handler := Handler{
		IncomingEvents: serv.EventHandler,
		Context: serv.Ctx,
		LoggerChan: serv.LoggerChan,
	}
	heartbeat := HeartbeatLoop{
		Context: serv.Ctx,
		Sequence: serv.Sequence,
		HeartbeatChan: serv.HeartbeatChan,
		ServerChan: serv.ServerChan,
		SendChan: serv.SendChan,
		LoggerChan: serv.LoggerChan,
	}

	serv.WaitGroup.Go(func() {
		logger.StartLogging()
	})
	serv.Log("INFO", "ServerManager: Logger goroutine started.")

	serv.WaitGroup.Go(func() {
		sender.SendMessage()
	})
	serv.Log("INFO", "ServerManager: Send message goroutine started.")
	serv.WaitGroup.Go(func() {
		handler.EventHandler()
	})
	serv.Log("INFO", "ServerManager: Event handler goroutine started.")
	serv.WaitGroup.Go(func() {
		listener.EventListener()
	})
	serv.Log("INFO", "ServerManager: Event listener goroutine started.")
	serv.WaitGroup.Go(func() {
		heartbeat.HeartBeat()
	})
	serv.Log("INFO", "ServerManager: Heartbeat goroutine started.")
}

//------------------------------------------------------------------------------------
//			Send Stop Events to Routines
//------------------------------------------------------------------------------------
func(serv *Manager) StopRoutines() {
	serv.HeartbeatChan <- HeartbeatEvent{Type: 3} // stop heartbeat
	serv.ListenerChan <- ListenerEvent{Type: 1}  // stop listener
	serv.SendChan <- OutgoingMessage{Type: "cancel"}

	totalStops := 0

	for totalStops < 3 {
		event := <-serv.ServerChan
		if event.Type == 5 {
			serv.Log("INFO", fmt.Sprintf("ServerManager: Routine stopped: %s", event.Data.(string)))
			totalStops++
		}
	}
}

//------------------------------------------------------------------------------------
//
//------------------------------------------------------------------------------------
func(serv *Manager) Disconnected(serverEvent ServerEvent) error {
	serv.Log("INFO", "ServerManager: Disconnected event received.")
	serv.StopRoutines()
	serv.Log("INFO", "ServerManager: Routines Stopped.")
 	
	closeErr := serv.Connection.Close()
 	if closeErr != nil {
 		serv.Log("ERROR", fmt.Sprintf("ServerManager: Error closing connection: %v", closeErr))
		return closeErr
 	}
	serv.Connection = nil
	serv.Connection = new(websocket.Conn)
	serv.Log("INFO", "ServerManager: Connection reset.")

	newSender := Sender{
		Ctx: serv.Ctx,
		WriteMutex: serv.Mutex,
		Connection: serv.Connection,
		LoggerChan: serv.LoggerChan,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}
	newListener := Listener{
		Ctx: serv.Ctx,
		Connection: serv.Connection,
		LoggerChan: serv.LoggerChan,
		ListenerChan: serv.ListenerChan,
		EventHandler: serv.EventHandler,
		HeartbeatChan: serv.HeartbeatChan,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}

	serv.Log("INFO", "ServerManager: New sender and listener created.")

	if serverEvent.Data.(bool) {
		serv.Log("INFO", "ServerManager: Attempting to resume connection.")
		err := serv.Resume()
		if err != nil {
			serv.Log("ERROR", fmt.Sprintf("Error resuming connection: %v", err))
			return err
		}
		serv.Log("INFO", "ServerManager: Restarting Event Listener")
		serv.WaitGroup.Go(func() {
			newListener.EventListener()
		})
		serv.Log("INFO", "ServerManager: Event listener goroutine started.")
		serv.WaitGroup.Go(func() {
			newSender.SendMessage()
		})
		serv.Log("INFO", "ServerManager: Sender goroutine started.")

	} else {
		serv.Log("INFO", "ServerManager: Creating new connection.")
		err := serv.CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
		if err != nil {
			serv.Log("ERROR", fmt.Sprintf("Error creating connection: %v", err))
			return err
		}
		serv.Log("INFO", "ServerManager: Connection established.")
		serv.Log("INFO", "ServerManager: Starting Event Listener and Sender goroutines.")
		serv.WaitGroup.Go(func() {
			newListener.EventListener()
		})
		serv.Log("INFO", "ServerManager: Event listener goroutine started.")
		serv.WaitGroup.Go(func() {
			newSender.SendMessage()
		})
		serv.Log("INFO", "ServerManager: Sender goroutine started.")

		identEvent := serv.CreateIdentifyEvent()
		serv.SendChan <- identEvent
	}
	return nil
}

//------------------------------------------------------------------------------------
//     Stop
//------------------------------------------------------------------------------------
func(serv *Manager) Stop() {

	close(serv.ServerChan)
	close(serv.SendChan)
	close(serv.EventHandler)
	close(serv.HeartbeatChan)
	close(serv.ListenerChan)
	close(serv.LoggerChan)
	serv.Connection.Close()
	serv.WaitGroup.Done()
}

//------------------------------------------------------------------------------------
//     Server manager loop
//------------------------------------------------------------------------------------
func(serv *Manager) ServerManagerLoop() {
	for {
		select {

		case serverEvent := <-serv.ServerChan:
			serv.Log("INFO", fmt.Sprintf("ServerManager: Server event received: %v", serverEvent.Type))
			switch serverEvent.Type {

			case 1:
				serv.Log("INFO", "ServerManager: Session ID received.")
				serv.SessionId = *serverEvent.Data.(*string)

			case 2:
				serv.Log("INFO", "ServerManager: Sequence number received.")
				sequence := serverEvent.Data.(int)
				serv.Sequence = &sequence

			case 3:
				serv.Log("INFO", "ServerManager: Resume URL received.")
				serv.ResumeUrl = *serverEvent.Data.(*string) + "?v=10&encoding=json"

			case 4:
				serv.Log("INFO", "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
				serv.Log("INFO", "ServerManager: Session invalidation received.")
				serv.Log("INFO", "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
				err := serv.Disconnected(serverEvent)
				if err != nil {
					serv.Log("ERROR", fmt.Sprintf("ServerManager: Error handling disconnection: %v", err))
					serv.Stop()
					return
				}

			default:
				serv.Log("WARNING", fmt.Sprintf("Unknown server event type: %v", serverEvent.Type))
			}

		case <-serv.Ctx.Done():
			serv.Stop()
			return

		default:
			time.Sleep(40*time.Millisecond)
		}
	}
}

//------------------------------------------------------------------------------------
//	   Manages the loops and the connection object
//------------------------------------------------------------------------------------
func(serv *Manager) ServerManager() {
	
	serv.Log("INFO", "ServerManager: Creating connection...")
	// create connection
	err := serv.CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
	if err != nil {
		serv.Log("ERROR", fmt.Sprintf("ServerManager: Error creating connection: %v", err))
		return
	}

	//-----------------------------------------
	//			Start Go routines
	//-----------------------------------------
	serv.StartGoRoutines()
	
	serv.Log("INFO", "ServerManager: Sending identify event...")
	serv.SendChan <- serv.CreateIdentifyEvent()
	serv.Log("INFO", "ServerManager: Identify event sent.")

	serv.ServerManagerLoop()
}
