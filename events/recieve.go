package events

import (
	"github.com/Novaic-Solutions/golang_discord_module/data"
)


type GatewayEvent interface {
	EventType() string
}

// Opcode constants for Discord Gateway Recieve Events

// Dispatch        -> 0   - Dispatched when an event occurs, used for most events
// Heartbeat       -> 1   - Sent periodically by the client to keep the connection alive
// Reconnect       -> 7   - Sent by the server to request the client to reconnect
// Invalid Session -> 9   - Sent by the server when the session is invalid and the client should reconnect and identify again
// Hello           -> 10   - Sent by the server to the client to initiate the connection and provide the heartbeat interval
// Heartbeat ACK   -> 11   - Sent by the server to acknowledge a received heartbeat



type HelloEvent struct {
	Heartbeat_interval int `json:"heartbeat_interval"`
}

func (e *HelloEvent) EventType() string {
	return "HELLO"
}

type ReadyEvent struct {
	V                  *int                    `json:"v,omitempty"`
	User               *data.User              `json:"user,omitempty"`
	Guilds             []data.UnavailableGuild `json:"guilds,omitempty"`
	Session_id         *string                 `json:"session_id,omitempty"`
	Resume_gateway_url *string                 `json:"resume_gateway_url,omitempty"`
	Shard              *[]int                  `json:"shard,omitempty"`
	Application        *data.Application       `json:"application,omitempty"`
}

func (e *ReadyEvent) EventType() string {
	return "READY"
}

type ResumedEvent struct {
	Shard *[]int `json:"shard,omitempty"`
}

func (e *ResumedEvent) EventType() string {
	return "RESUMED"
}

//----------------------------------------------------
// Auto Moderation
// inner payload (d) is an AutoModerationRule
//----------------------------------------------------
type AutoModerationRuleCreate struct {
	*data.AutoModerationRule
}

func (e *AutoModerationRuleCreate) EventType() string {
	return "AUTO_MODERATION_RULE_CREATE"
}

type AutoModerationRuleUpdate struct {
	*data.AutoModerationRule
}

func (e *AutoModerationRuleUpdate) EventType() string {
	return "AUTO_MODERATION_RULE_UPDATE"
}

type AutoModerationRuleDelete struct {
	*data.AutoModerationRule
}

func (e *AutoModerationRuleDelete) EventType() string {
	return "AUTO_MODERATION_RULE_DELETE"
}

type AutoModerationActionExecution struct {
	Guild_id                *string                    `json:"guild_id,omitempty"`
	Action                  *data.AutoModerationAction `json:"action,omitempty"`
	Rule_id                 *data.AutoModerationRule   `json:"rule_id,omitempty"`
	Rule_trigger_type       *int                       `json:"rule_trigger_type,omitempty"`
	User_id                 *string                    `json:"user_id,omitempty"`
	Channel_id              *string                    `json:"channel_id,omitempty"`
	Message_id              *string                    `json:"message_id,omitempty"`
	Alert_system_message_id *string                    `json:"alert_system_message_id,omitempty"`
	Content                 *string                    `json:"content,omitempty"`
	Matched_keyword         *string                    `json:"matched_keyword,omitempty"`
	Matched_content         *string                    `json:"matched_content,omitempty"`
}

func (e *AutoModerationActionExecution) EventType() string {
	return "AUTO_MODERATION_ACTION_EXECUTION"
}


//----------------------------------------------------
// CHANNEL
// inner payload (d) is a Channel object
//----------------------------------------------------
type ChannelCreate struct {
	*data.Channel
}

func (e *ChannelCreate) EventType() string {
	return "CHANNEL_CREATE"
}

type ChannelUpdate struct {
	*data.Channel
}

func (e *ChannelUpdate) EventType() string {
	return "CHANNEL_UPDATE"
}

type ChannelDelete struct {
	*data.Channel
}

func (e *ChannelDelete) EventType() string {
	return "CHANNEL_DELETE"
}

type ChannelInfo struct {
	Guild_id *string               `json:"guild_id,omitempty"`
	Channels *[]ChannelInfoChannel `json:"channels,omitempty"`
}

