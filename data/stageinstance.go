package data

type StageInstance struct {
	Id *int64 `json:"id,omitempty"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Channel_id *int64 `json:"channel_id,omitempty"`
	Topic *string `json:"topic,omitempty"`
	Privacy_level *int `json:"privacy_level,omitempty"`
	Discoverable_disabled *bool `json:"discoverable_disabled,omitempty"`
	Guild_scheduled_event_id *int64 `json:"guild_scheduled_event_id,omitempty"`
}

