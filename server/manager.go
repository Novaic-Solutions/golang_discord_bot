package server

import (
	"encoding/json"
	"fmt"
	"log"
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
	ListenerChan chan ListenerEvent
	EventHandler chan IncomingEvent
	HeartbeatChan chan HeartbeatEvent
	SendChan chan OutgoingMessage
	ServerChan chan ServerEvent
}

//-------------------------
func NewManager(ctx context.Context, wg *sync.WaitGroup) *Manager {
	token := "MTU2MDQ5NjUzMjIzMzUyNzM4Ng.GNLrWG.vr-8dNThWquA3p5Xc7tDUlVQs_Y_UCrHl3qDb8e"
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
	listenerChan := make(chan ListenerEvent, 1)
	// server manager chan
	serverChan := make(chan ServerEvent, 5)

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
	fmt.Println("CreateConnection: Creating connection to the gateway...")
	//header := http.Header{}
	//header.Add("accept-encoding", "zlib")
	gatewayURL := url
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		log.Println("CreateConnection: Error creating connection:", err)
		return err
	}
	man.Connection = connection
	return nil
}

//------------------------------------------------------------------------------------
//     Resume the connection
//------------------------------------------------------------------------------------
func(man *Manager) Resume() error {
	fmt.Println("Resume: Attempting to resume connection...")

	newConnection, _, err := websocket.DefaultDialer.Dial(man.ResumeUrl, nil)
	if err != nil {
		log.Println("Resume: Error creating new connection:", err)
		return err
	}

	man.Connection = newConnection

	resumePayload := fmt.Sprintf(`{"op":6,"d":{"session_id":"%s","seq":%d,"token":"%s"}}`, man.SessionId, *man.Sequence, man.Token)
	data := []byte(resumePayload)
	sendErr := man.Connection.WriteMessage(websocket.TextMessage, data)

	if sendErr != nil {
		log.Println("Resume: Error sending resume payload:", sendErr)
		return sendErr
	}

	return nil
}

//------------------------------------------------------------------------------------
//     Start Go Routines
//------------------------------------------------------------------------------------
func(serv *Manager) StartGoRoutines() {
	fmt.Println("ServerManager: Starting goroutines...")

	sender := Sender{
		Ctx: serv.Ctx,
		WriteMutex: serv.Mutex,
		Connection: serv.Connection,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}
	listener := Listener{
		Ctx: serv.Ctx,
		Connection: serv.Connection,
		ListenerChan: serv.ListenerChan,
		EventHandler: serv.EventHandler,
		HeartbeatChan: serv.HeartbeatChan,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}
	handler := Handler{
		IncomingEvents: serv.EventHandler,
		Context: serv.Ctx,
	}
	heartbeat := HeartbeatLoop{
		Context: serv.Ctx,
		Sequence: serv.Sequence,
		HeartbeatChan: serv.HeartbeatChan,
		SendChan: serv.SendChan,
	}

	serv.WaitGroup.Go(func() {
		sender.SendMessage()
	})
	fmt.Println("ServerManager: Send message goroutine started.")
	serv.WaitGroup.Go(func() {
		handler.EventHandler()
	})
	fmt.Println("ServerManager: Event handler goroutine started.")
	serv.WaitGroup.Go(func() {
		listener.EventListener()
	})
	fmt.Println("ServerManager: Event listener goroutine started.")
	serv.WaitGroup.Go(func() {
		heartbeat.HeartBeat()
	})
	fmt.Println("ServerManager: Heartbeat goroutine started.")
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
			fmt.Println("ServerManager: Routine stopped:", event.Data.(string))
			totalStops++
		}
	}
}

//------------------------------------------------------------------------------------
//
//------------------------------------------------------------------------------------
func(serv *Manager) Disconnected(serverEvent ServerEvent) error {
	fmt.Println("ServerManager: Disconnected event received.")
	serv.StopRoutines()
	fmt.Println("ServerManager: Routines Stopped.")
 	
	closeErr := serv.Connection.Close()
 	if closeErr != nil {
 		fmt.Println("ServerManager: Error closing connection:", closeErr)
		return closeErr
 	}
	serv.Connection = nil
	serv.Connection = new(websocket.Conn)
	fmt.Println("ServerManager: Connection reset.")

	newSender := Sender{
		Ctx: serv.Ctx,
		WriteMutex: serv.Mutex,
		Connection: serv.Connection,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}
	newListener := Listener{
		Ctx: serv.Ctx,
		Connection: serv.Connection,
		ListenerChan: serv.ListenerChan,
		EventHandler: serv.EventHandler,
		HeartbeatChan: serv.HeartbeatChan,
		SendChan: serv.SendChan,
		ServerChan: serv.ServerChan,
	}

	fmt.Println("ServerManager: New sender and listener created.")

	if serverEvent.Data.(bool) {
		fmt.Println("ServerManager: Attempting to resume connection.")
		err := serv.Resume()
		if err != nil {
			fmt.Println("Error resuming connection:", err)
			return err
		}
		fmt.Println("ServerManager: Restarting Event Listener")
		serv.WaitGroup.Go(func() {
			newListener.EventListener()
		})
		fmt.Println("ServerManager: Event listener goroutine started.")
		serv.WaitGroup.Go(func() {
			newSender.SendMessage()
		})
		fmt.Println("ServerManager: Sender goroutine started.")

	} else {
		fmt.Println("ServerManager: Creating new connection.")
		err := serv.CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
		if err != nil {
			fmt.Println("Error creating connection:", err)
			return err
		}
		fmt.Println("ServerManager: Connection established.")
		fmt.Println("ServerManager: Starting Event Listener and Sender goroutines.")
		serv.WaitGroup.Go(func() {
			newListener.EventListener()
		})
		fmt.Println("ServerManager: Event listener goroutine started.")
		serv.WaitGroup.Go(func() {
			newSender.SendMessage()
		})
		fmt.Println("ServerManager: Sender goroutine started.")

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
			fmt.Println("ServerManager: Server event received:", serverEvent.Type)
			switch serverEvent.Type {

			case 1:
				fmt.Println("ServerManager: Session ID received.")
				serv.SessionId = *serverEvent.Data.(*string)

			case 2:
				fmt.Println("ServerManager: Sequence number received.")
				sequence := serverEvent.Data.(int)
				serv.Sequence = &sequence

			case 3:
				fmt.Println("ServerManager: Resume URL received.")
				serv.ResumeUrl = *serverEvent.Data.(*string) + "?v=10&encoding=json"

			case 4:
				fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
				fmt.Println("ServerManager: Session invalidation received.")
				fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
				err := serv.Disconnected(serverEvent)
				if err != nil {
					fmt.Println("ServerManager: Error handling disconnection:", err)
					serv.Stop()
					return
				}

			default:
				fmt.Println("Unknown server event type:", serverEvent.Type)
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
	
	fmt.Println("ServerManager: Creating connection...")
	// create connection
	err := serv.CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
	if err != nil {
		fmt.Println("ServerManager: Error creating connection:", err)
		return
	}

	//-----------------------------------------
	//			Start Go routines
	//-----------------------------------------
	serv.StartGoRoutines()
	
	fmt.Println("ServerManager: Sending identify event...")
	serv.SendChan <- serv.CreateIdentifyEvent()
	fmt.Println("ServerManager: Identify event sent.")

	serv.ServerManagerLoop()
}
