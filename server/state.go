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
	ChannelId string
	GuildId string
	Interactions []InteractionIdentifier
}

// TODO: Do something with the Data field of the interaction
type InteractionIdentifier struct {
	InteractionId string
	UserId string
	Type int
	ChannelId string
	Data any
	Token string
}


func(sesh *Session) NewSessionState() {
	sesh.State = SessionState{
		GuildStates: make(map[string]GuildState),
	}
}

//-------------------------------------------------------
//   Creates a new GuildState from a GuildCreate event
//-------------------------------------------------------
func NewGuildState(CreateObject *events.GuildCreate) GuildState {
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

//-------------------------------------------------------
//   Creates a new InteractionIdentifier from an InteractionCreate event
//-------------------------------------------------------
func NewInteractionIdentifier(interObj events.InteractionCreate) InteractionIdentifier {
	return InteractionIdentifier{
		InteractionId: interObj.Id,
		UserId: interObj.User.Id,
		Type: interObj.Type,
		ChannelId: interObj.Channel_id,
		Data: interObj.Data,
		Token: interObj.Token,
	}
}

func(sesh *Session) UpdateUserPresence(presObj events.Presence) {
	if userState, ok := sesh.State.GuildStates[presObj.Guild_id].UserStates[presObj.User.Id]; ok {
		userState.Presence = presObj.Status
		sesh.State.GuildStates[presObj.Guild_id].UserStates[presObj.User.Id] = userState
	} else {
		// User not found in the guild, create a new UserState
		userState := UserState{
			UserId: presObj.User.Id,
			UserName: presObj.User.Username,
			Presence: presObj.Status,
		}
		sesh.State.GuildStates[presObj.Guild_id].UserStates[presObj.User.Id] = userState
	}
}

//-------------------------------------------------------
//   Remove Interaction from InteractionState
//-------------------------------------------------------
func(sesh *Session) FinishInteraction(interObj events.InteractionCreate) {
	delete(sesh.State.GuildStates[interObj.Guild_id].Interactions, interObj.User.Id)
}

//-------------------------------------------------------
//   Adds an interaction to the InteractionState
//-------------------------------------------------------
func(iState InteractionState) AddInteraction(interObj events.InteractionCreate) {
	intIdentifier := NewInteractionIdentifier(interObj)

	if iState.Interactions == nil {
		iState.Interactions = make([]InteractionIdentifier, 0)
	}

	iState.Interactions = append(iState.Interactions, intIdentifier)
}

//-------------------------------------------------------
//   Adds an interaction to the InteractionState
//-------------------------------------------------------
func(sesh *Session) TrackInteraction(interObj events.InteractionCreate) {
	if _, ok := sesh.State.GuildStates[interObj.Guild_id].Interactions[interObj.User.Id]; !ok {
		sesh.State.GuildStates[interObj.Guild_id].Interactions[interObj.User.Id] = InteractionState{
			Ongoing: true,
			ChannelId: interObj.Channel_id,
			GuildId: interObj.Guild_id,
			Interactions: make([]InteractionIdentifier, 0),
		}
	}

	sesh.State.GuildStates[interObj.Guild_id].Interactions[interObj.User.Id].AddInteraction(interObj)
}




// //-------------------------------------------------------
// //   Sets the presence status for a user
// //-------------------------------------------------------
// func (userState *UserState) SetPresence(PresenceObj events.Presence) {
// 	userState.Presence = PresenceObj.Status
// }


// func (interState *InteractionState) AddInteraction(CreateObject events.InteractionCreate) {

// 	if interState.Interactions == nil {
// 		interState.Interactions = make([]events.InteractionCreate, 0)
// 	}

// 	interState.Interactions = append(interState.Interactions, CreateObject)
// }