func (e *ChannelInfo) EventType() string {
	return "CHANNEL_INFO"
}

type ChannelInfoChannel struct {
	Id               *string `json:"id,omitempty"`
	Status           *string `json:"status,omitempty"`
	Voice_start_time *int    `json:"voice_start_time,omitempty"` // unix timestamp
}

func (e *ChannelInfoChannel) EventType() string {
	return "CHANNEL_INFO_CHANNEL"
}

//------------------------------------------------------
// VOICE CHANNEL
//------------------------------------------------------
type VoiceChannelStatusUpdate struct {
	Id       *string `json:"id,omitempty"`
	Guild_id *string `json:"guild_id,omitempty"`
	Status   *string `json:"status,omitempty"` // unix timestamp
}

func (e *VoiceChannelStatusUpdate) EventType() string {
	return "VOICE_CHANNEL_STATUS_UPDATE"
}

type VoiceChannelStartTimeUpdate struct {
	Id               *string `json:"id,omitempty"`
	Guild_id         *string `json:"guild_id,omitempty"`
	Voice_start_time *int    `json:"voice_start_time,omitempty"` // unix timestamp
}

func (e *VoiceChannelStartTimeUpdate) EventType() string {
	return "VOICE_CHANNEL_START_TIME_UPDATE"
}

//----------------------------------------------------
// Thread  Events
//----------------------------------------------------
// ThreadCreate  - inner payload (d) is a Thread object
type ThreadCreate struct {
	*data.Channel
}

func (e *ThreadCreate) EventType() string {
	return "THREAD_CREATE"
}

// ThreadUpdate  - inner payload (d) is a Thread object
type ThreadUpdate struct {
	*data.Channel
}

func (e *ThreadUpdate) EventType() string {
	return "THREAD_UPDATE"
}

// ThreadDelete  - inner payload (d) is a Thread object
type ThreadDelete struct {
	*data.Channel
}

func (e *ThreadDelete) EventType() string {
	return "THREAD_DELETE"
}

// ThreadListSync  - inner payload (d) is a Thread List Sync object
type ThreadListSync struct {
	Guild_id    *string              `json:"guild_id,omitempty"`
	Channel_ids *[]string            `json:"channel_ids,omitempty"`
	Threads     *[]data.Channel      `json:"threads,omitempty"`
	Members     *[]data.ThreadMember `json:"members,omitempty"`
}

func (e *ThreadListSync) EventType() string {
	return "THREAD_LIST_SYNC"
}

// ThreadMemberUpdate  - inner payload (d) is a Thread Member object
//
//	Member object has added field, guild_id
type ThreadMemberUpdate struct {
	Guild_id *string            `json:"guild_id,omitempty"`
	Member   *data.ThreadMember `json:"member,omitempty"`
}

func (e *ThreadMemberUpdate) EventType() string {
	return "THREAD_MEMBER_UPDATE"
}

type ThreadMemberUpdateEvent struct {
	Id                  *string              `json:"id,omitempty"`
	Guild_id            *string              `json:"guild_id,omitempty"`
	Member_count        *int                 `json:"member_count,omitempty"`
	Added_members       *[]data.ThreadMember `json:"added_members,omitempty"`
	Removed_members_ids *[]string            `json:"removed_members_ids,omitempty"`
}

func (e *ThreadMemberUpdateEvent) EventType() string {
	return "THREAD_MEMBER_UPDATE"
}

type ChannelPinsUpdate struct {
	Guild_id           *string `json:"guild_id,omitempty"`
	Channel_id         *string `json:"channel_id,omitempty"`
	Last_pin_timestamp *string `json:"last_pin_timestamp,omitempty"` // unix timestamp
}
func (e *ChannelPinsUpdate) EventType() string {
	return "CHANNEL_PINS_UPDATE"
}

//----------------------------------------------------
// Entitlements
//----------------------------------------------------
// EntitlementCreate  - inner payload (d) is an Entitlement object
type EntitlementCreate struct {
	*data.Entitlement
}

func (e *EntitlementCreate) EventType() string {
	return "ENTITLEMENT_CREATE"
}

// EntitlementUpdate  - inner payload (d) is an Entitlement object
type EntitlementUpdate struct {
	*data.Entitlement
}

