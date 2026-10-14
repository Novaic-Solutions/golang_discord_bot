package events

import (
	"github.com/Novaic-Solutions/golang_discord_module/data/user"
	"github.com/Novaic-Solutions/golang_discord_module/data/channel"
	"github.com/Novaic-Solutions/golang_discord_module/data/guild"
	"github.com/Novaic-Solutions/golang_discord_module/data/application"
	"github.com/Novaic-Solutions/golang_discord_module/data/automoderation"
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


// Auto Moderation
// inner payload (d) is an AutoModerationRule 

type AutoModerationActionExecution struct {
	Guild_id *int64 `json:"guild_id,omitempty"`
	Action *automoderation.AutoModerationAction `json:"action,omitempty"`

}

// CHANNEL 
// inner payload (d) is a Channel object
type ChannelInfo struct {
	Guild_id *int64 `json:"guild_id,omitempty"`
	Channels *[]ChannelInfoChannel `json:"channels,omitempty"`
}

type ChannelInfoChannel struct {
	Id *int64 `json:"id,omitempty"`
	Status *string `json:"status,omitempty"`
	Voice_start_time *int `json:"voice_start_time,omitempty"` // unix timestamp
}

type VoiceChannelStatusUpdate struct {
	Id *int64 `json:"id,omitempty"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Status *string `json:"status,omitempty"` // unix timestamp
}

type VoiceChannelStartTimeUpdate struct {
	Id *int64 `json:"id,omitempty"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Voice_start_time *int `json:"voice_start_time,omitempty"` // unix timestamp
}

// Thread  Events

// ThreadCreate  - inner payload (d) is a Thread object

// ThreadUpdate  - inner payload (d) is a Thread object

// ThreadDelete  - inner payload (d) is a Thread object

// ThreadListSync  - inner payload (d) is a Thread List Sync object
type ThreadListSync struct {
	Guild_id *int64 `json:"guild_id,omitempty"`
	Channel_ids *[]int64 `json:"channel_ids,omitempty"`
	Threads *[]channel.Channel `json:"threads,omitempty"`
	Members *[]channel.ThreadMember `json:"members,omitempty"`
}

// ThreadMemberUpdate  - inner payload (d) is a Thread Member object
//				         Member object has added field, guild_id
type ThreadMemberUpdate struct {
	Guild_id *int64 `json:"guild_id,omitempty"`
	Member *channel.ThreadMember `json:"member,omitempty"`
}

type ThreadMemberUpdateEvent struct {
	Id *int64 `json:"id,omitempty"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Member_count *int `json:"member_count,omitempty"`
	Added_members *[]channel.ThreadMember `json:"added_members,omitempty"`
	Removed_members_ids *[]int64 `json:"removed_members_ids,omitempty"`
}


type ChannelPinsUpdate struct {
	Guild_id *int64 `json:"guild_id,omitempty"`
	Channel_id *int64 `json:"channel_id,omitempty"`
	Last_pin_timestamp *string `json:"last_pin_timestamp,omitempty"` // unix timestamp
}

type GuildCreate
