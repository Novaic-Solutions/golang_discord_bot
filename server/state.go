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
	UserName string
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


func NewGuildState(CreateObject events.GuildCreate) GuildState {
	// Create User States for each member in the guild
	userStates := make(map[string]UserState)
	for _, member := range CreateObject.Members {
		userState := UserState{
			UserId: member.User.Id,
			UserName: member.User.Username,
			Presence: "offline", // set initial presence to offline
		}
		// Add the user state to the map
		// This will be added to the UserStates map in the returned GuildState
		userStates[member.User.Id] = userState
	}

	// Set presence for each user that isnt offline
	for _, pres := range CreateObject.Presences {
		if userState, ok := userStates[pres.User.Id]; ok {
			userState.Presence = pres.Status
			userStates[pres.User.Id] = userState
		}
	}
	
	return GuildState{
		GuildId: CreateObject.Id,
		UserStates: userStates,
		Interactions: make(map[string]InteractionState),
	}
}


func (interState *InteractionState) NewInteraction(CreateObject events.InteractionCreate) {

	if interState.Interactions == nil {
		interState.Interactions = make([]events.InteractionCreate, 0)
	}

	interState.Interactions = append(interState.Interactions, CreateObject)
}