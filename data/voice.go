package data

type VoiceState struct {
	Guild_id                   *string      `json:"guild_id,omitempty"`
	Channel_id                 *string      `json:"channel_id,omitempty"`
	User_id                    *string      `json:"user_id,omitempty"`
	Member                     *GuildMember `json:"member,omitempty"`
	Session_id                 *string      `json:"session_id,omitempty"`
	Deaf                       *bool        `json:"deaf,omitempty"`
	Mute                       *bool        `json:"mute,omitempty"`
	Self_deaf                  *bool        `json:"self_deaf,omitempty"`
	Self_mute                  *bool        `json:"self_mute,omitempty"`
	Self_stream                *bool        `json:"self_stream,omitempty"`
	Self_video                 *bool        `json:"self_video,omitempty"`
	Suppress                   *bool        `json:"suppress,omitempty"`
	Request_to_speak_timestamp *string      `json:"request_to_speak_timestamp,omitempty"`
}

type VoiceRegion struct {
	Id         *string `json:"id,omitempty"`
	Name       *string `json:"name,omitempty"`
	Optimal    *bool   `json:"optimal,omitempty"`
	Deprecated *bool   `json:"deprecated,omitempty"`
	Custom     *bool   `json:"custom,omitempty"`
}
