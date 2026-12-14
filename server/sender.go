package server

import (
	"fmt"
	//"github.com/gorilla/websocket"
)

type SendEvent struct {
	Type string
	Data interface{}
}

func (sesh *Session) sender(listening <-chan interface{}, sendChan <-chan SendEvent) {
	sesh.SendLogEvent("info", "Sender: Starting")
	if listening == nil {
		return
	}
	
	for {
		select {
		
		case <-sesh.SeshContext.Done():
			return

		case sendEvent := <-sendChan:
			sesh.SendLogEvent("info", fmt.Sprintf("Sender: Sending event of type %s", sendEvent.Type))
			
		case <-listening:
			sesh.SendLogEvent("info","Sender: Listening channel closed")
			return
		}
	}

}
