package server

import (
	"context"
	"fmt"
	"time"
)

//---------------
type IncomingEvent struct {
	Type string
	Data any
}

type Handler struct {
	IncomingEvents <-chan IncomingEvent
	Context context.Context
}

//------------------------------------------------------------------------------------
//     Event handler loop
//     Processes Dispatch (opcode 0) events received from the event listener.
//------------------------------------------------------------------------------------
func(handler *Handler) EventHandler() {
	for {
		select {
		case <-handler.Context.Done():
			fmt.Println("EventHandler: Context done, exiting.")
			return
		
		case event := <-handler.IncomingEvents:
			// Process incoming events here
			fmt.Println("EventHandler: Received event:", event)
		
		default:
			time.Sleep(time.Millisecond * 50)
			continue
		}
	}
}