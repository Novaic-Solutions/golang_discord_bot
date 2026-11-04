package data

type AutoModerationRule struct {
	Id               *string          `json:"id,omitempty"`
	Guild_id         *string          `json:"guild_id,omitempty"`
	Name             *string          `json:"name,omitempty"`
	Creator_id       *string          `json:"creator_id,omitempty"`
	Event_type       *string          `json:"event_type,omitempty"`
	Trigger_type     *string          `json:"trigger_type,omitempty"`
	Trigger_metadata *TriggerMetadata `json:"trigger_metadata,omitempty"`
	Actions          *string          `json:"actions,omitempty"`
	Enabled          *bool            `json:"enabled,omitempty"`
	Exempt_roles     *string          `json:"exempt_roles,omitempty"`
	Exempt_channels  *string          `json:"exempt_channels,omitempty"`
}

type TriggerMetadata struct {
	Keyword_filter *string   `json:"keyword_filter,omitempty"`
	Regex_patterns *string   `json:"regex_patterns,omitempty"`
	Presets        *[]string `json:"presets,omitempty"`
	Allow_list     *string   `json:"allow_list,omitempty"`
}

type AutoModerationAction struct {
	Type     *int            `json:"type,omitempty"`
	Metadata *ActionMetadata `json:"metadata,omitempty"`
}

type ActionMetadata struct {
	Channel_id       *string `json:"channel_id,omitempty"`
	Duration_seconds *int    `json:"duration_seconds,omitempty"`
	Custom_message   *string `json:"custom_message,omitempty"`
}