func (e *EntitlementUpdate) EventType() string {
	return "ENTITLEMENT_UPDATE"
}

// EntitlementDelete  - inner payload (d) is an Entitlement object
type EntitlementDelete struct {
	*data.Entitlement
}

func (e *EntitlementDelete) EventType() string {
	return "ENTITLEMENT_DELETE"
}

//--------------------------------------------------------
// Guild Events
//--------------------------------------------------------

type GuildCreate struct {
	*data.Guild
	Joined_at              string                      `json:"joined_at"` // unix timestamp
	Large                  bool                        `json:"large"`
	Unavailable            bool                        `json:"unavailable"`
	Member_count           int                         `json:"member_count"`
	Voice_states           []data.VoiceState           `json:"voice_states"`
	Members                []data.GuildMember          `json:"members"`
	Channels               []data.Channel              `json:"channels"`
	Threads                []data.Channel              `json:"threads"`
	Presences              []Presence                  `json:"presences"`
	Stage_instances        []data.StageInstance        `json:"stage_instances"`
	Guild_scheduled_events []data.GuildScheduledEvent  `json:"guild_scheduled_events"`
	Soundboard_sounds      []data.Soundboard           `json:"soundboard_sounds"`
}

func (e *GuildCreate) EventType() string {
	return "GUILD_CREATE"
}

// GuildUpdate  - inner payload (d) is a Guild object

type GuildUpdate struct {
	*data.Guild
}

func (e *GuildUpdate) EventType() string {
	return "GUILD_UPDATE"
}

type GuildDelete struct {
	*data.Guild
}

func (e *GuildDelete) EventType() string {
	return "GUILD_DELETE"
}
// GuildDelete  - Sent when a guild becomes or was already unavailable, or when
//                a user leaves or is removed.
//                Inner payload (d) is an Unavailable Guild object

type GuildAuditLogEntryCreate struct {
	Guild_id *string `json:"guild_id,omitempty"`
}

func (e *GuildAuditLogEntryCreate) EventType() string {
	return "GUILD_AUDIT_LOG_ENTRY_CREATE"
}

// GuildBanAdd
type GuildBanAdd struct {
	Guild_id *string    `json:"guild_id,omitempty"`
	User     *data.User `json:"user,omitempty"`
}

func (e *GuildBanAdd) EventType() string {
	return "GUILD_BAN_ADD"
}

type GuildBanRemove struct {
	Guild_id *string    `json:"guild_id,omitempty"`
	User     *data.User `json:"user,omitempty"`
}

func (e *GuildBanRemove) EventType() string {
	return "GUILD_BAN_REMOVE"
}

type GuildEmojisUpdate struct {
	Guild_id *string       `json:"guild_id,omitempty"`
	Emojis   *[]data.Emoji `json:"emojis,omitempty"`
}

func (e *GuildEmojisUpdate) EventType() string {
	return "GUILD_EMOJIS_UPDATE"
}

type GuildStickersUpdate struct {
	Guild_id *string         `json:"guild_id,omitempty"`
	Stickers *[]data.Sticker `json:"stickers,omitempty"`
}

func (e *GuildStickersUpdate) EventType() string {
	return "GUILD_STICKERS_UPDATE"
}

type GuildIntegrationsUpdate struct {
	Guild_id *string `json:"guild_id,omitempty"`
}

func (e *GuildIntegrationsUpdate) EventType() string {
	return "GUILD_INTEGRATIONS_UPDATE"
}

// GuildMemberAdd  - inner payload (d) is a GuildMember object plus the guild_id
type GuildMemberAdd struct {
	Guild_id *string `json:"guild_id,omitempty"`
}

func (e *GuildMemberAdd) EventType() string {
	return "GUILD_MEMBER_ADD"
}

// GuildMemberRemove - inner payload (d) is a User object plus the guild_id
//
//	Sent when the user is removed from a guild
type GuildMemberRemove struct {
	Guild_id *string    `json:"guild_id,omitempty"`
	User     *data.User `json:"user,omitempty"`
}

func (e *GuildMemberRemove) EventType() string {
	return "GUILD_MEMBER_REMOVE"
}

