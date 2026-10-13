package events

type SendEvent struct {
	Op *int
	D any
}

type SendIdentify struct {
	Token *string `json:"token,omitempty"`
	Properties *IdentifyConnection `json:"properties,omitempty"`
	Comparess *bool `json:"compress,omitempty"`
	Large_threshold *int `json:"large_threshold,omitempty"`
	Shard *[]int `json:"shard,omitempty"`
	Presence *UpdatePresence `json:"presence,omitempty"`
	Intents *int `json:"intents,omitempty"`
	Capabilities *int `json:"capabilities,omitempty"`
}

type SendResume struct {
	Token *string `json:"token,omitempty"`
	Session_id *string `json:"session_id,omitempty"`
	Seq *int `json:"seq,omitempty"`
}

type SendRequestGuildMembers struct {
	Guild_id *string `json:"guild_id,omitempty"`
	Query *string `json:"query,omitempty"`
	Limit *int `json:"limit,omitempty"`
	Presences *bool `json:"presences,omitempty"`
	User_ids *[]int64 `json:"user_ids,omitempty"`
	Nonce *string `json:"nonce,omitempty"`
}

type SendRequestSoundboardSounds struct {
	Guild_ids *[]int64 `json:"guild_ids,omitempty"`
}

type SendRequestChannelInfo struct {
	Guild_id *int64 `json:"guild_id,omitempty"`
	Fields *[]string `json:"fields,omitempty"`
}

type IdentifyConnection struct {
	Os *string `json:"os,omitempty"`
	Browser *string `json:"browser,omitempty"`
	Device *string `json:"device,omitempty"`
}

type  GatewayPresenceUpdate struct {
	Since *int `json:"since,omitempty"`
	Activities *[]IdentifyActivity `json:"activities,omitempty"`

}

type Activity struct {
	
}