package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

//---------------
// set Type to
// cancel to stop loop
type OutgoingMessage struct {
	Type string
	Data  []byte
}

//------------------------------------------------------------------------------------
//     Sends outgoing messages to the server through the WebSocket connection.
//------------------------------------------------------------------------------------
func(sesh *Session) SendMessage() {
	// Get message objects off a channel to send them through the WebSocket connection
	for {
		select {

		case <-sesh.Context.Done():
			sesh.SendLogEvent("info", "SendMessage: Context done, exiting.")
			return

		case outMsg := <-sesh.SendChannel:
			
			if outMsg.Type == "cancel" {
				sesh.SendLogEvent("info", "SendMessage: Cancel message received.")
				sesh.HandlerChannel <- ServerEvent{Type: 5, Data: "Sender"} // notify server manager that sender stopped
				return
			}

			sesh.SendLogEvent("info", fmt.Sprintf("SendMessage: Sending message: %s", string(outMsg.Data)))
			sesh.socketMutex.Lock()
			err := sesh.Conn.WriteMessage(websocket.TextMessage, outMsg.Data)
			sesh.socketMutex.Unlock()
			
			if err != nil {
				sesh.SendLogEvent("error", fmt.Sprintf("SendMessage: Error writing message: %v", err))

				if err, ok := err.(*websocket.CloseError); ok {
					sesh.SendLogEvent("error", fmt.Sprintf("SendMessage: WebSocket close error code: %v text: %v", err.Code, err.Text))
					sesh.HandlerChannel <- CheckErrorCode(err)
				}
				
				time.Sleep(time.Millisecond * 50)
			}

			sesh.SendLogEvent("info", "SendMessage: Message sent successfully.")
		default:
			time.Sleep(time.Millisecond * 50)
		}
	}
}