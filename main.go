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
	D  *int `json:"d"`
}

//-------------------------------------------------------

//-------------------------------------------------------
//                      Create Connection
//-------------------------------------------------------
func CreateConnection(heartbeatInterval *int) (*websocket.Conn, error) {
	//--------------------------------------------------
	// Create a WebSocket connection to the gateway URL
	//--------------------------------------------------
	fmt.Println("CreateConnection: Creating connection to the gateway...")

	gatewayURL := "wss://gateway.discord.gg/?v=10&encoding=json" 
	connection, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
	if err != nil {
		log.Println("CreateConnection: Error creating connection:", err)
		return nil, err
	}
	
	fmt.Println("CreateConnection: Connection established successfully. Waiting for Hello event...")
	
	//--------------------------------------------------
	// Wait for the initial Hello event from the gateway 
	// to get the heartbeat interval
	//--------------------------------------------------
	_, msg, err := connection.ReadMessage()
	
	if err != nil {
		log.Println("CreateConnection: Connection dropped:", err)
		return connection, err
	}

	fmt.Println("CreateConnection: Received initial message from the gateway.")
	fmt.Println("CreateConnection: Parsing Hello event to extract heartbeat interval...")
	//--------------------------------------------------
	// Parse the incoming message into a
	//  GatewayPayload structure
	//--------------------------------------------------
	var incomingPayload GatewayPayload
	json.Unmarshal(msg, &incomingPayload)
	
	//--------------------------------------------------
	// Check if the incoming payload is a Hello event
	//--------------------------------------------------
	if incomingPayload.Op != 10 {
		fmt.Println("CreateConnection: Error: Hello Event not received")
		return connection, fmt.Errorf("Hello Event not received")
	}

	//--------------------------------------------------
	// Parse the Hello event to get
	//  the heartbeat interval
	//--------------------------------------------------
	var hello HelloEvent
	json.Unmarshal(*incomingPayload.D, &hello)
	*heartbeatInterval = hello.HeartbeatInterval
	fmt.Println("CreateConnection: Extracted heartbeat interval:", *heartbeatInterval)

	return connection, nil
}

//-------------------------------------------------------
//						Send Heartbeat Event
//-------------------------------------------------------
func SendHeartbeat(writeMutex *sync.Mutex, connection *websocket.Conn, lastSequence *int) error {
	beat := HeartbeatEvent{Op: 1, D: lastSequence}
	fmt.Println("SendHeartbeat: Marshaling heartbeat event to JSON.")
	beatPayload, _ := json.Marshal(beat)
	fmt.Println("SendHeartbeat: Heartbeat event marshaled to JSON:", string(beatPayload))
	fmt.Println("SendHeartbeat: Acquiring write mutex lock.")
	writeMutex.Lock()
	defer writeMutex.Unlock()

	fmt.Println("SendHeartbeat: Sending heartbeat message over the connection.")
	if err := connection.WriteMessage(websocket.TextMessage, beatPayload); err != nil {
		log.Println("Error sending heartbeat:", err)
		return err
	}
	fmt.Println("SendHeartbeat: Heartbeat message sent successfully.")
	return nil
}

//-------------------------------------------------------
//                      Heartbeat
//-------------------------------------------------------
func HeartBeat(ctx context.Context, writeMutex *sync.Mutex, heartbeatInterval *int, connection *websocket.Conn, reconnectEvents chan ChannelCommunication, lastSequence *int) {
	
	ticker := time.NewTicker(time.Duration(*heartbeatInterval) * time.Millisecond)
	defer ticker.Stop()

	fmt.Println("HeartBeat: Starting heartbeat routine with interval:", *heartbeatInterval)
	
	for {
		select {
		
		case <-ctx.Done():
			fmt.Println("HeartBeat: Context cancelled, stopping heartbeat.")
			return
		
		case <-ticker.C:
			fmt.Println("HeartBeat: Ticker ticked, preparing to send heartbeat.")
			if *heartbeatInterval == 0 {
				fmt.Println("HeartBeat: Heartbeat interval is 0, stopping heartbeat.")
				log.Println("HeartBeat: Heartbeat ACK not received, connection might be stale")
				// Optionally, you could close the connection or attempt a reconnect here
				return
			}
			fmt.Println("HeartBeat: Sending heartbeat with last sequence:", *lastSequence)
			// check if the heartbeat connection should be reset or killed.
			beatErr := SendHeartbeat(writeMutex, connection, lastSequence)
			if beatErr != nil {
				fmt.Println("HeartBeat: Error sending heartbeat:", beatErr)
				return
			}
		}
	}
}

//-------------------------------------------------------
//                      Resume Event
//-------------------------------------------------------
func Resume(writeMutex *sync.Mutex, connection *websocket.Conn, token *string, sessionId *string, lastSequence *int) {

}



//-------------------------------------------------------
//                      Identify Event
//-------------------------------------------------------
func Identify(writeMutex *sync.Mutex,connection *websocket.Conn, token *string) () {
	// token := ""

	//--------------------------------
	// prepare identify payload
	//--------------------------------
	identifyJSON := fmt.Sprintf(`{
		"token": "Bot %s",
		"properties": { "os": "linux", "browser": "disco", "device": "disco" },
		"intents": 53608447
	}`, *token)
	
	// done this way because I dont have a proper struct for the identify payload
	// so it cant just be serialized directly with WriteJSON()
	data := json.RawMessage(identifyJSON)
	identifyPayload := GatewayPayload{Op: 2, D: &data}
	identifyBytes, _ := json.Marshal(identifyPayload)

	//--------------------------------
	// send identify payload
	//--------------------------------
	writeMutex.Lock()
	defer writeMutex.Unlock()

	if err := connection.WriteMessage(websocket.TextMessage, identifyBytes); err != nil {
		log.Println("Identify: Error sending identify payload:", err)
		return
	}
}

