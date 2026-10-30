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
	D  []byte
}

//---------------
type HelloEvent struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

//------------------------------------------------------------------------------------
//     Make a new connection object to the server
//------------------------------------------------------------------------------------
func CreateConnection(url string, heartbeatInterval *int) (*websocket.Conn, error) {
	fmt.Println("CreateConnection: Creating connection to the gateway...")

	gatewayURL := url
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		log.Println("CreateConnection: Error creating connection:", err)
		return nil, err
	}

	fmt.Println("CreateConnection: Connection established successfully. Waiting for Hello event...")

	_, msg, err := connection.ReadMessage()

	if err != nil {
		log.Println("CreateConnection: Connection dropped:", err)
		return connection, err
	}

	fmt.Println("CreateConnection: Received initial message from the gateway.")
	fmt.Println("CreateConnection: Parsing Hello event to extract heartbeat interval...")

	var incomingPayload GatewayPayload
	json.Unmarshal(msg, &incomingPayload)
	
	if incomingPayload.Op != 10 {
		fmt.Println("CreateConnection: Error: Hello Event not received")
		return connection, fmt.Errorf("Hello Event not received")
	}

	var hello HelloEvent
	json.Unmarshal(*incomingPayload.D, &hello)
	*heartbeatInterval = hello.HeartbeatInterval
	fmt.Println("CreateConnection: Extracted heartbeat interval:", *heartbeatInterval)

	return connection, nil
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
func EventListener(ctx context.Context) {
	// loop over all incoming events from the WebSocketConnection
	//    - Switch to check the op codes 
	//     
	//    - Pass dispatch events (opcode 0) to the event handler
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
func SendMessage(ctx context.Context) {
	// Get message objects off a channel to send them through the WebSocket connection
}

//------------------------------------------------------------------------------------
//     Server manager loop
//	   Manages the loops and the connection object
//------------------------------------------------------------------------------------
func ServerManager(ctx context.Context) {
	sendChan := make(chan OutgoingMessage)
}


func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	writeMutex := new(sync.Mutex)

	

}