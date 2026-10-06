package data

type Message struct {
	Id int64 `json:"id"`
	Channel_id int64 `json:"channel_id"`
	Author *User `json:"author,omitempty"`
	Content *string `json:"content,omitempty"`
	Timestamp *string `json:"timestamp,omitempty"`
	Edited_timestamp *string `json:"edited_timestamp,omitempty"`
	Tts *bool `json:"tts,omitempty"`
	Mention_everyone *bool `json:"mention_everyone,omitempty"`
	Mentions []User `json:"mentions,omitempty"`
	Mentioned_roles []int64 `json:"mentioned_roles,omitempty"`
	Mention_channels []ChannelMention `json:"mention_channels,omitempty"`
	Mentioned_users []User `json:"mentioned_users,omitempty"`
}

type ChannelMention struct {
	Id int64 `json:"id"`
	Guild_id int64 `json:"guild_id"`
	Type *int `json:"type,omitempty"`
	Name *string `json:"name,omitempty"`
}
