package events

type SendIdentify struct {
	Token *string `json:"token,omitempty"`
	Properties *IdentifyConnection `json:"properties,omitempty"`
	Comparess *bool `json:"compress,omitempty"`
	Large_threshold *int `json:"large_threshold,omitempty"`
	Shard *[]int `json:"shard,omitempty"`
	Presence *IdentifyPresence `json:"presence,omitempty"`
	Intents *int `json:"intents,omitempty"`
	Capabilities *int `json:"capabilities,omitempty"`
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