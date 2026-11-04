package events

// Opcode constants for Discord Gateway Send Events
// Heartbeat                 -> 1   - Sent periodically by the client to keep the connection alive
// Identify                  -> 2   - Sent by the client to identify itself to the server
// Presence Update           -> 3   - Sent by the client to update its presence
// Voice State Update        -> 4   - Sent by the client to update its voice state
// Resume                    -> 6   - Sent by the client to resume a previous session
// Request Guild Members     -> 8   - Sent by the client to request guild members
// Request Soundboard Sounds -> 31   - Sent by the client to request soundboard sounds for specific guilds
// Request Channel Info      -> 43   - Sent by the client to request information about a specific channel

type SendIdentify struct {
	Token           *string             `json:"token,omitempty"`
	Properties      *IdentifyConnection `json:"properties,omitempty"`
	Comparess       *bool               `json:"compress,omitempty"`
	Large_threshold *int                `json:"large_threshold,omitempty"`
	Shard           *[]int              `json:"shard,omitempty"`
	Presence        *SendUpdatePresence `json:"presence,omitempty"`
	Intents         *int                `json:"intents,omitempty"`
	Capabilities    *int                `json:"capabilities,omitempty"`
}

type SendResume struct {
	Token      *string `json:"token,omitempty"`
	Session_id *string `json:"session_id,omitempty"`
	Seq        *int    `json:"seq,omitempty"`
}

type SendRequestGuildMembers struct {
	Guild_id  *string   `json:"guild_id,omitempty"`
	Query     *string   `json:"query,omitempty"`
	Limit     *int      `json:"limit,omitempty"`
	Presences *bool     `json:"presences,omitempty"`
	User_ids  *[]string `json:"user_ids,omitempty"`
	Nonce     *string   `json:"nonce,omitempty"`
}

type SendRequestSoundboardSounds struct {
	Guild_ids *[]string `json:"guild_ids,omitempty"`
}

type SendRequestChannelInfo struct {
	Guild_id *string   `json:"guild_id,omitempty"`
	Fields   *[]string `json:"fields,omitempty"`
}

type SendUpdateVoicState struct {
	Guild_id   *string `json:"guild_id,omitempty"`
	Channel_id *string `json:"channel_id,omitempty"`
	Self_mute  *bool   `json:"self_mute,omitempty"`
	Self_deaf  *bool   `json:"self_deaf,omitempty"`
}

type SendUpdatePresence struct {
	Since      *int        `json:"since,omitempty"`
	Activities *[]Activity `json:"activities,omitempty"`
	Status     *string     `json:"status,omitempty"`
	Afk        *bool       `json:"afk,omitempty"`
}

type IdentifyConnection struct {
	Os      string `json:"os"`
	Browser string `json:"browser"`
	Device  string `json:"device"`
}

type GatewayPresenceUpdate struct {
	Since      *int        `json:"since,omitempty"`
	Activities *[]Activity `json:"activities,omitempty"`
}
