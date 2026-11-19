package server
import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)


// Minimal structures for Gateway communication
type GatewayPayload struct {
	Op int              `json:"op"`
	D  *json.RawMessage `json:"d,omitempty"`
	S  *int             `json:"s,omitempty"`
	T  *string          `json:"t,omitempty"`
}

//---------------
// type 1 -> stop looping
type ListenerEvent struct {
	Type int
	Data any
}

// //---------------
// type Listener struct {
// 	Connection    *websocket.Conn
// 	Ctx           context.Context
// 	ListenerChan  <-chan ListenerEvent
// 	EventHandler  chan<- IncomingEvent
// 	LoggerChan   chan<- LoggerEvent
// 	HeartbeatChan chan<- HeartbeatEvent
// 	SendChan      chan<- OutgoingMessage
// 	ServerChan    chan<- ServerEvent
// }

// func (listener *Listener) Log(level, message string) {
// 	listener.LoggerChan <- LoggerEvent{
// 		Level:   level,
// 		Message: message,
// 	}
// }

func OnEvent(event []byte) {
	// Handle incoming event
	newEvent := new(GatewayPayload)
	err := json.Unmarshal(event, &newEvent)
	if err != nil {
		fmt.Printf("OnEvent: Error unmarshaling event: %v\n", err)
		return
	}

	switch newEvent.Op {
	case 0:
		// Dispatch event
		fmt.Printf("OnEvent: Dispatch event received: %s\n", string(event))
	case 1:
		// Heartbeat
		fmt.Println("OnEvent: Heartbeat received")
	case 7:
		// Reconnect
		fmt.Println("OnEvent: Reconnect received")
	case 9:
		// Invalid Session
		fmt.Println("OnEvent: Invalid Session received")
	case 10:
		// Hello
		fmt.Println("OnEvent: Hello received")
	case 11:
		// Heartbeat ACK
		fmt.Println("OnEvent: Heartbeat ACK received")
	default:
		fmt.Printf("OnEvent: Unknown op code: %d\n", newEvent.Op)
	}
	
}

//------------------------------------------------------------------------------------
//     Event listener loop
//     Listens for incoming events and passes them to the event handler.
//------------------------------------------------------------------------------------
func(sesh *Session) EventListener(ctx context.Context, listenerChan <-chan ListenerEvent) {
	// loop over all incoming events from the WebSocketConnection
	//    - Switch to check the op codes 
	//    - Pass dispatch events (opcode 0) to the event handler
	for {
		select {

		case <-ctx.Done():
			sesh.SendLogEvent("info", "EventListener: Context cancelled, stopping event reception.")
			return

		case listenerEvent := <-listenerChan:
			if listenerEvent.Type == 1 {
				listener.Log("INFO", "EventListener: Stop looping message received.")
				listener.ServerChan <- ServerEvent{Type: 5, Data: "Listener"} // notify server manager that listener stopped
				return
			}

		default:
			message := new(GatewayPayload)

			_, msg, err := listener.Connection.ReadMessage()
			if err != nil {
				if err, ok := err.(*websocket.CloseError); ok {
					listener.Log("ERROR", fmt.Sprintf("EventListener: WebSocket close error received: %v", err))
					listener.ServerChan <- CheckErrorCode(err)
				}
				time.Sleep(5 * time.Second)
				continue
			}
			listener.Log("INFO", fmt.Sprintf("EventListener: Message received: %s", string(msg)))

			err = json.Unmarshal(msg, &message)
			if err != nil {
				listener.Log("ERROR", fmt.Sprintf("EventListener: Error unmarshaling JSON: %v", err))
				time.Sleep(5 * time.Second)
				continue
			}
			//----------------------------------------------
			// Handle op codes from the gateway payload
			//----------------------------------------------
			switch message.Op {

			case 11:
				listener.Log("INFO", "EventListener: Heartbeat ACK received.")
				listener.HeartbeatChan <- HeartbeatEvent{Type: 2}

			case 10:
				listener.Log("INFO", "EventListener: Hello event received.")
				helloEvent := events.HelloEvent{}
				err := json.Unmarshal(*message.D, &helloEvent)
				if err != nil {
					listener.Log("ERROR", fmt.Sprintf("EventListener: Error unmarshaling Hello event: %v", err))
					return
				}
				// tell heartbeat loop to set interval based on the hello event's heartbeat interval
				listener.HeartbeatChan <- HeartbeatEvent{Type: 4, Interval: int(helloEvent.Heartbeat_interval)}
				listener.HeartbeatChan <- HeartbeatEvent{Type: 1}

			case 9:
				listener.Log("WARNING", "EventListener: Invalid session received.")
				listener.ServerChan <- ServerEvent{Type: 4, Data: false}

			case 7:
				listener.Log("INFO", "EventListener: Reconnect requested.")
				listener.ServerChan <- ServerEvent{Type: 4, Data: true}

			case 1:
				listener.Log("INFO", "EventListener: Heartbeat request received.")
				listener.HeartbeatChan <- HeartbeatEvent{Type: 1}

			//----------------------------------------------
			// Handle dispatch events (opcode 0)
			//----------------------------------------------
			case 0:
				listener.ServerChan <- ServerEvent{Type: 2, Data: *message.S}
				//----------------------------------------------
				// Handle READY dispatch event specifically
				// because this is used for the connection
				// establishment and resumption of the session
				//----------------------------------------------
				if *message.T == "READY" {
					listener.Log("INFO", "EventListener: READY event processing started.")
					readyEvent := events.ReadyEvent{}
					err := json.Unmarshal(*message.D, &readyEvent)
					if err != nil {
						listener.Log("ERROR", fmt.Sprintf("EventListener: Error unmarshaling READY event: %v", err))
						return
					}

					listener.Log("INFO", "EventListener: READY event received. Sending session ID and resume URL to server manager.")
					listener.ServerChan <- ServerEvent{Type: 1, Data: readyEvent.Session_id}
					listener.ServerChan <- ServerEvent{Type: 3, Data: readyEvent.Resume_gateway_url}

				} else {
					listener.Log("INFO", fmt.Sprintf("EventListener: Dispatch event received: %s", *message.T))
					listener.EventHandler <- IncomingEvent{Type: *message.T, Data: message}
				}

			default:
				listener.Log("WARNING", fmt.Sprintf("EventListener: Unknown opcode received: %v", message.Op))
				continue
			}

			time.Sleep(time.Millisecond * 50)
			continue
		}
	}
}
