package server
import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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

//---------------
type Listener struct {
	Connection    *websocket.Conn
	Ctx           context.Context
	ListenerChan  <-chan ListenerEvent
	EventHandler  chan<- IncomingEvent
	HeartbeatChan chan<- HeartbeatEvent
	SendChan      chan<- OutgoingMessage
	ServerChan    chan<- ServerEvent
}

//------------------------------------------------------------------------------------
//     Event listener loop
//     Listens for incoming events and passes them to the event handler.
//------------------------------------------------------------------------------------
func(listener *Listener) EventListener() {
	// loop over all incoming events from the WebSocketConnection
	//    - Switch to check the op codes 
	//    - Pass dispatch events (opcode 0) to the event handler
	for {
		select {

		case <-listener.Ctx.Done():
			fmt.Println("EventListener: Context cancelled, stopping event reception.")
			return

		case listenerEvent := <-listener.ListenerChan:
			if listenerEvent.Type == 1 {
				fmt.Println("EventListener: Stop looping message received.")
				listener.ServerChan <- ServerEvent{Type: 5, Data: "Listener"} // notify server manager that listener stopped
				return
			}

		default:
			message := new(GatewayPayload)

			_, msg, err := listener.Connection.ReadMessage()
			if err != nil {
				if err, ok := err.(*websocket.CloseError); ok {
					fmt.Println("EventListener: WebSocket close error received:", err)
					listener.ServerChan <- CheckErrorCode(err)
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
				listener.HeartbeatChan <- HeartbeatEvent{Type: 2}

			case 10:
				fmt.Println("EventListener: Hello event received.")
				helloEvent := events.HelloEvent{}
				err := json.Unmarshal(*message.D, &helloEvent)
				if err != nil {
					log.Println("Error unmarshaling Hello event:", err)
					return
				}
				// tell heartbeat loop to set interval based on the hello event's heartbeat interval
				listener.HeartbeatChan <- HeartbeatEvent{Type: 4, Interval: int(helloEvent.Heartbeat_interval)}
				listener.HeartbeatChan <- HeartbeatEvent{Type: 1}

			case 9:
				fmt.Println("EventListener: Invalid session received.")
				listener.ServerChan <- ServerEvent{Type: 4, Data: false}

			case 7:
				fmt.Println("EventListener: Reconnect requested.")
				listener.ServerChan <- ServerEvent{Type: 4, Data: true}

			case 1:
				fmt.Println("EventListener: Heartbeat request received.")
				listener.HeartbeatChan <- HeartbeatEvent{Type: 1}

			case 0:
				listener.ServerChan <- ServerEvent{Type: 2, Data: *message.S}
				if *message.T == "READY" {
					fmt.Println("EventListener: READY event processing started.")
					readyEvent := events.ReadyEvent{}
					err := json.Unmarshal(*message.D, &readyEvent)
					if err != nil {
						log.Println("Error unmarshaling READY event:", err)
						return
					}
					fmt.Println("EventListener: READY event received.")
					fmt.Println("EventListener: Sending session ID and resume URL to server manager.")
					listener.ServerChan <- ServerEvent{Type: 1, Data: readyEvent.Session_id}
					listener.ServerChan <- ServerEvent{Type: 3, Data: readyEvent.Resume_gateway_url}

				} else {
					fmt.Println("EventListener: Dispatch event received:", *message.T)
					listener.EventHandler <- IncomingEvent{Type: *message.T, Data: message}
				}

			default:
				fmt.Println("EventListener: Unknown opcode received:", message.Op)
				continue
			}
		
			time.Sleep(time.Millisecond * 50)
			continue
		}
	}
}
