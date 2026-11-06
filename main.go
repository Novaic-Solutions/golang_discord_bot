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
// set Type to
// cancel to stop loop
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
// type 1 -> stop looping
type ListenerEvent struct {
	Type int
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
// type 5 -> stop
type HeartbeatEvent struct {
	Type int
	Interval int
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
func Resume(resumeUrl string, sessionId string, sequence *int) (*websocket.Conn, error) {
	fmt.Println("Resume: Attempting to resume connection...")

	newConnection, _, err := websocket.DefaultDialer.Dial(resumeUrl, nil)
	if err != nil {
		log.Println("Resume: Error creating new connection:", err)
		return nil, err
	}

	resumePayload := fmt.Sprintf(`{"op":6,"d":{"session_id":"%s","seq":%d}}`, sessionId, *sequence)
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
//     Heartbeat loop
//     Handles the periodic heartbeat signal to ensure the system is alive.
//     Needs to be able to reset the heartbeat timer and the loop itself if needed.
//------------------------------------------------------------------------------------
func HeartBeat(ctx context.Context, sequence *int, heartbeatChan <-chan HeartbeatEvent, sendChan chan<- OutgoingMessage) {
	heartbeatAck := false
	heartbeatInterval := 0
	var lastInerval time.Time
	var nextInterval time.Time

	for {
		select {

		case <-ctx.Done():
			fmt.Println("HeartBeat: Context cancelled, stopping heartbeat loop.")
			return

		case event := <-heartbeatChan:
			fmt.Println("HeartBeat: Received heartbeat event. event:", event)
			switch event.Type {
			case 1:
				if *sequence == 0 {
					fmt.Println("HeartBeat: Sequence is nil, sending heartbeat with null sequence.")
					beatEvent := `{"op":1,"d":null}`
					data := []byte(beatEvent)
					sendChan <- OutgoingMessage{
						Type: "Heartbeat",
						Data: data,
					}
				} else {
					beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *sequence)
					data := []byte(beatEvent)
					fmt.Println("HeartBeat: Sending heartbeat with sequence:", *sequence)
					// ---- Send heartbeat message to the gateway ----
					sendChan <- OutgoingMessage{
						Type: "Heartbeat",
						Data: data,
					}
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
				heartbeatInterval = event.Interval
				nextInterval = lastInerval.Add(time.Duration(heartbeatInterval) * time.Millisecond)
			case 5:
				fmt.Println("HeartBeat: Stopping")
				return
			default:
				time.Sleep(10*time.Millisecond)
				continue
			}

		default:
			if !lastInerval.IsZero() && time.Now().After(nextInterval) {
				if !heartbeatAck {
					fmt.Println("HeartBeat: Heartbeat not acknowledged, resending...")
				}
				fmt.Println("HeartBeat: Sending heartbeat...")
				beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *sequence)
				data := []byte(beatEvent)
				// ---- Send heartbeat message to the gateway ----
				sendChan <- OutgoingMessage{
					Type: "Heartbeat",
					Data: data,
				}
				fmt.Println("HeartBeat: Heartbeat sent.")
				lastInerval = time.Now()
				nextInterval = lastInerval.Add(time.Duration(heartbeatInterval) * time.Millisecond)
				heartbeatAck = false
			} else {
				time.Sleep(10 * time.Millisecond)
				continue
			}
		}
	}
}

//------------------------------------------------------------------------------------
//     Event listener loop
//     Listens for incoming events and passes them to the event handler.
//------------------------------------------------------------------------------------
func EventListener(ctx context.Context, connection *websocket.Conn, listenerChan <-chan ListenerEvent, eventHandler chan<- IncomingEvent, heartbeatChan chan<- HeartbeatEvent, sendChan chan<- OutgoingMessage, serverChan chan<- ServerEvent) {
	// loop over all incoming events from the WebSocketConnection
	//    - Switch to check the op codes 
	//    - Pass dispatch events (opcode 0) to the event handler
	for {
		select {

		case <-ctx.Done():
			fmt.Println("EventListener: Context cancelled, stopping event reception.")
			return

		case listenerEvent := <-listenerChan:
			if listenerEvent.Type == 1 {
				fmt.Println("EventListener: Stop looping message received.")
				return
			}

		default:
			message := new(GatewayPayload)

			_, msg, err := connection.ReadMessage()
			if err != nil {
				if err, ok := err.(*websocket.CloseError); ok {
					fmt.Println("EventListener: WebSocket close error received:", err)
					serverChan <- CheckErrorCode(err)
				}
				time.Sleep(5 * time.Second)
				continue
			}
			fmt.Println("EventListener: Message received:", string(msg))

			err = json.Unmarshal(msg, &message)
			if err != nil {
				log.Println("Error unmarshaling JSON:", err)
				time.Sleep(5 * time.Second)
				continue
			}

			switch message.Op {

			case 11:
				fmt.Println("EventListener: Heartbeat ACK received.")
				heartbeatChan <- HeartbeatEvent{Type: 2}

			case 10:
				fmt.Println("EventListener: Hello event received.")
				helloEvent := events.HelloEvent{}
				err := json.Unmarshal(*message.D, &helloEvent)
				if err != nil {
					log.Println("Error unmarshaling Hello event:", err)
					break
				}
				// tell heartbeat loop to set interval based on the hello event's heartbeat interval
				heartbeatChan <- HeartbeatEvent{Type: 4, Interval: int(helloEvent.Heartbeat_interval)}
				heartbeatChan <- HeartbeatEvent{Type: 1}

			case 9:
				fmt.Println("EventListener: Invalid session received.")
				serverChan <- ServerEvent{Type: 4, Data: false}

			case 7:
				fmt.Println("EventListener: Reconnect requested.")
				serverChan <- ServerEvent{Type: 4, Data: true}

			case 1:
				fmt.Println("EventListener: Heartbeat request received.")
				heartbeatChan <- HeartbeatEvent{Type: 1}

			case 0:
				serverChan <- ServerEvent{Type: 2, Data: *message.S}
				if *message.T == "READY" {
					fmt.Println("EventListener: READY event processing started.")
					readyEvent := events.ReadyEvent{}
					err := json.Unmarshal(*message.D, &readyEvent)
					if err != nil {
						log.Println("Error unmarshaling READY event:", err)
						break
					}
					fmt.Println("EventListener: READY event received.")
					fmt.Println("EventListener: Sending session ID and resume URL to server manager.")
					serverChan <- ServerEvent{Type: 1, Data: readyEvent.Session_id}
					serverChan <- ServerEvent{Type: 3, Data: readyEvent.Resume_gateway_url}

				} else {
					fmt.Println("EventListener: Dispatch event received:", *message.T)
					eventHandler <- IncomingEvent{Type: *message.T, Data: message}
				}

			default:
				fmt.Println("EventListener: Unknown opcode received:", message.Op)
			}
		
			time.Sleep(time.Millisecond * 50)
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
			fmt.Println("EventHandler: Context done, exiting.")
			return
		case event := <-incomingEvents:
			// Process incoming events here
			fmt.Println("EventHandler: Received event:", event)
		default:
			time.Sleep(time.Millisecond * 50)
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
			fmt.Println("SendMessage: Context done, exiting.")
			return

		case outMsg := <-sendChan:
			
			if outMsg.Type == "cancel" {
				fmt.Println("SendMessage: Cancel message received.")
				break
			}

			fmt.Println("SendMessage: Sending message:", string(outMsg.Data))
			writeMutex.Lock()
			err := connection.WriteMessage(websocket.TextMessage, outMsg.Data)
			writeMutex.Unlock()
			if err != nil {
				fmt.Println("SendMessage: Error writing message:", err)
				if err, ok := err.(*websocket.CloseError); ok {
					fmt.Println("SendMessage: WebSocket close error code:", err.Code, "text:", err.Text)
					serverChan <- CheckErrorCode(err)
				}
				time.Sleep(time.Millisecond * 500)
			}
			fmt.Println("SendMessage: Message sent successfully.")
		default:
			time.Sleep(time.Millisecond * 500)
		}
	}
}

//------------------------------------------------------------------------------------
//     Server manager loop
//	   Manages the loops and the connection object
//------------------------------------------------------------------------------------
func ServerManager(ctx context.Context, cancel context.CancelFunc, wg *sync.WaitGroup, writeMutex *sync.Mutex) {
	sequence := new(int)
	sessionId := new(string)
	resumeUrl := new(string)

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

	fmt.Println("ServerManager: Creating connection...")
	// create connection
	connection, err := CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
	if err != nil {
		fmt.Println("Error creating connection:", err)
		return
	}

	//-----------------------------------------
	//			Start Go routines
	//-----------------------------------------
	fmt.Println("ServerManager: Connection created.")
	wg.Go(func() {
		SendMessage(ctx, writeMutex, connection, sendChan, serverChan)
	})
	fmt.Println("ServerManager: Starting goroutines...")
	wg.Go(func() {
		EventHandler(ctx, eventHandler)
	})
	fmt.Println("ServerManager: Event handler goroutine started.")
	wg.Go(func() {
		EventListener(ctx, connection, listenerChan, eventHandler, heartbeatChan, sendChan, serverChan)
	})
	fmt.Println("ServerManager: Event listener goroutine started.")
	wg.Go(func() {
		HeartBeat(ctx, sequence, heartbeatChan, sendChan)
	})
	fmt.Println("ServerManager: Heartbeat goroutine started.")

	fmt.Println("ServerManager: Sending identify event...")
	identEvent := CreateIdentifyEvent("<BOT_TOKEN>")
	sendChan <- identEvent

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
				sendChan <- OutgoingMessage{Type: "cancel"}

				connection.Close()
				connection = nil

				if serverEvent.Data.(bool) {
					conn, err := Resume(*resumeUrl, *sessionId, sequence)
					if err != nil {
						fmt.Println("Error resuming connection:", err)
						cancel()
						continue
					}
					connection = conn
					wg.Go(func() {
						SendMessage(ctx, writeMutex, connection, sendChan, serverChan)
					})
					wg.Go(func() {
						EventListener(ctx, connection, listenerChan, eventHandler, heartbeatChan, sendChan, serverChan)
					})
				} else {
					heartbeatChan <- HeartbeatEvent{Type: 3} // stop heartbeat

					conn, err := CreateConnection("wss://gateway.discord.gg/?v=10&encoding=json")
					if err != nil {
						fmt.Println("Error creating connection:", err)
						cancel()
						continue
					}
					connection = conn

					wg.Go(func() {
						SendMessage(ctx, writeMutex, connection, sendChan, serverChan)
					})
					wg.Go(func() {
						EventListener(ctx, connection, listenerChan, eventHandler, heartbeatChan, sendChan, serverChan)
					})

					identEvent := CreateIdentifyEvent("<BOT_TOKEN>")
					sendChan <- identEvent
				}
			default:
				fmt.Println("Unknown server event type:", serverEvent.Type)
				time.Sleep(time.Second)
			}
		case <-ctx.Done():
			close(serverChan)
			close(sendChan)
			close(eventHandler)
			close(heartbeatChan)
			connection.Close()
			wg.Done()
			return

		default:
			time.Sleep(40*time.Millisecond)
		}

	}
}


func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	writeMutex := new(sync.Mutex)

	wg.Go(func() {
		ServerManager(ctx, stop, &wg, writeMutex)
	})

	wg.Wait()

	fmt.Println("Server manager has exited.")

}