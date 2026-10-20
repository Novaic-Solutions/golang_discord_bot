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
func CreateConnection(gatewayURL string) (*websocket.Conn, int, error) {
	// Create a WebSocket connection to the gateway URL
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		return nil, 0, err
	}
	
	// Wait for the initial Hello event from the gateway 
	// to get the heartbeat interval
	_, msg, err := connection.ReadMessage()
	if err != nil {
		log.Println("Connection dropped:", err)
		return nil, 0, err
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
	heartbeatInterval := hello.HeartbeatInterval
	
	return connection, heartbeatInterval, nil
}

//-------------------------------------------------------
//                      Heartbeat
//-------------------------------------------------------
func HeartBeat(interval int, connection *websocket.Conn, reconnectEvents chan ChannelCommunication, lastSequence *int) {
	ticker := time.NewTicker(time.Duration(*interval) * time.Millisecond)

	for range ticker.C {
		if *heartbeatACK == false {
			log.Println("Heartbeat ACK not received, connection might be stale")
			// Optionally, you could close the connection or attempt a reconnect here
			return
		}

		*heartbeatACK = false
		beat := HeartbeatEvent{Op: 1, S: lastSequence}
		connection.WriteJSON(beat)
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
func HandleEvents(incomingEvents chan GatewayPayload, heartbeatChannel chan ChannelCommunication, disconnectEvents chan ChannelCommunication, reconnectEvents chan ChannelCommunication, lastSequence *int) {
	for payload := range incomingEvents {
		fmt.Println("Event Received:", payload.T)
	}
}

//-------------------------------------------------------
//                      Receiving Events
//-------------------------------------------------------
func ReceiveEvents(connection *websocket.Conn, incomingEvents chan GatewayPayload, lastSequence *int) {
	
	for {
		var p GatewayPayload
		err := connection.ReadJSON(&p)
		if err != nil {
			log.Println("Error reading JSON:", err)
			break
		}

		if p.S == nil {
			*lastSequence = 0
		} else {
			*lastSequence = *p.S
		}

		incomingEvents <- p
	}
}


func main() {
	// For receiving heartbeat(opcode 1), heartbeatack(opcode 11)
	var lastSequence *int = new(int)
	*lastSequence = 0
	heartbeatChannel := make(chan ChannelCommunication)
	incomingEvents := make(chan GatewayPayload)
	disconnectEvents := make(chan ChannelCommunication)
	reconnectEvents := make(chan ChannelCommunication)

	gatewayURL := "wss://gateway.discord.gg/?v=10&encoding=json" 

	// Create the connection
	var websocketConnection *websocket.Conn
	websocketConnection, interval, err := CreateConnection(gatewayURL)
	if err != nil || interval == 0 {
		log.Fatal("Connection error:", err)
	}
	
	//- Connection established, interval received from Hello event

	go HandleEvents(incomingEvents, heartbeatChannel, disconnectEvents, reconnectEvents, lastSequence)
	go ReceiveEvents(websocketConnection, incomingEvents, lastSequence)
	
	go HeartBeat(interval, websocketConnection, lastSequence, heartbeatACK)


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

	//--------------------------------
	// 2. Dial the gateway
	// Creates the websocket connection
	//--------------------------------

	
}