// GuildMemberUpdate - inner payload (d) is a GuildMember object plus the guild_id
//
//	Sent when a guild member is updated. or the user object of
//	a guild member changes.
type GuildMemberUpdate struct {
	Guild_id                     *string                `json:"guild_id,omitempty"`
	Roles                        *[]string              `json:"roles,omitempty"`
	User                         *data.User             `json:"user,omitempty"`
	Nick                         *string                `json:"nick,omitempty"`
	Avatar                       *string                `json:"avatar,omitempty"`
	Banner                       *string                `json:"banner,omitempty"`
	Joined_at                    *string                `json:"joined_at,omitempty"`     // unix timestamp
	Premium_since                *string                `json:"premium_since,omitempty"` // unix timestamp
	Deaf                         *bool                  `json:"deaf,omitempty"`
	Mute                         *bool                  `json:"mute,omitempty"`
	Pending                      *bool                  `json:"pending,omitempty"`
	Communication_disabled_until *string                `json:"communication_disabled_until,omitempty"` // unix timestamp
	Avatar_decoration            *data.AvatarDecoration `json:"avatar_decoration,omitempty"`
	Collectibles                 *[]data.Collectible    `json:"collectibles,omitempty"`
}

func (e *GuildMemberUpdate) EventType() string {
	return "GUILD_MEMBER_UPDATE"
}

type GuildMemberChunk struct {
	Guild_id    *string             `json:"guild_id,omitempty"`
	Members     *[]data.GuildMember `json:"members,omitempty"`
	Chunk_index *int                `json:"chunk_index,omitempty"`
	Chunk_count *int                `json:"chunk_count,omitempty"`
	Not_found   *[]string           `json:"not_found,omitempty"`
	Presences   *[]Presence         `json:"presences,omitempty"`
	Nonce       *string             `json:"nonce,omitempty"`
}

func (e *GuildMemberChunk) EventType() string {
	return "GUILD_MEMBER_CHUNK"
}	

type GuildRoleCreate struct {
	Guild_id *string    `json:"guild_id,omitempty"`
	Role     *data.Role `json:"role,omitempty"`
}
func (e *GuildRoleCreate) EventType() string {
	return "GUILD_ROLE_CREATE"
}
type GuildRoleUpdate struct {
	Guild_id *string    `json:"guild_id,omitempty"`
	Role     *data.Role `json:"role,omitempty"`
}
func (e *GuildRoleUpdate) EventType() string {
	return "GUILD_ROLE_UPDATE"
}

type GuildRoleDelete struct {
	Guild_id *string `json:"guild_id,omitempty"`
	Role_id  *string `json:"role_id,omitempty"`
}
func (e *GuildRoleDelete) EventType() string {
	return "GUILD_ROLE_DELETE"
}

// GuildScheduledEventCreate - inner payload (d) is a GuildScheduledEvent object
type GuildScheduledEventCreate struct {
	*data.GuildScheduledEvent
}
func (e *GuildScheduledEventCreate) EventType() string {
	return "GUILD_SCHEDULED_EVENT_CREATE"
}
// GuildScheduledEventUpdate - inner payload (d) is a GuildScheduledEvent object
type GuildScheduledEventUpdate struct {
	*data.GuildScheduledEvent
}
func (e *GuildScheduledEventUpdate) EventType() string {
	return "GUILD_SCHEDULED_EVENT_UPDATE"
}

// GuildScheduledEventDelete - inner payload (d) is a GuildScheduledEvent object
type GuildScheduledEventDelete struct {
	*data.GuildScheduledEvent
}
func (e *GuildScheduledEventDelete) EventType() string {
	return "GUILD_SCHEDULED_EVENT_DELETE"
}

type GuildScheduledEventUserAdd struct {
	Guild_scheduled_event_id *string `json:"guild_scheduled_event_id,omitempty"`
	User_id                  *string `json:"user_id,omitempty"`
	Guild_id                 *string `json:"guild_id,omitempty"`
}
func (e *GuildScheduledEventUserAdd) EventType() string {
	return "GUILD_SCHEDULED_EVENT_USER_ADD"
}

