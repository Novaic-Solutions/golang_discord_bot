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
	D  json.RawMessage `json:"d"`
	S  *int            `json:"s,omitempty"`
	T  *string          `json:"t,omitempty"`
}

//-------------------------------------------------------
type ChannelCommunication struct {
	Type string 
	EventObject any
}

//-------------------------------------------------------
//                      Hello Event
//-------------------------------------------------------
type HelloEvent struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

//-------------------------------------------------------
//                      Heartbeat Event
//-------------------------------------------------------
type HeartbeatEvent struct {
	Op int `json:"op"`
	S  *int `json:"s"`
}

//-------------------------------------------------------

//-------------------------------------------------------
//                      Create Connection
//-------------------------------------------------------
func CreateConnection(heartbeatInterval *int) (*websocket.Conn, error) {
	// Create a WebSocket connection to the gateway URL
	fmt.Println("Creating connection to the gateway...")

	gatewayURL := "wss://gateway.discord.gg/?v=10&encoding=json" 
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		log.Println("Error creating connection:", err)
		return nil, err
	}
	
	fmt.Println("Connection established successfully. Waiting for Hello event...")
	// Wait for the initial Hello event from the gateway 
	// to get the heartbeat interval
	_, msg, err := connection.ReadMessage()
	
	if err != nil {
		log.Println("Connection dropped:", err)
		return connection, err
	}

	fmt.Println("Received initial message from the gateway.")
	fmt.Println("Parsing Hello event to extract heartbeat interval...")
	// Parse the incoming message into a GatewayPayload structure
	var incomingPayload GatewayPayload
	json.Unmarshal(msg, &incomingPayload)
	
	// Check if the incoming payload is a Hello event
	if incomingPayload.Op != 10 { // Hello event
		fmt.Println("Error: Hello Event not received")
		return connection, fmt.Errorf("Hello Event not received")
	}

	// Parse the Hello event to get the heartbeat interval
	var hello HelloEvent
	json.Unmarshal(incomingPayload.D, &hello)
	*heartbeatInterval = hello.HeartbeatInterval
	fmt.Println("Extracted heartbeat interval:", *heartbeatInterval)

	return connection, nil
}

//-------------------------------------------------------
//                      Heartbeat
//-------------------------------------------------------
func HeartBeat(ctx context.Context, writeMutex *sync.Mutex, heartbeatInterval *int, connection *websocket.Conn, reconnectEvents chan ChannelCommunication, lastSequence *int) {
	
	ticker := time.NewTicker(time.Duration(*heartbeatInterval) * time.Millisecond)
	defer ticker.Stop()
	fmt.Println("Heartbeat: Sending heartbeat...")
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Heartbeat: Context cancelled, stopping heartbeat.")
			return
		case <-ticker.C:
			if *heartbeatInterval == 0 {
				log.Println("Heartbeat ACK not received, connection might be stale")
				// Optionally, you could close the connection or attempt a reconnect here
				return
			}
			fmt.Println("Heartbeat: Sending heartbeat with last sequence:", *lastSequence)
			// check if the heartbeat connection should be reset or killed.

			beat := HeartbeatEvent{Op: 1, S: lastSequence}
			
			writeMutex.Lock()
			defer writeMutex.Unlock()

			if err := connection.WriteJSON(beat); err != nil {
				log.Println("Error sending heartbeat:", err)
				return
			}
		}
	}
}

//-------------------------------------------------------
//                      Identify Event
//-------------------------------------------------------
func Identify(writeMutex *sync.Mutex, connection *websocket.Conn) () {
	token := ""
	
	//--------------------------------
	// prepare identify payload
	//--------------------------------
	identifyJSON := fmt.Sprintf(`{
		"token": "Bot %s",
		"properties": { "os": "linux", "browser": "disco", "device": "disco" },
		"intents": 53608447
	}`, token)
	
	// done this way because I dont have a proper struct for the identify payload
	// so it cant just be serialized directly with WriteJSON()
	identifyPayload := GatewayPayload{Op: 2, D: json.RawMessage(identifyJSON)}
	identifyBytes, _ := json.Marshal(identifyPayload)

	//--------------------------------
	// send identify payload
	//--------------------------------
	writeMutex.Lock()
	defer writeMutex.Unlock()

	if err := connection.WriteMessage(websocket.TextMessage, identifyBytes); err != nil {
		log.Println("Error sending identify payload:", err)
		return
	}
}

//-------------------------------------------------------
//                      Event Handling
//-------------------------------------------------------
func HandleEvents(incomingEvents chan GatewayPayload, lastSequence *int, resumeGatewayURL *string, sessionId *string) {
	fmt.Println("HandleEvents: Started handling incoming events.")
	for payload := range incomingEvents {
		fmt.Println("Event Received:", payload.T)

		if *payload.T == "READY" {
			readyObj := events.ReadyEvent{}
			json.Unmarshal(payload.D, &readyObj)
			*sessionId = *readyObj.Session_id
		}
	}
}

