package server

import (
	"fmt"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)

// type Handler struct {
// 	IncomingEvents <-chan events.GatewayEvent
// 	LoggerChan chan<- LoggerEvent
// 	Context context.Context
// }

//------------------------------------------------------------------------------------
//     Event handler loop
//     Processes Dispatch (opcode 0) events received from the event listener.
//------------------------------------------------------------------------------------
func(sesh *Session) eventHandler(listening <-chan interface{}, handlerChan <-chan events.GatewayEvent, sendChan <-chan SendEvent) {
	for {
		select {

		case <-sesh.SeshContext.Done():
			return

		case event := <-handlerChan:
			// Process incoming events here
			sesh.SendLogEvent("INFO", fmt.Sprintf("EventHandler: Received event: %+v", event))

		case <-listening:
			fmt.Println("Handler: Listening Channel Closed")
			return

		}
	}
}