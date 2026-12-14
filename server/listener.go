package server

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"
	"github.com/gorilla/websocket"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)

// Minimal structures for Gateway communication
type GatewayPayload struct {
	Op int              `json:"op"`
	D  *json.RawMessage `json:"d,omitempty"`
	S  *int             `json:"s,omitempty"`
	T  string          `json:"t,omitempty"`
}

//---------------
// type 1 -> stop looping
type ListenerEvent struct {
	Type int
	Data any
}

//-----------------------------------------------------------------------------------------------------------------------------------------
// listen polls the websocket connection for events, it will stop when the
// listening channel is closed, or an error occurs.
//-----------------------------------------------------------------------------------------------------------------------------------------
func (sesh *Session) listen(wsConn *websocket.Conn, listening <-chan interface{}) {
	if listening == nil || wsConn == nil {
		return
	}

	sesh.SendLogEvent("info", "Listen() called")

	for {

		if listening == nil || wsConn == nil {
			fmt.Println("Listen: Websocket connection or listening channel is nil")
			return
		}

		sesh.SendLogEvent("INFO", "Listen: Reading message from websocket")

		_, message, err := wsConn.ReadMessage()

		sesh.SendLogEvent("INFO", "Listen: Message read from websocket")

		if err != nil {

			// Detect if we have been closed manually. If a Close() has already
			// happened, the websocket we are listening on will be different to
			// the current session. because its recreated when open is called.
			sesh.RLock()
			sameConnection := sesh.Conn == wsConn
			sesh.RUnlock()

			if sameConnection {

				sesh.SendLogEvent("warning", fmt.Sprintf("Listen: error reading from gateway %s websocket, %s", sesh.Gateway, err))
				// There has been an error reading, close the websocket so that
				// OnDisconnect event is emitted.
				err := sesh.Close()
				if err != nil {
					sesh.SendLogEvent("warning", fmt.Sprintf("Listen: error closing session connection, %s", err))
				}

				sesh.SendLogEvent("info", "Listen: calling reconnect() now")
				sesh.reconnect()
			}

			return
		}

		select {

		case <-listening:
			fmt.Println("Listen: Listening channel closed")
			return

		case <-sesh.SeshContext.Done():
			fmt.Println("Listen: Session context done")
			return

		default:
			sesh.OnEvent(message)

		}
	}
}


//-----------------------------------------------------------------------------------------------------------------------------------------
// OnEvent handles incoming gateway events and takes appropriate actions based on the event type.
//-----------------------------------------------------------------------------------------------------------------------------------------
func(sesh *Session) OnEvent(event []byte) (*GatewayPayload, error) {
	// Handle incoming event
	newEvent := new(GatewayPayload)
	err := json.Unmarshal(event, &newEvent)
	if err != nil {
		sesh.SendLogEvent("error", fmt.Sprintf("OnEvent: Error unmarshaling event: %v", err))
		return nil, err
	}

	switch newEvent.Op {
	//------------------------------------------------------------------------------------
	//                             DISPATCH
	//------------------------------------------------------------------------------------
	case 0:
		sesh.SendLogEvent("info", fmt.Sprintf("OnEvent: Dispatch -- 0 -- event received: %s", string(event)))
		ev, err := events.GenerateReceivedEvent(event)
		if err != nil {
			sesh.SendLogEvent("error", fmt.Sprintf("OnEvent: Error generating received event: %v", err))
			return newEvent, err
		}
		sesh.HandlerChannel <- ev.(events.GatewayEvent)
		return newEvent, nil

	//------------------------------------------------------------------------------------
	//                             HEARTBEAT
	//------------------------------------------------------------------------------------
	case 1:
		sesh.SendLogEvent("info", "OnEvent: Heartbeat -- 1 -- received")
		sesh.socketMutex.Lock()
		err = sesh.Conn.WriteJSON(heartbeatOp{1, atomic.LoadInt64(&sesh.Sequence)})
		sesh.socketMutex.Unlock()
		if err != nil {
			sesh.SendLogEvent("error", fmt.Sprintf("OnEvent: Error sending heartbeat: %v", err))
			return nil, err
		}
		return newEvent, nil

	//------------------------------------------------------------------------------------
	//                             RECONNECT
	//------------------------------------------------------------------------------------
	case 7:
		sesh.SendLogEvent("info", "OnEvent: Reconnect -- 7 -- received")
		sesh.CloseWithCode(websocket.CloseServiceRestart)
		sesh.reconnect()
		return newEvent, nil
	
	//------------------------------------------------------------------------------------
	//                             INVALID SESSION
	//------------------------------------------------------------------------------------
	case 9:
		sesh.SendLogEvent("info", "OnEvent: Invalid Session -- 9 -- received")
		sesh.CloseWithCode(websocket.CloseServiceRestart)
		var resumable bool
		if err := json.Unmarshal([]byte(*newEvent.D), &resumable); err != nil {
			sesh.SendLogEvent("error", fmt.Sprintf("OnEvent: Error unmarshaling invalid session event: %v", err))
			return newEvent, err
		}

		if !resumable {
			sesh.SendLogEvent("info", "OnEvent: Gateway session is not resumable, discarding its information")
			sesh.ResumeGatewayUrl = ""
			sesh.SessionID = ""
			atomic.StoreInt64(&sesh.Sequence, 0)
		}

		sesh.reconnect()
		return newEvent, nil

	//------------------------------------------------------------------------------------
	//                             HELLO
	//------------------------------------------------------------------------------------
	case 10:
		// Let the session.Open() handle the Hello event
		// Hello
		sesh.SendLogEvent("info", "OnEvent: Hello -- 10 -- received")
		return newEvent, nil
	
	//------------------------------------------------------------------------------------
	//                             HEARTBEAT ACK
	//------------------------------------------------------------------------------------
	case 11:
		// Heartbeat ACK
		sesh.SendLogEvent("info", "OnEvent: Heartbeat ACK -- 11 -- received")
		sesh.Lock()
		sesh.LastHeartbeatAck = time.Now().UTC()
		sesh.Unlock()
		return newEvent, nil
	
	//------------------------------------------------------------------------------------
	//                             UNKNOWN OP CODE
	//------------------------------------------------------------------------------------
	default:
		sesh.SendLogEvent("warning", fmt.Sprintf("OnEvent: Unknown op code: %d", newEvent.Op))
		return newEvent, nil
	}
	
}
