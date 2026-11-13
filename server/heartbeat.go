package server

import (
	"context"
	"fmt"
	"time"
)

//----------------
// type 1 -> send heartbeat
// type 2 -> heartbeat ack
// type 3 -> reset
// type 4 -> set interval
// type 5 -> stop
type HeartbeatEvent struct {
	Type     int
	Interval int
}

type HeartbeatLoop struct {
	Context           context.Context
	Sequence          *int
	HeartbeatChan     <-chan HeartbeatEvent
	SendChan          chan<- OutgoingMessage
	LoggerChan        chan<- LoggerEvent
	ServerChan        chan<- ServerEvent
	LastInterval      time.Time
	NextInterval      time.Time
}

func (hbeatloop *HeartbeatLoop) Log(level, message string) {
	hbeatloop.LoggerChan <- LoggerEvent{
		Level:   level,
		Message: message,
	}
}

//------------------------------------------------------------------------------------
//     Heartbeat loop
//     Handles the periodic heartbeat signal to ensure the system is alive.
//     Needs to be able to reset the heartbeat timer and the loop itself if needed.
//------------------------------------------------------------------------------------
func(hbeatloop *HeartbeatLoop) HeartBeat() {
	heartbeatAck := false
	heartbeatInterval := 0

	for {
		select {

		case <-hbeatloop.Context.Done():
			hbeatloop.Log("INFO", "HeartBeat: Context cancelled, stopping heartbeat loop.")
			return

		case event := <-hbeatloop.HeartbeatChan:
			hbeatloop.Log("INFO", fmt.Sprintf("HeartBeat: Received heartbeat event. event: %+v", event))
			
			switch event.Type {
			
			case 1:
				if *hbeatloop.Sequence == 0 {
					hbeatloop.Log("INFO", "HeartBeat: Sequence is nil, sending heartbeat with null sequence.")
					beatEvent := `{"op":1,"d":null}`
					data := []byte(beatEvent)
					hbeatloop.SendChan <- OutgoingMessage{
						Type: "Heartbeat",
						Data: data,
					}
				} else {
					beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *hbeatloop.Sequence)
					data := []byte(beatEvent)
					hbeatloop.Log("INFO", fmt.Sprintf("HeartBeat: Sending heartbeat with sequence: %d", *hbeatloop.Sequence))
					// ---- Send heartbeat message to the gateway ----
					hbeatloop.SendChan <- OutgoingMessage{
						Type: "Heartbeat",
						Data: data,
					}
				}
			
			case 2:
				hbeatloop.Log("INFO", "HeartBeat: Heartbeat ACK received.")
				heartbeatAck = true
			
			case 3:
				hbeatloop.Log("INFO", "HeartBeat: Reset received.")
				hbeatloop.LastInterval = time.Time{}
				hbeatloop.Log("INFO", "HeartBeat: Last interval reset.")
				hbeatloop.NextInterval = time.Time{}
				hbeatloop.Log("INFO", "HeartBeat: Next interval reset.")
				heartbeatAck = false
				hbeatloop.Log("INFO", "HeartBeat: Heartbeat ACK reset.")
				hbeatloop.ServerChan <- ServerEvent{Type: 5, Data: "Heartbeat"} // notify server manager that heartbeat stopped
				hbeatloop.Log("INFO", "HeartBeat: Heartbeat loop reset.")
			
			case 4:
				hbeatloop.Log("INFO", "HeartBeat: Set interval received.")
				hbeatloop.LastInterval = time.Now()
				heartbeatInterval = event.Interval
				hbeatloop.NextInterval = hbeatloop.LastInterval.Add(time.Duration(heartbeatInterval) * time.Millisecond)
			
			case 5:
				hbeatloop.Log("INFO", "HeartBeat: Stopping")
				return
			}

		default:
			if !hbeatloop.LastInterval.IsZero() && time.Now().After(hbeatloop.NextInterval) {
				if !heartbeatAck {
					hbeatloop.Log("WARNING", "HeartBeat: Heartbeat not acknowledged, resending...")
				}
				hbeatloop.Log("INFO", "HeartBeat: Sending heartbeat...")
				beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *hbeatloop.Sequence)
				data := []byte(beatEvent)
				// ---- Send heartbeat message to the gateway ----
				hbeatloop.SendChan <- OutgoingMessage{
					Type: "Heartbeat",
					Data: data,
				}
				hbeatloop.Log("INFO", "HeartBeat: Heartbeat sent.")
				hbeatloop.LastInterval = time.Now()
				hbeatloop.NextInterval = hbeatloop.LastInterval.Add(time.Duration(heartbeatInterval) * time.Millisecond)
				heartbeatAck = false
			} else {
				time.Sleep(10 * time.Millisecond)
				continue
			}
		}
	}
}
