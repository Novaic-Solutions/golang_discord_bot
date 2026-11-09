package server

import (
	"encoding/json"
	"fmt"
	"log"
	"context"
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
type ServerEvent struct {
	Type int
	Data any
}

//-------------------------
type Manager struct {
	Connection *websocket.Conn
	Mutex sync.Mutex
	WaitGroup sync.WaitGroup
	Ctx context.Context
	Token string
	SessionId string
	Sequence *int
	ResumeUrl string
	ListenerChan <-chan ListenerEvent
	EventHandler chan<- IncomingEvent
	HeartbeatChan chan<- HeartbeatEvent
	SendChan chan<- OutgoingMessage
	ServerChan chan<- ServerEvent
}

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
		Mutex: *writeMutex,
		WaitGroup: *wg,
	}
}


//------------------------------------------------------------------------------------
//     Make a new connection object to the server
//------------------------------------------------------------------------------------
func CreateConnection(url string) (*websocket.Conn, error) {
	fmt.Println("CreateConnection: Creating connection to the gateway...")

	gatewayURL := url
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		log.Println("CreateConnection: Error creating connection:", err)
		return nil, err
	}

	return connection, nil
}

//------------------------------------------------------------------------------------
//     Resume the connection
//------------------------------------------------------------------------------------
func Resume(resumeUrl string, sessionId string, sequence *int, token string) (*websocket.Conn, error) {
	fmt.Println("Resume: Attempting to resume connection...")

	newConnection, _, err := websocket.DefaultDialer.Dial(resumeUrl, nil)
	if err != nil {
		log.Println("Resume: Error creating new connection:", err)
		return nil, err
	}

	resumePayload := fmt.Sprintf(`{"op":6,"d":{"session_id":"%s","seq":%d,"token":"%s"}}`, sessionId, *sequence, token)
	data := []byte(resumePayload)
	sendErr := newConnection.WriteMessage(websocket.TextMessage, data)
	
	if sendErr != nil {
		log.Println("Resume: Error sending resume payload:", sendErr)
		return nil, sendErr
	}
	return newConnection, nil
}

//------------------------------------------------------------------------------------
//     Check error code
//------------------------------------------------------------------------------------
func CheckErrorCode(err *websocket.CloseError) ServerEvent {
	fmt.Println("CheckErrorCode: Received close error with code:", err.Code)
	switch err.Code {
	case 4000,4001,4002,4003,4005,4007,4008,4009:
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
func CreateIdentifyEvent(token string) OutgoingMessage {
	botToken := fmt.Sprintf("Bot %s", token)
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
func(man *Manager) CreateConnection(url string) (error) {
	fmt.Println("CreateConnection: Creating connection to the gateway...")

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
func(man *Manager) Resume() (error) {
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
//     Server manager loop
//	   Manages the loops and the connection object
//------------------------------------------------------------------------------------
func(serv *Manager) ServerManager() {
	

	fmt.Println("ServerManager: Creating connection...")
	// create connection
	err := serv.CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
	if err != nil {
		fmt.Println("ServerManager: Error creating connection:", err)
	}

	//-----------------------------------------
	//			Start Go routines
	//-----------------------------------------
	fmt.Println("ServerManager: Connection created.")
	wg.Go(func() {
		SendMessage(ctx, writeMutex, serv.Connection, serv.SendChan, serverChan)
	})
	fmt.Println("ServerManager: Starting goroutines...")
	wg.Go(func() {
		EventHandler(ctx, eventHandler)
	})
	fmt.Println("ServerManager: Event handler goroutine started.")
	wg.Go(func() {
		EventListener(ctx, serv.Connection, listenerChan, eventHandler, heartbeatChan, serv.SendChan, serverChan)
	})
	fmt.Println("ServerManager: Event listener goroutine started.")
	wg.Go(func() {
		HeartBeat(ctx, sequence, heartbeatChan, serv.SendChan)
	})
	fmt.Println("ServerManager: Heartbeat goroutine started.")

	fmt.Println("ServerManager: Sending identify event...")
	identEvent := CreateIdentifyEvent(token)
	serv.SendChan <- identEvent

	fmt.Println("ServerManager: Identify event sent.")

	for {
		select {

		case serverEvent := <-serverChan:
			fmt.Println("ServerManager: Server event received:", serverEvent.Type)
			switch serverEvent.Type {
			case 1:
				fmt.Println("ServerManager: Session ID received.")
				*sessionId = *serverEvent.Data.(*string)
			case 2:
				fmt.Println("ServerManager: Sequence number received.")
				*sequence = serverEvent.Data.(int)
			case 3:
				fmt.Println("ServerManager: Resume URL received.")
				*resumeUrl = *serverEvent.Data.(*string) + "?v=10&encoding=json"
			case 4:
				fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
				fmt.Println("ServerManager: Session invalidation received.")
				fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
				listenerChan <- ListenerEvent{Type: 1} // stop looping
				serv.SendChan <- OutgoingMessage{Type: "cancel"}

				time.Sleep(3 *time.Second)
				serv.Connection.Close()
				serv.Connection = new(websocket.Conn)

				if serverEvent.Data.(bool) {
					conn, err := serv.Resume(*resumeUrl, *sessionId, sequence, token)
					if err != nil {
						fmt.Println("Error resuming connection:", err)
						cancel()
						continue
					}
					serv.Connection = conn
					wg.Go(func() {
						SendMessage(ctx, writeMutex, conn, serv.SendChan, serverChan)
					})
					wg.Go(func() {
						EventListener(ctx, conn, listenerChan, eventHandler, heartbeatChan, serv.SendChan, serverChan)
					})
				} else {
					heartbeatChan <- HeartbeatEvent{Type: 3} // stop heartbeat

					conn, err := CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
					if err != nil {
						fmt.Println("Error creating connection:", err)
						cancel()
						continue
					}
					serv.Connection = conn
					wg.Go(func() {
						SendMessage(ctx, writeMutex, conn, serv.SendChan, serverChan)
					})
					wg.Go(func() {
						EventListener(ctx, conn, listenerChan, eventHandler, heartbeatChan, serv.SendChan, serverChan)
					})

					identEvent := CreateIdentifyEvent(token)
					serv.SendChan <- identEvent
				}
			default:
				fmt.Println("Unknown server event type:", serverEvent.Type)
				time.Sleep(time.Second)
			}
		case <-ctx.Done():
			close(serverChan)
			close(serv.SendChan)
			close(eventHandler)
			close(heartbeatChan)
			serv.Connection.Close()
			wg.Done()
			return

		default:
			time.Sleep(40*time.Millisecond)
		}

	}
}
