package main

import (
	// "github.com/Novaic-Solutions/golang_discord_module/data"
	"github.com/Novaic-Solutions/golang_discord_module/events"
	"encoding/json"
	"fmt"
	"log"
	"context"
	"os"
	"os/signal"
	"syscall"
	"sync"
	//"math/rand/v2"
	"github.com/gorilla/websocket"

	// "net/url"
	// "os"
	// "os/signal"
	"time"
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
	// fmt.Println("CreateConnection: Connection established successfully. Waiting for Hello event...")

	// _, msg, err := connection.ReadMessage()

	// if err != nil {
	// 	log.Println("CreateConnection: Connection dropped:", err)
	// 	return connection, err
	// }

	// fmt.Println("CreateConnection: Received initial message from the gateway.")
	// fmt.Println("CreateConnection: Parsing Hello event to extract heartbeat interval...")

	// var incomingPayload GatewayPayload
	// json.Unmarshal(msg, &incomingPayload)
	
	// if incomingPayload.Op != 10 {
	// 	fmt.Println("CreateConnection: Error: Hello Event not received")
	// 	return connection, fmt.Errorf("Hello Event not received")
	// }

	// var hello HelloEvent
	// json.Unmarshal(*incomingPayload.D, &hello)
	// *heartbeatInterval = hello.HeartbeatInterval
	// fmt.Println("CreateConnection: Extracted heartbeat interval:", *heartbeatInterval)

	// return connection, nil
}

//------------------------------------------------------------------------------------
//     Send Identify payload to the server to authenticate the connection
//------------------------------------------------------------------------------------
func SendIdentify(writeMutex *sync.Mutex, connection *websocket.Conn, token string) OutgoingMessage {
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
func HeartBeat(ctx context.Context) {
}

//------------------------------------------------------------------------------------
//     Event listener loop
//     Listens for incoming events and passes them to the event handler.
//------------------------------------------------------------------------------------
func EventListener(ctx context.Context, connection *websocket.Conn, sendChan chan<- OutgoingMessage, incomingEvents chan<- *GatewayPayload) {
	// loop over all incoming events from the WebSocketConnection
	//    - Switch to check the op codes 
	//     
	//    - Pass dispatch events (opcode 0) to the event handler

	for {
		select {
		
		case <-ctx.Done():
			fmt.Println("EventListener: Context cancelled, stopping event reception.")
			return
		
		default:
			message := new(GatewayPayload)
			
			err := connection.ReadJSON(&message)
			if err != nil {
				log.Println("Error reading JSON:", err)
				time.Sleep(3 * time.Second)
				return
			}

			switch message.Op {
				
			case 11:
				fmt.Println("EventListener: Heartbeat ACK received.")

			case 10:
				fmt.Println("EventListener: Hello event received.")
				// tell heartbeat loop to set interval based on the hello event's heartbeat interval
			
			case 9:
				fmt.Println("EventListener: Invalid session received.")
				// sent when the gateway:
				//   - could not initialize a session after receiving the Identify payload
				//   - could not resume previous session after opcode 6 (Resume)
				//   - gateway has invalidated the active session 
				//  d will be a boolean indicating whether the session can be resumed or not

			case 7:
				fmt.Println("EventListener: Reconnect requested.")
				// reconnect to the gateway and resume session if session id and resume_gateway_url are available

			case 1:
				fmt.Println("EventListener: Heartbeat request received.")
				// send heartbeat
			
			case 0:
				if *message.T == "READY" {
					fmt.Println("EventListener: READY event received.")
				} else {
					incomingEvents <- message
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
func EventHandler(ctx context.Context) {
}

//------------------------------------------------------------------------------------
//     Sends outgoing messages to the server through the WebSocket connection.
//------------------------------------------------------------------------------------
func SendMessage(ctx context.Context, writeMutex *sync.Mutex, connection *websocket.Conn, sendChan <-chan OutgoingMessage) {
	// Get message objects off a channel to send them through the WebSocket connection
	for outMsg := range sendChan {
		writeMutex.Lock()
		
}

//------------------------------------------------------------------------------------
//     Server manager loop
//	   Manages the loops and the connection object
//------------------------------------------------------------------------------------
func ServerManager(ctx context.Context) {
	// outbound message channel for sending messages to the server
	sendChan := make(chan OutgoingMessage, 100)
	// inbound dispatch events channel
	eventHandler := make(chan IncomingEvent, 100)
	// heartbeat channel
	heartbeatChan := make(chan struct{}, 20)
	// server manager chan
	serverChan := make(chan struct{}, 5)


	// create connection
	// start event listener loop
	// get hello event and set heartbeat interval
	// 
}


func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	writeMutex := new(sync.Mutex)

	

}