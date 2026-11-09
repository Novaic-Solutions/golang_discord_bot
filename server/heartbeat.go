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
	ServerChan        chan<- ServerEvent
	LastInterval      time.Time
	NextInterval      time.Time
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
			fmt.Println("HeartBeat: Context cancelled, stopping heartbeat loop.")
			return

		case event := <-hbeatloop.HeartbeatChan:
			fmt.Println("HeartBeat: Received heartbeat event. event:", event)
			
			switch event.Type {
			
			case 1:
				if *hbeatloop.Sequence == 0 {
					fmt.Println("HeartBeat: Sequence is nil, sending heartbeat with null sequence.")
					beatEvent := `{"op":1,"d":null}`
					data := []byte(beatEvent)
					hbeatloop.SendChan <- OutgoingMessage{
						Type: "Heartbeat",
						Data: data,
					}
				} else {
					beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *hbeatloop.Sequence)
					data := []byte(beatEvent)
					fmt.Println("HeartBeat: Sending heartbeat with sequence:", *hbeatloop.Sequence)
					// ---- Send heartbeat message to the gateway ----
					hbeatloop.SendChan <- OutgoingMessage{
						Type: "Heartbeat",
						Data: data,
					}
				}
			
			case 2:
				fmt.Println("HeartBeat: Heartbeat ACK received.")
				heartbeatAck = true
			
			case 3:
				fmt.Println("HeartBeat: Reset received.")
				hbeatloop.LastInterval = time.Time{}
				hbeatloop.NextInterval = time.Time{}
				heartbeatAck = false
				//hbeatloop.Sequence = new(int)
				hbeatloop.ServerChan <- ServerEvent{Type: 5, Data: "Heartbeat"} // notify server manager that heartbeat stopped
			
			case 4:
				fmt.Println("HeartBeat: Set interval received.")
				hbeatloop.LastInterval = time.Now()
				heartbeatInterval = event.Interval
				hbeatloop.NextInterval = hbeatloop.LastInterval.Add(time.Duration(heartbeatInterval) * time.Millisecond)
			
			case 5:
				fmt.Println("HeartBeat: Stopping")
				return
			}

		default:
			if !hbeatloop.LastInterval.IsZero() && time.Now().After(hbeatloop.NextInterval) {
				if !heartbeatAck {
					fmt.Println("HeartBeat: Heartbeat not acknowledged, resending...")
				}
				fmt.Println("HeartBeat: Sending heartbeat...")
				beatEvent := fmt.Sprintf(`{"op":1,"d":%d}`, *hbeatloop.Sequence)
				data := []byte(beatEvent)
				// ---- Send heartbeat message to the gateway ----
				hbeatloop.SendChan <- OutgoingMessage{
					Type: "Heartbeat",
					Data: data,
				}
				fmt.Println("HeartBeat: Heartbeat sent.")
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
