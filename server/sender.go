package server

import (
	"fmt"
	"github.com/gorilla/websocket"
)

type SendEvent struct {
	Type string
	Data interface{}
}

func (sesh *Session) sender(wsConn *websocket.Conn, listening <-chan interface{}, sendChan <-chan SendEvent) {
	sesh.SendLogEvent("info", "Sender: Starting")

	for {
		select {
		
		case <-sesh.SeshContext.Done():
			//sesh.SendLogEvent("info", "Sender: Stopping")
			return

		case sendEvent := <-sendChan:
			sesh.socketMutex.Lock()
			
			err := wsConn.WriteJSON(sendEvent.Data)
			if err != nil {
				sesh.SendLogEvent("error", fmt.Sprintf("Sender: Failed to send event: %v", err))
			}

			sesh.socketMutex.Unlock()
		case <-listening:
			fmt.Println("Sender: Listening channel closed")
			return
		}
	}

}