type GuildScheduledEventUserRemove struct {
	Guild_scheduled_event_id *string `json:"guild_scheduled_event_id,omitempty"`
	User_id                  *string `json:"user_id,omitempty"`
	Guild_id                 *string `json:"guild_id,omitempty"`
}
func (e *GuildScheduledEventUserRemove) EventType() string {
	return "GUILD_SCHEDULED_EVENT_USER_REMOVE"
}

// GuildSoundboardSoundCreate - inner payload (d) is a SoundboardSound object
type GuildSoundboardSoundCreate struct {
	*data.Soundboard
}
func (e *GuildSoundboardSoundCreate) EventType() string {
	return "GUILD_SOUNDBOARD_SOUND_CREATE"
}
// GuildSoundboardSoundUpdate - inner payload (d) is a SoundboardSound object
type GuildSoundboardSoundUpdate struct {
	*data.Soundboard
}
func (e *GuildSoundboardSoundUpdate) EventType() string {
	return "GUILD_SOUNDBOARD_SOUND_UPDATE"
}

type GuildSoundboardSoundDelete struct {
	Sound_id *string `json:"sound_id,omitempty"`
	Guild_id *string `json:"guild_id,omitempty"`
}
func (e *GuildSoundboardSoundDelete) EventType() string {
	return "GUILD_SOUNDBOARD_SOUND_DELETE"
}

// SoundboardSounds - Sent in response to a request for the list of soundboard sounds in a guild
type SoundboardSounds struct {
	Guild_id          *string            `json:"guild_id,omitempty"`
	Soundboard_sounds *[]data.Soundboard `json:"soundboard_sounds,omitempty"`
}
func (e *SoundboardSounds) EventType() string {
	return "SOUNDBOARD_SOUNDS"
}

// IntegrationCreate - inner payload (d) is an Integration object with user omitted
//
//	and guild_id added
//
// IntegrationUpdate - inner payload (d) is an Integration object with user omitted
//
//	and guild_id added
type IntegrationCreate struct {
	*data.Integration
	Guild_id *string `json:"guild_id,omitempty"`
}
func (e *IntegrationCreate) EventType() string {
	return "INTEGRATION_CREATE"
}

type IntegrationUpdate struct {
	*data.Integration
	Guild_id *string `json:"guild_id,omitempty"`
}
func (e *IntegrationUpdate) EventType() string {
	return "INTEGRATION_UPDATE"
}

type IntegrationDelete struct {
	Id             *string `json:"id,omitempty"`
	Guild_id       *string `json:"guild_id,omitempty"`
	Application_id *string `json:"application_id,omitempty"`
}
func (e *IntegrationDelete) EventType() string {
	return "INTEGRATION_DELETE"
}

//-------------------------------------------------------
//                     Invites
// Only sent to bot users with the MANAGE_CHANNELS perm
//-------------------------------------------------------

type InviteCreate struct {
	Channel_id         *string           `json:"channel_id,omitempty"`
	Code               *string           `json:"code,omitempty"`
	Create_at          *string           `json:"create_at,omitempty"`
	Guild_id           *string           `json:"guild_id,omitempty"`
	Inviter            *data.User        `json:"inviter,omitempty"`
	Max_age            *int              `json:"max_age,omitempty"`
	Max_uses           *int              `json:"max_uses,omitempty"`
	Target_type        *int              `json:"target_type,omitempty"`
	Target_user        *data.User        `json:"target_user,omitempty"`
	Target_application *data.Application `json:"target_application,omitempty"`
	Temporary          *bool             `json:"temporary,omitempty"`
	Uses               *int              `json:"uses,omitempty"`
	Expires_at         *string           `json:"expires_at,omitempty"`
	Role_ids           *[]string         `json:"role_ids,omitempty"`
}
func (e *InviteCreate) EventType() string {
	return "INVITE_CREATE"
}

type InviteDelete struct {
	Channel_id *string `json:"channel_id,omitempty"`
	Code       *string `json:"code,omitempty"`
	Guild_id   *string `json:"guild_id,omitempty"`
}
func (e *InviteDelete) EventType() string {
	return "INVITE_DELETE"
}