//-------------------------------------------------------
//                      Receiving Events
//-------------------------------------------------------
func ReceiveEvents(ctx context.Context, connection *websocket.Conn, incomingEvents chan GatewayPayload, lastSequence *int) {
	fmt.Println("ReceiveEvents: Started receiving events.")
	for {
		select {
		case <-ctx.Done():
			fmt.Println("ReceiveEvents: Context cancelled, stopping event reception.")
			return
		default:
			message := new(GatewayPayload)
			fmt.Println("Attempting to read JSON message from the websocket connection.")
			if err := connection.ReadJSON(&message); err != nil {
				log.Println("Error reading JSON:", err)
				break
			}
			fmt.Println("ReceivedEvents: ", *message.T)

		// // Update the last sequence number based on the incoming payload
		// if message.S == nil {
		// 	*lastSequence = 0
		// } else {
		// 	*lastSequence = *message.S
		// }

		// // Hello opcode 10,
		// if message.Op == 10 {
		// }

		// // Heartbeat ACK opcode 11
		// if message.Op == 11 || message.Op == 1 {
		// }

		// // Invalid Session opcode 9
		// // reconnect AND re-identify
		// if message.Op == 9 {
		// 	fmt.Println("Invalid Session received, reconnecting and re-identifying")
		// 	continue
		// }

		// // Reconnect opcode 7
		// // reconnect and resume session
		// if message.Op == 7 {
		// 	fmt.Println("Reconnect received, attempting to resume session")
		// 	continue
		// }

		// // Dispatch opcode 0
		// if message.Op == 0 {
		// 	incomingEvents <- message
		// }
	}

	}
}

//-------------------------------------------------------
//                      Disconnect Session
//-------------------------------------------------------
func Disconnect(connection *websocket.Conn) {
	connection.WriteJSON(GatewayPayload{Op: 1000})
	connection.Close()
}


func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	writeMutex := new(sync.Mutex)
	var sessionId *string = new(string)
	var resumeGatewayURL *string = new(string)
	var lastSequence *int = new(int)
	var heartbeatInterval *int = new(int)
	*sessionId = "NONE"
	*lastSequence = 0
	*heartbeatInterval = 0
	*resumeGatewayURL = ""

	incomingEvents := make(chan GatewayPayload)
	reconnectEvents := make(chan ChannelCommunication)

	time.Sleep(4 * time.Second)
	go HandleEvents(incomingEvents, lastSequence, resumeGatewayURL, sessionId)
	fmt.Println("Main: HandleEvents started.")


	// Create the connection
	fmt.Println("Main: Creating connection to the gateway...")
	websocketConnection, err := CreateConnection(heartbeatInterval)
	if err != nil || *heartbeatInterval == 0 {
		log.Fatal("Connection error:", err)
	}

	fmt.Println("Main: Connection established, starting event handlers...")
	
	//- Connection established, interval received from Hello event	
	time.Sleep(8 * time.Second)

	wg.Go(func() {
		ReceiveEvents(ctx, websocketConnection, incomingEvents, lastSequence)
	})

	fmt.Println("Main: ReceiveEvents started.")
	
	time.Sleep(8 * time.Second)
	go HeartBeat(ctx, writeMutex, heartbeatInterval, websocketConnection, reconnectEvents, lastSequence)
	fmt.Println("Main: HeartBeat started.")


	time.Sleep(8 * time.Second)
	Identify(writeMutex, websocketConnection)
	fmt.Println("Main: Identify sent.")

	wg.Wait()

	close(incomingEvents)
	close(reconnectEvents)
	Disconnect(websocketConnection)


	//  Each of the go routines will need to have channels between them
	//  for listening for reconnects, or ready events, etc, rather than 
	//  relying on shared pointers.


	// connect
	// 
	// get hello event from gateway with heartbeat interval
	//
	// start heartbeat
	//    heart beat should listen for heartbeat acks (opcode 11), if ack isnt received within the interval, reconnect
	//    then the connection should be re-established and the process repeated
	//
	//    if another opcode 1 is received, respond with a heartbeat immediately
	//
	// send Identify payload to authenticate with the gateway
	//
	// receive Ready event (opcode 1) which indicates successful handshake (and auth)
	// the Ready event also contains resume_gateway_url which can be used to resume the session if disconnected
	// and should be kept track of.
	// 
	// Start event loop to handle incoming events from the gateway.
	//
	// If the connection is dropped, use the resume_gateway_url to attempt to resume the session instead of starting a new one
	// or check op codes to determine if a re-identify is needed.


}
