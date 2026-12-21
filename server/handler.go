package server

import (
	"fmt"
	//"time"
	"encoding/json"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)

//------------------------------------------------------------------------------------
//     Event handler loop
//     Processes Dispatch (opcode 0) events received from the event listener.
//
//	   Data will be placed on the channel from the Listener.OnEvent method 
//		
//     Each object on the channel is a GatewayEvent created by events.GenerateReceivedEvent
//------------------------------------------------------------------------------------
func(sesh *Session) eventHandler(listening <-chan interface{}, handlerChan <-chan events.GatewayEvent) { //, sendChan <-chan SendEvent) {
	if listening == nil {
		return
	}

	for {
		
		select {
		
		case <-sesh.SeshContext.Done():
			return

		case <-listening:
			sesh.SendLogEvent("info","Handler: Listening Channel Closed")
			return

		case event, ok := <-handlerChan:
			// Process incoming events here
			if !ok {
				sesh.SendLogEvent("info", "Handler: Handler Channel Closed")
				return
			}
			// Convert map to indented JSON bytes
			jsonBytes, _ := json.MarshalIndent( sesh.State, "", "  ")
			// Cast byte slice to string to print
			fmt.Printf("EventHandler: Current States: %+v\n", string(jsonBytes))
			sesh.SendLogEvent("info", fmt.Sprintf("EventHandler: Received event: %+v", event.EventType()))
			sesh.HandleEvent(event)
		// default:
		// 	time.Sleep(100 * time.Millisecond) // Prevent busy looping
		}
	}
}

func(sesh *Session) HandleEvent(event events.GatewayEvent) {
	switch event.EventType() {

	case "GUILD_CREATE":
		fmt.Printf("EventHandler: Received GUILD_CREATE event\n")
		test := event.(*events.GuildCreate)
		fmt.Printf("EventHandler: Test variable for GUILD_CREATE: %+v\n", test)
		if guildCreateObj, ok := event.(*events.GuildCreate); ok {
			fmt.Printf("EventHandler: Processing GUILD_CREATE for guild ID: %s\n", guildCreateObj.Id)
			sesh.State.GuildStates[guildCreateObj.Id] = NewGuildState(guildCreateObj)
			fmt.Printf("EventHandler: Updated State for guild ID: %s\n", guildCreateObj.Id)
		}

	case "PRESENCE_UPDATE":
		if presObj, ok := event.(events.Presence); ok {
			sesh.UpdateUserPresence(presObj)
		}

	case "INTERACTION_CREATE":
		if interObj, ok := event.(events.InteractionCreate); ok {
			sesh.TrackInteraction(interObj)
		}
	}
}