//-------------------------------------------------------
//                     Messages
//-------------------------------------------------------

// MessageCreate - inner payload (d) is a Message object with these added fields
type MessageCreate struct {
	Guild_id     *string           `json:"guild_id,omitempty"`
	Member       *data.GuildMember `json:"member,omitempty"`
	Mentions     *[]data.User      `json:"mentions,omitempty"`
	Channel_type *int              `json:"channel_type,omitempty"`
}

func (e *MessageCreate) EventType() string {
	return "MESSAGE_CREATE"
}

// MessageUpdate - Inner payload is the same as MessageCreate
type MessageUpdate struct {
	Guild_id     *string           `json:"guild_id,omitempty"`
	Member       *data.GuildMember `json:"member,omitempty"`
	Mentions     *[]data.User      `json:"mentions,omitempty"`
	Channel_type *int              `json:"channel_type,omitempty"`
}

func (e *MessageUpdate) EventType() string {
	return "MESSAGE_UPDATE"
}

// MessageDelete - Sent when a message is deleted
type MessageDelete struct {
	Id         *string `json:"id,omitempty"`
	Channel_id *string `json:"channel_id,omitempty"`
	Guild_id   *string `json:"guild_id,omitempty"`
}
func (e *MessageDelete) EventType() string {
	return "MESSAGE_DELETE"
}

type MessageDeleteBulk struct {
	Ids        *[]string `json:"ids,omitempty"`
	Channel_id *string   `json:"channel_id,omitempty"`
	Guild_id   *string   `json:"guild_id,omitempty"`
}
func (e *MessageDeleteBulk) EventType() string {
	return "MESSAGE_DELETE_BULK"
}

// MessageReactionAdd - Sent when a reaction is added to a message
type MessageReactionAdd struct {
	User_id           *string           `json:"user_id,omitempty"`
	Channel_id        *string           `json:"channel_id,omitempty"`
	Message_id        *string           `json:"message_id,omitempty"`
	Guild_id          *string           `json:"guild_id,omitempty"`
	Member            *data.GuildMember `json:"member,omitempty"`
	Emoji             *data.Emoji       `json:"emoji,omitempty"`
	Message_author_id *string           `json:"message_author_id,omitempty"`
	Burst             *bool             `json:"burst,omitempty"`
	Burst_colors      *[]string         `json:"burst_colors,omitempty"`
	Type              *int              `json:"type,omitempty"`
}
func (e *MessageReactionAdd) EventType() string {
	return "MESSAGE_REACTION_ADD"
}

type MessageReactionRemove struct {
	User_id    *string     `json:"user_id,omitempty"`
	Channel_id *string     `json:"channel_id,omitempty"`
	Message_id *string     `json:"message_id,omitempty"`
	Guild_id   *string     `json:"guild_id,omitempty"`
	Emoji      *data.Emoji `json:"emoji,omitempty"`
	Burst      *bool       `json:"burst,omitempty"`
	Type       *int        `json:"type,omitempty"`
}
func (e *MessageReactionRemove) EventType() string {
	return "MESSAGE_REACTION_REMOVE"
}

type MessageReactionRemoveAll struct {
	Channel_id *string `json:"channel_id,omitempty"`
	Message_id *string `json:"message_id,omitempty"`
	Guild_id   *string `json:"guild_id,omitempty"`
}
func (e *MessageReactionRemoveAll) EventType() string {
	return "MESSAGE_REACTION_REMOVE_ALL"
}

type MessageReactionRemoveEmoji struct {
	Channel_id *string     `json:"channel_id,omitempty"`
	Message_id *string     `json:"message_id,omitempty"`
	Guild_id   *string     `json:"guild_id,omitempty"`
	Emoji      *data.Emoji `json:"emoji,omitempty"`
}
func (e *MessageReactionRemoveEmoji) EventType() string {
	return "MESSAGE_REACTION_REMOVE_EMOJI"
}

//------------------------------------------------------------
//                          Presence
// Users presence is their current state on a guild.
//------------------------------------------------------------

