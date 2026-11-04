package data

type StageInstance struct {
	Id                       *string `json:"id,omitempty"`
	Guild_id                 *string `json:"guild_id,omitempty"`
	Channel_id               *string `json:"channel_id,omitempty"`
	Topic                    *string `json:"topic,omitempty"`
	Privacy_level            *int    `json:"privacy_level,omitempty"`
	Discoverable_disabled    *bool   `json:"discoverable_disabled,omitempty"`
	Guild_scheduled_event_id *string `json:"guild_scheduled_event_id,omitempty"`
}
