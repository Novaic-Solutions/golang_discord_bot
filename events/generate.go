package events 

import (
	"encoding/json"
)
	

var OP_CODES = map[int]map[string]string{
	0: {
		"name": "Dispatch",
		"action": "Receive",
	},
	1: {
		"name": "Heartbeat",
		"action": "Send/Receive",
	},
	2: {
		"name": "Identify",
		"action": "Send",
	},
	3: {
		"name": "PresenceUpdate",
		"action": "Send",
	},
	4: {
		"name": "VoiceStateUpdate",
		"action": "Send",
	},
	6:{
		"name": "Resume",
		"action": "Send",
	},
	7: {
		"name": "Reconnect",
		"action": "Receive",
	},
	8: {
		"name": "RequestGuildMembers",
		"action": "Send",
	},
	9: {
		"name": "InvalidSession",
		"action": "Receive",
	},
	10: {
		"name": "Hello",
		"action": "Receive",
	},
	11: {
		"name": "HeartbeatACK",
		"action": "Receive",
	},
	12: {
		"name": "GuildSync",
		"action": "Receive",
	},
	31: {
		"name": "RequestSoundboardSounds",
		"action": "Receive",
	},
}

type RecieveEvent struct {
	Op *int `json:"op,omitempty"`
	D *string `json:"d,omitempty"`
	S *int `json:"s,omitempty"`
	T *string `json:"t,omitempty"`
}

type SendEvent struct {
	op int
	d any
}

func NewIncomingEvent(data []byte) (*RecieveEvent, error) {
	var event RecieveEvent
	err := json.Unmarshal(data, &event)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func NewOutgoingPayload(sendEvent *SendEvent) ([]byte, error) {
	return json.Marshal(sendEvent)
}

// package main

// import "fmt"

// type Message struct {
// 	Content string
// }

// var eventRegistry = map[string]func() any{
// 	"MESSAGE_CREATE": func() any {
// 		return &Message{} // or Message{} for a value
// 	},
// }

// func createEvent(eventType string) (any, bool) {
// 	ctor, ok := eventRegistry[eventType]
// 	if !ok {
// 		return nil, false
// 	}
// 	return ctor(), true
// }

// func main() {
// 	raw, ok := createEvent("MESSAGE_CREATE")
// 	if !ok {
// 		fmt.Println("unknown event")
// 		return
// 	}

// 	msg := raw.(*Message)
// 	msg.Content = "Hello!"
// 	fmt.Printf("Created: %+v\n", msg)
// }