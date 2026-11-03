package main

import (
	// "github.com/Novaic-Solutions/golang_discord_module/data"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	//"github.com/Novaic-Solutions/golang_discord_module/data"
	"github.com/Novaic-Solutions/golang_discord_module/events"

	//"math/rand/v2"
	"github.com/gorilla/websocket"

	// "net/url"
	// "os"
	// "os/signal"
	"time"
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

// Minimal structures for Gateway communication
type GatewayPayload struct {
	Op int             `json:"op"`
	D  *json.RawMessage `json:"d,omitempty"`
	S  *int            `json:"s,omitempty"`
	T  *string          `json:"t,omitempty"`
}

//---------------
type OutgoingMessage struct {
	Type string
	Data  []byte
}

//---------------
type IncomingEvent struct {
	Type string
	Data any
}

//---------------
type HelloEvent struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

//----------------
// type 1 -> send heartbeat
// type 2 -> heartbeat ack
// type 3 -> reset
// type 4 -> set interval
type HeartbeatEvent struct {
	Type int
	Interval int64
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
func ResumeConnection(conn *websocket.Conn, resumeUrl string) (error) {
	conn.Close()
	conn, _, err := websocket.DefaultDialer.Dial(resumeUrl, nil)
	if err != nil {
		log.Println("ResumeConnection: Error creating new connection:", err)
		return err
	}
	return nil
}

func Resume(conn *websocket.Conn, resumeUrl string, sessionId string, sequence *int64) (*websocket.Conn, error) {
	resErr := ResumeConnection(conn, resumeUrl)
	if resErr != nil {
		return nil, resErr
	}
	resumePayload := fmt.Sprintf(`{"op":6,"d":{"session_id":"%s","seq":%d}}`, sessionId, *sequence)
	data := []byte(resumePayload)
	err := conn.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		log.Println("Resume: Error sending resume payload:", err)
		return nil, err
	}
	return conn, nil
}

//------------------------------------------------------------------------------------
//     Check error code
//------------------------------------------------------------------------------------
func CheckErrorCode(err *websocket.CloseError) ServerEvent {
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
	
	identityMessage := OutgoingMessage{
		Type:   "Identify",
		Data: identBytes,
	}
	return identityMessage
}

//------------------------------------------------------------------------------------
//     Heartbeat loop
//     Handles the periodic heartbeat signal to ensure the system is alive.
//     Needs to be able to reset the heartbeat timer and the loop itself if needed.
//------------------------------------------------------------------------------------
func HeartBeat(ctx context.Context, sequence *int64, heartbeatChan <-chan HeartbeatEvent, sendChan chan<- OutgoingMessage) {
	heartbeatAck := false
	var lastInerval time.Time
	var nextInterval time.Time

	for {
		select {

		case <-ctx.Done():
			fmt.Println("HeartBeat: Context cancelled, stopping heartbeat loop.")
			return

		case event := <-heartbeatChan:
			switch event.Type {
			case 1:
				beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *sequence)
				data := []byte(beatEvent)
				// ---- Send heartbeat message to the gateway ----
				sendChan <- OutgoingMessage{
					Type: "Heartbeat",
					Data: data,
				}
			case 2:
				fmt.Println("HeartBeat: Heartbeat ACK received.")
				heartbeatAck = true
			case 3:
				fmt.Println("HeartBeat: Reset received.")
				lastInerval = time.Time{}
				nextInterval = time.Time{}
				heartbeatAck = false
			case 4:
				fmt.Println("HeartBeat: Set interval received.")
				lastInerval = time.Now()
				nextInterval = lastInerval.Add(time.Duration(event.Interval) * time.Millisecond)
			}

		default:
			if !lastInerval.IsZero() && time.Now().After(nextInterval) {
				if !heartbeatAck {
					fmt.Println("HeartBeat: Heartbeat not acknowledged, resending...")
				}
				beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *sequence)
				data := []byte(beatEvent)
				// ---- Send heartbeat message to the gateway ----
				sendChan <- OutgoingMessage{
					Type: "Heartbeat",
					Data: data,
				}
				lastInerval = time.Now()
				nextInterval = lastInerval.Add(time.Duration(nextInterval.Sub(lastInerval)))
				heartbeatAck = false
			} else {
				time.Sleep(100 * time.Millisecond)
			}
		}
	}
}

