package events 

const (
	OP_CODES := map[int]map[string]string{
		0: {
			"name": "Dispatch",
			"action": "Receive"
		},
		1: {
			"name": "Heartbeat",
			"action": "Send/Receive"
		},
		2: {
			"name": "Identify",
			"action": "Send"
		},
		3: {
			"name": "PresenceUpdate",
			"action": "Send"
		},
		4: {
			"name": "VoiceStateUpdate",
			"action": "Send"
		},
		6:{
			"name": "Resume",
			"action": "Send"
		},
		7: {
			"name": "Reconnect",
			"action": "Receive"
		},
		8: {
			"name": "RequestGuildMembers",
			"action": "Send"
		},
		9: {
			"name": "InvalidSession",
			"action": "Receive"
		},
		10: {
			"name": "Hello",
			"action": "Receive"
		},
		11: {
			"name": "HeartbeatACK",
			"action": "Receive"
		},
		12: {
			"name": "GuildSync",
			"action": "Receive"
		},
		31: {
			"name": "RequestSoundboardSounds",
			"action": "Receive"
		}
	}
)

