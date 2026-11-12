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
	LoggerChan chan<- LoggerEvent
	Ctx context.Context
}

func (sender *Sender) Log(level, message string) {
	sender.LoggerChan <- LoggerEvent{
		Level:   level,
		Message: message,
	}
}

//------------------------------------------------------------------------------------
//     Sends outgoing messages to the server through the WebSocket connection.
//------------------------------------------------------------------------------------
func (sender *Sender) SendMessage() {
	// Get message objects off a channel to send them through the WebSocket connection
	for {
		select {

		case <-sender.Ctx.Done():
			sender.Log("INFO", "SendMessage: Context done, exiting.")
			return

		case outMsg := <-sender.SendChan:
			
			if outMsg.Type == "cancel" {
				sender.Log("INFO", "SendMessage: Cancel message received.")
				sender.ServerChan <- ServerEvent{Type: 5, Data: "Sender"} // notify server manager that sender stopped
				return
			}

			sender.Log("INFO", fmt.Sprintf("SendMessage: Sending message: %s", string(outMsg.Data)))
			sender.WriteMutex.Lock()
			err := sender.Connection.WriteMessage(websocket.TextMessage, outMsg.Data)
			sender.WriteMutex.Unlock()
			
			if err != nil {
				sender.Log("ERROR", fmt.Sprintf("SendMessage: Error writing message: %v", err))

				if err, ok := err.(*websocket.CloseError); ok {
					sender.Log("ERROR", fmt.Sprintf("SendMessage: WebSocket close error code: %v text: %v", err.Code, err.Text))
					sender.ServerChan <- CheckErrorCode(err)
				}
				
				time.Sleep(time.Millisecond * 50)
			}

			sender.Log("INFO", "SendMessage: Message sent successfully.")
		default:
			time.Sleep(time.Millisecond * 50)
		}
	}
}