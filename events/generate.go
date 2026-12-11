package events 

import (
	"encoding/json"
	"fmt"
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


type EventFactory func(payload json.RawMessage) (any, error)

type RecieveEvent struct {
	Op int              `json:"op"`
	D  *json.RawMessage `json:"d,omitempty"`
	S  *int             `json:"s,omitempty"`
	T  string          	`json:"t,omitempty"`
}

type SendEvent struct {
	op int
	d any
}

func decodeTyped[T any](payload json.RawMessage) (any, error) {
	var target T
	if err := json.Unmarshal(payload, &target); err != nil {
		return nil, err
	}
	return &target, nil
}

var eventFactories = map[string]EventFactory{
	"HELLO": decodeTyped[HelloEvent],
	"READY": decodeTyped[ReadyEvent],
	"RESUMED": decodeTyped[ResumedEvent],
	"CHANNEL_CREATE": decodeTyped[ChannelCreate],
	"CHANNEL_UPDATE": decodeTyped[ChannelUpdate],
	"CHANNEL_DELETE": decodeTyped[ChannelDelete],
	"CHANNEL_INFO": decodeTyped[ChannelInfo],
	"CHANNEL_INFO_CHANNEL": decodeTyped[ChannelInfoChannel],
	"AUTO_MODERATION_RULE_CREATE": decodeTyped[AutoModerationRuleCreate],
	"AUTO_MODERATION_RULE_UPDATE": decodeTyped[AutoModerationRuleUpdate],
	"AUTO_MODERATION_RULE_DELETE": decodeTyped[AutoModerationRuleDelete],
	"AUTO_MODERATION_ACTION_EXECUTION": decodeTyped[AutoModerationActionExecution],
	"VOICE_CHANNEL_STATUS_UPDATE": decodeTyped[VoiceChannelStatusUpdate],
	"VOICE_CHANNEL_START_TIME_UPDATE": decodeTyped[VoiceChannelStartTimeUpdate],
	"THREAD_CREATE": decodeTyped[ThreadCreate],
	"THREAD_UPDATE": decodeTyped[ThreadUpdate],
	"THREAD_DELETE": decodeTyped[ThreadDelete],
	"THREAD_LIST_SYNC": decodeTyped[ThreadListSync],
	"THREAD_MEMBER_UPDATE": decodeTyped[ThreadMemberUpdate],
	"CHANNEL_PINS_UPDATE": decodeTyped[ChannelPinsUpdate],
	"ENTITLEMENT_CREATE": decodeTyped[EntitlementCreate],
	"ENTITLEMENT_UPDATE": decodeTyped[EntitlementUpdate],
	"ENTITLEMENT_DELETE": decodeTyped[EntitlementDelete],
	"GUILD_CREATE": decodeTyped[GuildCreate],
	"GUILD_UPDATE": decodeTyped[GuildUpdate],
	"GUILD_DELETE": decodeTyped[GuildDelete],
	"GUILD_AUDIT_LOG_ENTRY_CREATE": decodeTyped[GuildAuditLogEntryCreate],
	"GUILD_BAN_ADD": decodeTyped[GuildBanAdd],
	"GUILD_BAN_REMOVE": decodeTyped[GuildBanRemove],
	"GUILD_EMOJIS_UPDATE": decodeTyped[GuildEmojisUpdate],
	"GUILD_STICKERS_UPDATE": decodeTyped[GuildStickersUpdate],
	"GUILD_INTEGRATIONS_UPDATE": decodeTyped[GuildIntegrationsUpdate],
	"GUILD_MEMBER_ADD": decodeTyped[GuildMemberAdd],
	"GUILD_MEMBER_REMOVE": decodeTyped[GuildMemberRemove],
	"GUILD_MEMBER_UPDATE": decodeTyped[GuildMemberUpdate],
	"GUILD_MEMBER_CHUNK": decodeTyped[GuildMemberChunk],
	"GUILD_ROLE_CREATE": decodeTyped[GuildRoleCreate],
	"GUILD_ROLE_UPDATE": decodeTyped[GuildRoleUpdate],
	"GUILD_ROLE_DELETE": decodeTyped[GuildRoleDelete],
	"GUILD_SCHEDULED_EVENT_CREATE": decodeTyped[GuildScheduledEventCreate],
	"GUILD_SCHEDULED_EVENT_UPDATE": decodeTyped[GuildScheduledEventUpdate],
	"GUILD_SCHEDULED_EVENT_DELETE": decodeTyped[GuildScheduledEventDelete],
	"GUILD_SCHEDULED_EVENT_USER_ADD": decodeTyped[GuildScheduledEventUserAdd],
	"GUILD_SCHEDULED_EVENT_USER_REMOVE": decodeTyped[GuildScheduledEventUserRemove],
	"GUILD_SOUNDBOARD_SOUND_CREATE": decodeTyped[GuildSoundboardSoundCreate],
	"GUILD_SOUNDBOARD_SOUND_UPDATE": decodeTyped[GuildSoundboardSoundUpdate],
	"GUILD_SOUNDBOARD_SOUND_DELETE": decodeTyped[GuildSoundboardSoundDelete],
	"INTEGRATION_CREATE": decodeTyped[IntegrationCreate],
	"INTEGRATION_UPDATE": decodeTyped[IntegrationUpdate],
	"INTEGRATION_DELETE": decodeTyped[IntegrationDelete],
	"INVITE_CREATE": decodeTyped[InviteCreate],
	"INVITE_DELETE": decodeTyped[InviteDelete],
	"MESSAGE_CREATE": decodeTyped[MessageCreate],
	"MESSAGE_UPDATE": decodeTyped[MessageUpdate],
	"MESSAGE_DELETE": decodeTyped[MessageDelete],
	"MESSAGE_REACTION_ADD": decodeTyped[MessageReactionAdd],
	"MESSAGE_REACTION_REMOVE": decodeTyped[MessageReactionRemove],
	"MESSAGE_REACTION_REMOVE_ALL": decodeTyped[MessageReactionRemoveAll],
	"MESSAGE_REACTION_REMOVE_EMOJI": decodeTyped[MessageReactionRemoveEmoji],
	"PRESENCE": decodeTyped[Presence],
	"PRESENCE_UPDATE": decodeTyped[PresenceUpdate],
	"INTERACTION_CREATE": decodeTyped[InteractionCreate],
	"STAGE_INSTANCE_CREATE": decodeTyped[StageInstanceCreate],
	"STAGE_INSTANCE_UPDATE": decodeTyped[StageInstanceUpdate],
	"STAGE_INSTANCE_DELETE": decodeTyped[StageInstanceDelete],
	"RATE_LIMITED": decodeTyped[RateLimited],	
}

func generateReceivedEvent(rawJSON string) (any, error) {
	var env RecieveEvent
	if err := json.Unmarshal([]byte(rawJSON), &env); err != nil {
		return nil, fmt.Errorf("invalid envelope: %w", err)
	}

	if env.T == "" {
		return nil, fmt.Errorf("missing event type")
	}

	factory, ok := eventFactories[env.T]
	if !ok {
		return nil, fmt.Errorf("unknown event type: %q", env.T)
	}

	return factory(*env.D)
}

// func NewIncomingEvent(data []byte) (*RecieveEvent, error) {
// 	var event RecieveEvent
// 	err := json.Unmarshal(data, &event)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &event, nil
// }



// func NewOutgoingPayload(sendEvent *SendEvent) ([]byte, error) {
// 	return json.Marshal(sendEvent)
// }