//-------------------------------------------------------
//                      Event Handling
//-------------------------------------------------------
func HandleEvents(incomingEvents chan *GatewayPayload, lastSequence *int, resumeGatewayURL *string, sessionId *string) {
	fmt.Println("HandleEvents: Started handling incoming events.")
	for payload := range incomingEvents {
		fmt.Println("HandleEvents: Event Received:", *payload.T)

		if *payload.T == "READY" {
			fmt.Println("HandleEvents: READY event received, processing.")
			readyObj := events.ReadyEvent{}
			json.Unmarshal(*payload.D, &readyObj)
			*sessionId = *readyObj.Session_id
		}
	}
}

//-------------------------------------------------------
//                      Receiving Events
//-------------------------------------------------------
func ReceiveEvents(ctx context.Context, writeMutex *sync.Mutex, connection *websocket.Conn, incomingEvents chan *GatewayPayload, lastSequence *int) {
	fmt.Println("ReceiveEvents: Started receiving events.")
	for {
		select {

		case <-ctx.Done():
			fmt.Println("ReceiveEvents: Context cancelled, stopping event reception.")
			return
		
		default:
			message := new(GatewayPayload)
			fmt.Println("ReceiveEvents: Attempting to read JSON message from the websocket connection.")

			err := connection.ReadJSON(&message)
			if err != nil {
				log.Println("Error reading JSON:", err)
				time.Sleep(3 * time.Second)
				return
			}

			fmt.Println("ReceiveEvents: JSON message received:", message)

			switch message.Op {
			
			//--------------------------------------------------
			// Hello opcode 10
			//--------------------------------------------------
			case 10:
				fmt.Println("ReceiveEvents: Hello event received, starting heartbeat routine.")
			
			//--------------------------------------------------
			// Heartbeat ACK opcode 11
			//--------------------------------------------------
			case 11:
				fmt.Println("ReceiveEvents: Heartbeat ACK received.")
			
			//--------------------------------------------------
			// Invalid Session opcode 9
			// reconnect AND re-identify
			//--------------------------------------------------
			case 9:
				fmt.Println("ReceiveEvents: Invalid Session received, reconnecting and re-identifying")
				continue

			//--------------------------------------------------
			// Reconnect opcode 7
			// reconnect and resume session
			//--------------------------------------------------
			case 7:
				fmt.Println("ReceiveEvents: Reconnect received, attempting to resume session")
				continue

			//--------------------------------------------------
			// Heartbeat request opcode 1
			//--------------------------------------------------
			case 1:
				fmt.Println("ReceiveEvents: Heartbeat request received, sending heartbeat.")
				beatErr := SendHeartbeat(writeMutex, connection, lastSequence)
				if beatErr != nil {
					fmt.Println("ReceiveEvents: Error sending heartbeat:", beatErr)
				}

			//--------------------------------------------------
			// Dispatch opcode 0
			//--------------------------------------------------
			case 0:
				*lastSequence = *message.S
				fmt.Println("ReceiveEvents: Dispatch event received, forwarding to incoming events channel.")
				incomingEvents <- message
			// Unknown opcode
			default:
				fmt.Println("ReceiveEvents: Unknown opcode received:", message.Op)
			}
		}

	}
}

//-------------------------------------------------------
//                      Disconnect Session
//-------------------------------------------------------
func Disconnect(connection *websocket.Conn) {
	fmt.Println("Disconnecting from the gateway...")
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
	var token *string = new(string)
	*sessionId = "NONE"
	*lastSequence = 0
	*heartbeatInterval = 0
	*resumeGatewayURL = ""
	*token = "MTU2MDQ5NjUzMjIzMzUyNzM4Ng.GNLrWG.vr-8dNThWquA3p5Xc7tDUlVQs_Y_UCrHl3qDb8"

	incomingEvents := make(chan *GatewayPayload)
	reconnectEvents := make(chan ChannelCommunication)

	//--------------------------------------------------
	// Start the handle events go routine.
	//--------------------------------------------------
	wg.Go(func() {
		HandleEvents(incomingEvents, lastSequence, resumeGatewayURL, sessionId)
	})


	// Create the connection
	fmt.Println("Main: Creating connection to the gateway...")
	websocketConnection, err := CreateConnection(heartbeatInterval)
	if err != nil || *heartbeatInterval == 0 {
		log.Fatal("Connection error:", err)
	}

	Identify(writeMutex, websocketConnection, token)
	fmt.Println("Main: Identify sent.")
	fmt.Println("Main: Connection established, starting event handlers...")
	
	//- Connection established, interval received from Hello event	
	//time.Sleep(1 * time.Second)

	wg.Go(func() {
		ReceiveEvents(ctx, writeMutex, websocketConnection, incomingEvents, lastSequence)
	})

	fmt.Println("Main: ReceiveEvents started.")
	
	//time.Sleep(8 * time.Second)
	wg.Go(func() {
		HeartBeat(ctx, writeMutex, heartbeatInterval, websocketConnection, reconnectEvents, lastSequence)
	})
	fmt.Println("Main: HeartBeat started.")

	//time.Sleep(8 * time.Second)
	fmt.Println("Main: Event handlers started. Beginning wait")

	wg.Wait()

	fmt.Println("Main: Exiting.")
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