type Presence struct {
	User          *data.User    `json:"user,omitempty"`
	Guild_id      *string       `json:"guild_id,omitempty"`
	Status        *string       `json:"status,omitempty"`
	Activities    *[]Activity   `json:"activities,omitempty"`
	Client_status *ClientStatus `json:"client_status,omitempty"`
}

func (e *Presence) EventType() string {
	return "PRESENCE"
}

type PresenceUpdate struct {
	User          *data.User    `json:"user,omitempty"`
	Guild_id      *string       `json:"guild_id,omitempty"`
	Status        *string       `json:"status,omitempty"`
	Activities    *[]Activity   `json:"activities,omitempty"`
	Client_status *ClientStatus `json:"client_status,omitempty"`
}

func (e *PresenceUpdate) EventType() string {
	return "PRESENCE_UPDATE"
}

type ClientStatus struct {
	Desktop *string `json:"desktop,omitempty"`
	Mobile  *string `json:"mobile,omitempty"`
	Web     *string `json:"web,omitempty"`
	Vr      *string `json:"vr,omitempty"`
}

func (e *ClientStatus) EventType() string {
	return "CLIENT_STATUS"
}

type ActivityTimestamp struct {
	Start *string `json:"start,omitempty"` // unix timestamp
	End   *string `json:"end,omitempty"`   // unix timestamp
}

type Activity struct {
	Name                *string            `json:"name,omitempty"`
	Type                *int               `json:"type,omitempty"`
	Url                 *string            `json:"url,omitempty"`
	Created_at          *string            `json:"created_at,omitempty"` // unix timestamp
	Timestamps          *ActivityTimestamp `json:"timestamps,omitempty"`
	Application_id      *string            `json:"application_id,omitempty"`
	Status_display_type *int               `json:"status_display_type,omitempty"`
	Details             *string            `json:"details,omitempty"`
	Details_url         *string            `json:"details_url,omitempty"`
	State               *string            `json:"state,omitempty"`
	Emoji               *data.Emoji        `json:"emoji,omitempty"`
	Party               *ActivityParty     `json:"party,omitempty"`
	Assets              *ActivityAsset     `json:"assets,omitempty"`
	Secrets             *ActivitySecrets   `json:"secrets,omitempty"`
	Instance            *bool              `json:"instance,omitempty"`
	Flags               *int               `json:"flags,omitempty"`
	Buttons             *[]ActivityButton  `json:"buttons,omitempty"`
}

type ActivityButton struct {
	Label *string `json:"label,omitempty"`
	Url   *string `json:"url,omitempty"`
}

type ActivityParty struct {
	Id   *string `json:"id,omitempty"`
	Size *[]int  `json:"size,omitempty"`
}

type ActivitySecrets struct {
	Join     *string `json:"join,omitempty"`
	Spectate *string `json:"spectate,omitempty"`
	Match    *string `json:"match,omitempty"`
}

type ActivityAsset struct {
	Large_image        *string `json:"large_image,omitempty"`
	Large_text         *string `json:"large_text,omitempty"`
	Large_url          *string `json:"large_url,omitempty"`
	Small_image        *string `json:"small_image,omitempty"`
	Small_text         *string `json:"small_text,omitempty"`
	Small_url          *string `json:"small_url,omitempty"`
	Invite_cover_image *string `json:"invite_cover_image,omitempty"`
}

//------------------------------------------------------------
//                      Typing Start
//------------------------------------------------------------
type TypingStart struct {
	Channel_id string            `json:"channel_id"`
	Guild_id   *string           `json:"guild_id,omitempty"`
	User_id    string            `json:"user_id"`
	Timestamp  int               `json:"timestamp"`
	Member     *data.GuildMember `json:"member,omitempty"`
}

func (e *TypingStart) EventType() string {
	return "TYPING_START"
}

//------------------------------------------------------------
//                      Voice
//------------------------------------------------------------

type VoiceChannelEffectSend struct {
	Channel_id     *string     `json:"channel_id,omitempty"`
	Guild_id       *string     `json:"guild_id,omitempty"`
	User_id        *string     `json:"user_id,omitempty"`
	Emoji          *data.Emoji `json:"emoji,omitempty"`
	Animation_type *int        `json:"animation_type,omitempty"`
	Animation_id   *int        `json:"animation_id,omitempty"`
	Sound_id       *string     `json:"sound_id,omitempty"`
	Sounds_volume  *float64    `json:"sounds_volume,omitempty"`
}

