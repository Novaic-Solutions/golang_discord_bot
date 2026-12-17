package server

import (
	"fmt"
	"time"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)

//------------------------------------------------------------------------------------
//     Event handler loop
//     Processes Dispatch (opcode 0) events received from the event listener.
//------------------------------------------------------------------------------------
func(sesh *Session) eventHandler(listening <-chan interface{}, handlerChan <-chan events.GatewayEvent, sendChan <-chan SendEvent) {
	if listening == nil {
		return
	}

	for {
		
		sesh.SendLogEvent("info", "EventHandler: Looped")
		
		select {
		
		case <-sesh.SeshContext.Done():
			return

		case <-listening:
			sesh.SendLogEvent("info","Handler: Listening Channel Closed")
			return

		case event := <-handlerChan:
			// Process incoming events here
			sesh.SendLogEvent("info", fmt.Sprintf("EventHandler: Received event: %+v", event))
		default:
			time.Sleep(100 * time.Millisecond) // Prevent busy looping
		}
	}
}