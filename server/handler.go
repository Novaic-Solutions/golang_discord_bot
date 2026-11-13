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
	LoggerChan chan<- LoggerEvent
	Context context.Context
}

func (handler *Handler) Log(level, message string) {
	handler.LoggerChan <- LoggerEvent{
		Level:   level,
		Message: message,
	}
}

//------------------------------------------------------------------------------------
//     Event handler loop
//     Processes Dispatch (opcode 0) events received from the event listener.
//------------------------------------------------------------------------------------
func(handler *Handler) EventHandler() {
	for {
		select {
		case <-handler.Context.Done():
			handler.Log("INFO", "EventHandler: Context cancelled, stopping event handler loop.")
			return
		
		case event := <-handler.IncomingEvents:
			// Process incoming events here
			handler.Log("INFO", fmt.Sprintf("EventHandler: Received event: %+v", event))
		
		default:
			time.Sleep(time.Millisecond * 50)
			continue
		}
	}
}