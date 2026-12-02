package server

import (
	"fmt"
	"golang.org/x/net/websocket"
)

type SendEvent struct {
	Type string
	Data interface{}
}

func (sesh *Session) sender(wsConn *websocket.Conn, sendChan <-chan SendEvent) {
	sesh.SendLogEvent("info", "Sender: Starting")

	for {
		select {
		
		case <-sesh.SeshContext.Done():
			sesh.SendLogEvent("info", "Sender: Stopping")
			return

		case sendEvent := <-sendChan:
			sesh.socketMutex.Lock()
			
			err := wsConn.WriteJSON(sendEvent)
			if err != nil {
				sesh.SendLogEvent("error", fmt.Sprintf("Sender: Failed to send event: %v", err))
			}
			sesh.socketMutex.Unlock()
		}
	}
}
