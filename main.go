package main

import (
	// "github.com/Novaic-Solutions/golang_discord_module/data"
	// "github.com/Novaic-Solutions/golang_discord_module/events"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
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
	T  string          `json:"t,omitempty"`
}


//-------------------------------------------------------
//                      Hello Event
//-------------------------------------------------------
type HelloEvent struct {
	HeartbeatInterval time.Duration `json:"heartbeat_interval"`
}

//-------------------------------------------------------
//                      Create Connection
//-------------------------------------------------------
func CreateConnection(gatewayURL string, heartbeatInterval *int) (*websocket.Conn, error) {
	// Create a WebSocket connection to the gateway URL
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		return nil, err
	}
	
	// Wait for the initial Hello event from the gateway to get the heartbeat interval
	_, msg, err := connection.ReadMessage()
	if err != nil {
		log.Println("Connection dropped:", err)
		return nil, err
	}
	// Parse the incoming message into a GatewayPayload structure
	var incomingPayload GatewayPayload
	json.Unmarshal(msg, &incomingPayload)
	
	// Check if the incoming payload is a Hello event
	if incomingPayload.Op != 10 { // Hello event
		fmt.Println("Error: Hello Event not received")
		return nil, fmt.Errorf("Hello Event not received")
	}
	// Parse the Hello event to get the heartbeat interval
	var hello HelloEvent
	json.Unmarshal(incomingPayload.D, &hello)
	*heartbeatInterval = int(hello.HeartbeatInterval)
	
	return connection, nil
}


//-------------------------------------------------------
//                      Heartbeat
//-------------------------------------------------------
func HeartBeat(interval time.Duration, connection *websocket.Conn, lastSequence *int) {
	ticker := time.NewTicker(interval * time.Millisecond)
	for range ticker.C {
		heartbeat, _ := json.Marshal(GatewayPayload{Op: 1, D: json.RawMessage(fmt.Sprintf("%v", lastSequence))})
		connection.WriteMessage(websocket.TextMessage, heartbeat)
	}
}

//-------------------------------------------------------
//                      Identify Event
//-------------------------------------------------------
func Identify(connection *websocket.Conn) (err error, lastSequence *int) {
	token := "<YOUR_BOT_TOKEN_HERE>"
	
	//--------------------------------
	// prepare identify payload
	//--------------------------------
	identifyJSON := fmt.Sprintf(`{
		"token": "Bot %s",
		"properties": { "os": "linux", "browser": "disco", "device": "disco" },
		"intents": 53608447
	}`, token)
	
	identifyPayload := GatewayPayload{Op: 2, D: json.RawMessage(identifyJSON)}
	identifyBytes, _ := json.Marshal(identifyPayload)

	//--------------------------------
	// send identify payload
	//--------------------------------
	connection.WriteMessage(websocket.TextMessage, identifyBytes)

	//Grab the next gateway event to check for Hello
	_, msg, err := connection.ReadMessage()
	if err != nil {
		log.Println("Connection dropped:", err)
		return
	}
	//--------------------------------
	// parse the event
	//--------------------------------
	var incomingPayload GatewayPayload
	json.Unmarshal(msg, &incomingPayload)

	// Check if the event is Hello
	if incomingPayload.Op == 10 { // Hello event
		var hello HelloEvent
		json.Unmarshal(incomingPayload.D, &hello)
		go HeartBeat(hello.HeartbeatInterval, connection, nil)
	}

}
//-------------------------------------------------------
//                      Event Handling
//-------------------------------------------------------
func HandleEvent(payload GatewayPayload) {

}

//-------------------------------------------------------
//                      Receiving Events
//-------------------------------------------------------
func ReceiveEvents(connection *websocket.Conn, lastSequence **int) {
	//--------------------------------
	// 6. Main Event Loop
	//--------------------------------
	for {
		_, msg, err := connection.ReadMessage()
		if err != nil {
			log.Println("Connection dropped:", err)
			break
		}
		
		var p GatewayPayload
		json.Unmarshal(msg, &p)
		if p.S != nil {
			lastSequence = p.S
		}

		if p.Op == 0 { // Dispatch event (e.g. READY, MESSAGE_CREATE)
			fmt.Printf("Event Received: %s\n", p.T)
		}
	}
}


func main() {
	var heartbeatInterval = make(int)
	gatewayURL := "wss://gateway.discord.gg/?v=10&encoding=json" 
	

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

	//--------------------------------
	// 2. Dial the gateway
	// Creates the websocket connection
	//--------------------------------
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		log.Fatal("Dial error:", err)
	}
	defer connection.Close()

	var lastSequence *int

	//--------------------------------
	// 3. Read Hello Packet
	//--------------------------------
	// Read the initial Hello packet from the gateway
	//--------------------------------
	_, message, err := connection.ReadMessage()
	if err != nil {
		log.Fatal("Read error:", err)
	}

	var payload GatewayPayload
	json.Unmarshal(message, &payload)

	if payload.Op == 10 { // Hello Opcode
		var hello HelloEvent
		json.Unmarshal(payload.D, &hello)

		//--------------------------------
		// 4. Start Heartbeat routine
		//--------------------------------
		go func(interval time.Duration) {
			
			
		}(hello.HeartbeatInterval)

		
	}

	
}
