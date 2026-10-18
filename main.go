package main

import (
	// "github.com/Novaic-Solutions/golang_discord_module/data"
	// "github.com/Novaic-Solutions/golang_discord_module/events"
	"github.com/gorilla/websocket"
	"fmt"
	"log"
	"encoding/json"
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

type HelloEvent struct {
	HeartbeatInterval time.Duration `json:"heartbeat_interval"`
}

func HeartBeat(interval time.Duration, connection *websocket.Conn, lastSequence *int) {
	ticker := time.NewTicker(interval * time.Millisecond)
	for range ticker.C {
		heartbeat, _ := json.Marshal(GatewayPayload{Op: 1, D: json.RawMessage(fmt.Sprintf("%v", lastSequence))})
		connection.WriteMessage(websocket.TextMessage, heartbeat)
	}
}

func main() {
	// 1. Typically you'd fetch this from https://discord.com
	gatewayURL := "wss://gateway.discord.gg/?v=10&encoding=json" 
	token := ""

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

		//--------------------------------
		// 5. Send Identify Packet
		//--------------------------------
		identifyJSON := fmt.Sprintf(`{
			"token": "Bot %s",
			"properties": { "os": "linux", "browser": "go", "device": "go" },
			"intents": 8
		}`, token) // 513 = Guilds + Guild Messages
		
		identifyPayload := GatewayPayload{Op: 2, D: json.RawMessage(identifyJSON)}
		identifyBytes, _ := json.Marshal(identifyPayload)
		connection.WriteMessage(websocket.TextMessage, identifyBytes)
	}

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
