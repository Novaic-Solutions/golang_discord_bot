package server

import (
//	"fmt"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)

//-------------------------------------------------------
//   Tracks the current state of the session
//   GuildStates maps guild IDs to their current state
//-------------------------------------------------------
type SessionState struct {
	GuildStates map[string]GuildState
}

//-------------------------------------------------------
//   Tracks the current state of a guild
//   UserStates maps user IDs to their current state
//   Interactions maps interaction IDs to their current state
//-------------------------------------------------------
type GuildState struct {
	GuildId string
	UserStates map[string]UserState
	Interactions map[string]InteractionState
}

//-------------------------------------------------------
//   Tracks the current state off a user within a guild
//-------------------------------------------------------
type UserState struct {
	UserId string
	Presence string
}

//-------------------------------------------------------
//   Tracks the current state of an interaction between
//   a user and the bot within a channel and guild
//   Interactions is a list of all interactions for this state
//   where the last element represents the most recent interaction
//-------------------------------------------------------
type InteractionState struct {
	Ongoing bool
	UserId string
	ChannelId string
	GuildId string
	Interactions []events.InteractionCreate
}