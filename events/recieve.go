package events

import (
	"github.com/Novaic-Solutions/golang_discord_module/data/user"
	"github.com/Novaic-Solutions/golang_discord_module/data/guild"
	"github.com/Novaic-Solutions/golang_discord_module/data/application"
)


// Opcode constants for Discord Gateway Recieve Events

// Dispatch        -> 0   - Dispatched when an event occurs, used for most events
// Heartbeat       -> 1   - Sent periodically by the client to keep the connection alive
// Reconnect       -> 7   - Sent by the server to request the client to reconnect
// Invalid Session -> 9   - Sent by the server when the session is invalid and the client should reconnect and identify again
// Hello           -> 10   - Sent by the server to the client to initiate the connection and provide the heartbeat interval
// Heartbeat ACK   -> 11   - Sent by the server to acknowledge a received heartbeat

type RecieveEvent struct {
	Op *int
	D any
	S *int
	T *string
}

type HelloEvent struct {
	Heartbeat_interval *int `json:"heartbeat_interval,omitempty"`
}

type ReadyEvent struct {
	V *int `json:"v,omitempty"`
	User *user.User `json:"user,omitempty"`
	Guilds []guild.UnavailableGuild `json:"guilds,omitempty"`
	Session_id *string `json:"session_id,omitempty"`
	Resume_gateway_url *string `json:"resume_gateway_url,omitempty"`
	Shard *[]int `json:"shard,omitempty"`
	Application *application.Application `json:"application,omitempty"`
}

type ResumedEvent struct {
	Shard *[]int `json:"shard,omitempty"`
	
}

