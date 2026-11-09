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

type Sender struct {
	WriteMutex *sync.Mutex
	Connection *websocket.Conn
	SendChan <-chan OutgoingMessage
	ServerChan chan<- ServerEvent
	Ctx context.Context
}

//------------------------------------------------------------------------------------
//     Sends outgoing messages to the server through the WebSocket connection.
//------------------------------------------------------------------------------------
func (sender *Sender) SendMessage() {
	// Get message objects off a channel to send them through the WebSocket connection
	for {
		select {

		case <-sender.Ctx.Done():
			fmt.Println("SendMessage: Context done, exiting.")
			return

		case outMsg := <-sender.SendChan:
			
			if outMsg.Type == "cancel" {
				fmt.Println("SendMessage: Cancel message received.")
				sender.ServerChan <- ServerEvent{Type: 5, Data: "Sender"} // notify server manager that sender stopped
				return
			}

			fmt.Println("SendMessage: Sending message:", string(outMsg.Data))
			sender.WriteMutex.Lock()
			err := sender.Connection.WriteMessage(websocket.TextMessage, outMsg.Data)
			sender.WriteMutex.Unlock()
			
			if err != nil {
				fmt.Println("SendMessage: Error writing message:", err)

				if err, ok := err.(*websocket.CloseError); ok {
					fmt.Println("SendMessage: WebSocket close error code:", err.Code, "text:", err.Text)
					sender.ServerChan <- CheckErrorCode(err)
				}
				
				time.Sleep(time.Millisecond * 50)
			}

			fmt.Println("SendMessage: Message sent successfully.")
		default:
			time.Sleep(time.Millisecond * 50)
		}
	}
}