//------------------------------------------------------------------------------------
//     Event listener loop
//     Listens for incoming events and passes them to the event handler.
//------------------------------------------------------------------------------------
func EventListener(ctx context.Context, connection *websocket.Conn, eventHandler chan<- *IncomingEvent, heartbeatChan chan<- HeartbeatEvent, sendChan chan<- OutgoingMessage, serverChan chan<- ServerEvent) {
	// loop over all incoming events from the WebSocketConnection
	//    - Switch to check the op codes 
	//    - Pass dispatch events (opcode 0) to the event handler
	for {
		select {

		case <-ctx.Done():
			fmt.Println("EventListener: Context cancelled, stopping event reception.")
			return

		default:
			message := new(GatewayPayload)

			_, msg, err := connection.ReadMessage()
			if err != nil {
				if err, ok := err.(*websocket.CloseError); ok {
					serverChan <- CheckErrorCode(err)
				}
				time.Sleep(5 * time.Second)
				continue
			}

			err = json.Unmarshal(msg, &message)
			if err != nil {
				log.Println("Error unmarshaling JSON:", err)
				time.Sleep(5 * time.Second)
				continue
			}

			switch message.Op {

			case 11:
				fmt.Println("EventListener: Heartbeat ACK received.")

			case 10:
				fmt.Println("EventListener: Hello event received.")
				// tell heartbeat loop to set interval based on the hello event's heartbeat interval

			case 9:
				fmt.Println("EventListener: Invalid session received.")
				serverChan <- ServerEvent{Type: 4, Data: false}

			case 7:
				fmt.Println("EventListener: Reconnect requested.")
				serverChan <- ServerEvent{Type: 4, Data: true}

			case 1:
				fmt.Println("EventListener: Heartbeat request received.")
				// send heartbeat

			case 0:
				if *message.T == "READY" {
					readyEvent := events.ReadyEvent{}
					err := json.Unmarshal(*message.D, &readyEvent)
					if err != nil {
						log.Println("Error unmarshaling READY event:", err)
						break
					}
					fmt.Println("EventListener: READY event received.")
					serverChan <- ServerEvent{Type: 1, Data: readyEvent.Session_id}
					serverChan <- ServerEvent{Type: 2, Data: readyEvent.Resume_gateway_url}
					// send sessionid and resume url to the server manager
				} else {
					
					eventHandler <- &IncomingEvent{Payload: message}
				}

			default:
				fmt.Println("EventListener: Unknown opcode received:", message.Op)
			}
		}
	}
}

//------------------------------------------------------------------------------------
//     Event handler loop
//     Processes Dispatch (opcode 0) events received from the event listener.
//------------------------------------------------------------------------------------
func EventHandler(ctx context.Context, incomingEvents <-chan IncomingEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-incomingEvents:
			// Process incoming events here
			fmt.Println("EventHandler: Received event:", event)
		}
	}
}

//------------------------------------------------------------------------------------
//     Sends outgoing messages to the server through the WebSocket connection.
//------------------------------------------------------------------------------------
func SendMessage(ctx context.Context, writeMutex *sync.Mutex, connection *websocket.Conn, sendChan <-chan OutgoingMessage, serverChan chan<- ServerEvent) {
	// Get message objects off a channel to send them through the WebSocket connection

	for {
		select {

		case <-ctx.Done():
			return

		case outMsg := <-sendChan:
			writeMutex.Lock()
			defer writeMutex.Unlock()

			err := connection.WriteMessage(websocket.TextMessage, outMsg.Data)
			if err != nil {
				if err, ok := err.(*websocket.CloseError); ok {
					serverChan <- CheckErrorCode(err)
				}
				time.Sleep(time.Second) // wait a bit before retrying
			}
		}

		time.Sleep(time.Millisecond * 50)
	}
}

//------------------------------------------------------------------------------------
//     Server manager loop
//	   Manages the loops and the connection object
//------------------------------------------------------------------------------------
func ServerManager(ctx context.Context, wg *sync.WaitGroup, writeMutex *sync.Mutex) {
	sequence := new(int64)
	sessionId := new(string)
	resumeUrl := new(string)

	// outbound message channel for sending messages to the server
	sendChan := make(chan OutgoingMessage, 100)
	// inbound dispatch events channel
	eventHandler := make(chan IncomingEvent, 100)
	// heartbeat channel
	heartbeatChan := make(chan HeartbeatEvent, 20)
	// server manager chan
	serverChan := make(chan ServerEvent, 5)


	// create connection
	connection, err := CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
	if err != nil {
		fmt.Println("Error creating connection:", err)
		return
	}

	wg.Go(func() {
		SendMessage(ctx, writeMutex, connection, sendChan, serverChan)
	})
	wg.Go(func() {
		EventHandler(ctx, eventHandler)
	})
	wg.Go(func() {
		HeartBeat(ctx, sequence, heartbeatChan, sendChan)
	})
	wg.Go(func() {
		EventListener(ctx, connection, eventHandler, heartbeatChan, serverChan)
	})

	identEvent := CreateIdentifyEvent("<YOUR_BOT_TOKEN>")
	sendChan <- identEvent

	// start event listener loop
	// get hello event and set heartbeat interval
	// 

	for {
		select {
		case serverEvent := <-serverChan:
			switch serverEvent.Type {
			case 1:
				*sessionId = *serverEvent.Data.(*string)
			case 2:
				*sequence = *serverEvent.Data.(*int64)
			case 3:
				*resumeUrl = *serverEvent.Data.(*string) + "?v=10&encoding=json"
			case 4:
				if serverEvent.Data.(bool) {
					// handle session invalidation
					conn, err := Resume(connection, *resumeUrl, *sessionId, sequence)
					if err != nil {
						fmt.Println("Error resuming connection:", err)
					} else {
						connection = conn
					}
				} else {
					// handle unknown error or opcode
					connection.Close()
					connection = nil
					conn, err := CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
					if err != nil {
						fmt.Println("Error creating connection:", err)
						return
					} else {
						connection = conn
					}
					identEvent := CreateIdentifyEvent("<YOUR_BOT_TOKEN>")
					sendChan <- identEvent
				}
			
			}
		case <-ctx.Done():
			close(serverChan)
			close(sendChan)
			close(eventHandler)
			close(heartbeatChan)
			wg.Done()
			return
		}

	}
}


func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	writeMutex := new(sync.Mutex)

	wg.Go(func() {
		ServerManager(ctx, &wg, writeMutex)
	})

	wg.Wait()

	fmt.Println("Server manager has exited.")

}