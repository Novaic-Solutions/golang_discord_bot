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

func(sesh *Session) OnEvent(event []byte) (*GatewayPayload, error) {
	// Handle incoming event
	newEvent := new(GatewayPayload)
	err := json.Unmarshal(event, &newEvent)
	if err != nil {
		fmt.Printf("OnEvent: Error unmarshaling event: %v\n", err)
		return nil, err
	}

	switch newEvent.Op {
	case 0:
		// Dispatch event
		fmt.Printf("OnEvent: Dispatch event received: %s\n", string(event))
		return newEvent, nil
	case 1:
		// Heartbeat
		fmt.Println("OnEvent: Heartbeat received")
		return newEvent, nil
	case 7:
		// Reconnect
		fmt.Println("OnEvent: Reconnect received")
		return newEvent, nil
	case 9:
		// Invalid Session
		fmt.Println("OnEvent: Invalid Session received")
		return newEvent, nil
	case 10:
		// Let the session.Open() handle the Hello event
		// Hello
		fmt.Println("OnEvent: Hello received")
		return newEvent, nil
	case 11:
		// Heartbeat ACK
		fmt.Println("OnEvent: Heartbeat ACK received")
		return newEvent, nil
	default:
		fmt.Printf("OnEvent: Unknown op code: %d\n", newEvent.Op)
		return newEvent, nil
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
				sesh.SendLogEvent("info", "EventListener: Stop looping message received.")
				sesh.ServerChan <- ServerEvent{Type: 5, Data: "Listener"} // notify server manager that listener stopped
				return
			}

		default:
			message := new(GatewayPayload)

			_, msg, err := sesh.Conn.ReadMessage()
			if err != nil {
				if err, ok := err.(*websocket.CloseError); ok {
					sesh.SendLogEvent("error", fmt.Sprintf("EventListener: WebSocket close error received: %v", err))
					sesh.ServerChan <- CheckErrorCode(err)
				}
				time.Sleep(5 * time.Second)
				continue
			}
			sesh.SendLogEvent("info", fmt.Sprintf("EventListener: Message received: %s", string(msg)))

			err = json.Unmarshal(msg, &message)
			if err != nil {
				sesh.SendLogEvent("error", fmt.Sprintf("EventListener: Error unmarshaling JSON: %v", err))
				time.Sleep(5 * time.Second)
				continue
			}
			//----------------------------------------------
			// Handle op codes from the gateway payload
			//----------------------------------------------
			switch message.Op {

			case 11:
				sesh.SendLogEvent("info", "EventListener: Heartbeat ACK received.")
				sesh.HeartbeatChan <- HeartbeatEvent{Type: 2}

			case 10:
				sesh.SendLogEvent("info", "EventListener: Hello event received.")
				helloEvent := events.HelloEvent{}
				err := json.Unmarshal(*message.D, &helloEvent)
				if err != nil {
					sesh.SendLogEvent("error", fmt.Sprintf("EventListener: Error unmarshaling Hello event: %v", err))
					return
				}
				// tell heartbeat loop to set interval based on the hello event's heartbeat interval
				sesh.HeartbeatChan <- HeartbeatEvent{Type: 4, Interval: int(helloEvent.Heartbeat_interval)}
				sesh.HeartbeatChan <- HeartbeatEvent{Type: 1}

			case 9:
				sesh.SendLogEvent("warning", "EventListener: Invalid session received.")
				sesh.ServerChan <- ServerEvent{Type: 4, Data: false}

			case 7:
				sesh.SendLogEvent("info", "EventListener: Reconnect requested.")
				sesh.ServerChan <- ServerEvent{Type: 4, Data: true}

			case 1:
				sesh.SendLogEvent("info", "EventListener: Heartbeat request received.")
				sesh.HeartbeatChan <- HeartbeatEvent{Type: 1}

			//----------------------------------------------
			// Handle dispatch events (opcode 0)
			//----------------------------------------------
			case 0:
				sesh.ServerChan <- ServerEvent{Type: 2, Data: *message.S}
				//----------------------------------------------
				// Handle READY dispatch event specifically
				// because this is used for the connection
				// establishment and resumption of the session
				//----------------------------------------------
				if *message.T == "READY" {
					sesh.SendLogEvent("info", "EventListener: READY event processing started.")
					readyEvent := events.ReadyEvent{}
					err := json.Unmarshal(*message.D, &readyEvent)
					if err != nil {
						sesh.SendLogEvent("error", fmt.Sprintf("EventListener: Error unmarshaling READY event: %v", err))
						return
					}

					sesh.SendLogEvent("info", "EventListener: READY event received. Sending session ID and resume URL to server manager.")
					sesh.ServerChan <- ServerEvent{Type: 1, Data: readyEvent.Session_id}
					sesh.ServerChan <- ServerEvent{Type: 3, Data: readyEvent.Resume_gateway_url}

				} else {
					sesh.SendLogEvent("info", fmt.Sprintf("EventListener: Dispatch event received: %s", *message.T))
					sesh.EventHandler <- IncomingEvent{Type: *message.T, Data: message}
				}

			default:
				sesh.SendLogEvent("warning", fmt.Sprintf("EventListener: Unknown opcode received: %v", message.Op))
				continue
			}

			time.Sleep(time.Millisecond * 50)
			continue
		}
	}
}