// VoiceStateUpdate - Inner payload is a voice state object

type VoiceServerUpdate struct {
	Token    *string `json:"token,omitempty"`
	Guild_id *string `json:"guild_id,omitempty"`
	Endpoint *string `json:"endpoint,omitempty"`
}

// ------------------------------------------------------------
//
//	Webhooks
//
// ------------------------------------------------------------
type WebhookUpdate struct {
	Guild_id   *string `json:"guild_id,omitempty"`
	Channel_id *string `json:"channel_id,omitempty"`
}

func (e *WebhookUpdate) EventType() string {
	return "WEBHOOK_UPDATE"
}

//------------------------------------------------------------
//                      Interactions
//------------------------------------------------------------
// InteractionCreate - Inner payload is an interaction object
//                     Sent when a user uses an application command
//                     or interacts with a message component.

type InteractionCreate struct {
	*data.Interaction
}
func (e *InteractionCreate) EventType() string {
	return "INTERACTION_CREATE"
}

//------------------------------------------------------------
//                      StageInstances
//------------------------------------------------------------
// StageInstanceCreate - Inner payload is a stage instance object
//                     Sent when a stage instance is created.
type StageInstanceCreate struct {
	*data.StageInstance
}
func (e *StageInstanceCreate) EventType() string {
	return "STAGE_INSTANCE_CREATE"
}


// StageInstanceUpdate - Inner payload is a stage instance object
//                     Sent when a stage instance is updated.
type StageInstanceUpdate struct {
	*data.StageInstance
}
func (e *StageInstanceUpdate) EventType() string {
	return "STAGE_INSTANCE_UPDATE"
}

// StageInstanceDelete - Inner payload is a stage instance object
//                     Sent when a stage instance is deleted.
type StageInstanceDelete struct {
	*data.StageInstance
}
func (e *StageInstanceDelete) EventType() string {
	return "STAGE_INSTANCE_DELETE"
}

//------------------------------------------------------------
//                      Subscriptions
//------------------------------------------------------------

// SubscriptionCreate - Inner payload is a subscription object
//                     Sent when a subscription is created for a premium app
//                     Best practice is to not grant perks until entitlements are created

// SubscriptionUpdate - Inner payload is a subscription object
//                     Sent when a subscription is updated.

// SubscriptionDelete - Inner payload is a subscription object
//                     Sent when a subscription is deleted.

//------------------------------------------------------------
//                     Polls
//------------------------------------------------------------

type MessagePollVoteAdd struct {
	User_id    *string `json:"user_id,omitempty"`
	Channel_id *string `json:"channel_id,omitempty"`
	Message_id *string `json:"message_id,omitempty"`
	Guild_id   *string `json:"guild_id,omitempty"`
	Answer_id  *string `json:"answer_id,omitempty"`
}

func (e *MessagePollVoteAdd) EventType() string {
	return "MESSAGE_POLL_VOTE_ADD"
}

type MessagePollVoteRemove struct {
	User_id    *string `json:"user_id,omitempty"`
	Channel_id *string `json:"channel_id,omitempty"`
	Message_id *string `json:"message_id,omitempty"`
	Guild_id   *string `json:"guild_id,omitempty"`
	Answer_id  *string `json:"answer_id,omitempty"`
}

func (e *MessagePollVoteRemove) EventType() string {
	return "MESSAGE_POLL_VOTE_REMOVE"
}

//------------------------------------------------------------
//                      Rate Limits
//------------------------------------------------------------

type RateLimited struct {
	Opcode      int               `json:"opcode,omitempty"`
	Retry_after float64           `json:"retry_after,omitempty"`
	Meta        RateLimitMetadata `json:"meta,omitempty"`
}
func (e *RateLimited) EventType() string {
	return "RATE_LIMITED"
}

type RateLimitMetadata struct {
	Guild_id *string `json:"guild_id,omitempty"`
	Nonce    *string `json:"nonce,omitempty"`
}
