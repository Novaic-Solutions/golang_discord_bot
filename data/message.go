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
	Attachments []Attachment `json:"attachments,omitempty"`
	Embeds []Embed `json:"embeds,omitempty"`
	Reactions []Reaction `json:"reactions,omitempty"`
	Nonce *string `json:"nonce,omitempty"`
	Pinned *bool `json:"pinned,omitempty"`
	Webhook_id *int64 `json:"webhook_id,omitempty"`
	Type *int `json:"type,omitempty"`
	Activity *MessageActivity `json:"activity,omitempty"`
	Application *MessageApplication `json:"application,omitempty"`
	Application_id *int64 `json:"application_id,omitempty"`
	Flags *int `json:"flags,omitempty"`
	Message_reference *MessageReference `json:"message_reference,omitempty"`
	Message_snapshots []MessageSnapshot `json:"message_snapshots,omitempty"`
	Referenced_message *Message `json:"referenced_message,omitempty"`
	Interaction_metadata *MessageInteractionMetadata `json:"interaction_metadata,omitempty"`
	Interaction *MessageInteraction `json:"interaction,omitempty"`
	Thread *Channel `json:"thread,omitempty"`
	Components []MessageComponent `json:"components,omitempty"`
	Sticker_items []StickerItem `json:"sticker_items,omitempty"`
	Stickers []Sticker `json:"stickers,omitempty"`
	Position *int `json:"position,omitempty"`
	Role_subscription_data *RoleSubscriptionData `json:"role_subscription_data,omitempty"`
	Resolved *ResolvedData `json:"resolved,omitempty"`
	Poll *Poll `json:"poll,omitempty"`
	Call *MessageCall `json:"call,omitempty"`
	Shared_client_theme *SharedClientTheme `json:"shared_client_theme,omitempty"`
}

type ChannelMention struct {
	Id int64 `json:"id"`
	Guild_id int64 `json:"guild_id"`
	Type *int `json:"type,omitempty"`
	Name *string `json:"name,omitempty"`
}

type Attachment struct {
	Id int64 `json:"id"`
	Filename *string `json:"filename,omitempty"`
	Title *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Content_type *string `json:"content_type,omitempty"`
	Size *int `json:"size,omitempty"`
	Url *string `json:"url,omitempty"`
	Proxy_url *string `json:"proxy_url,omitempty"`
	Height *int `json:"height,omitempty"`
	Width *int `json:"width,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Placeholder_version *int `json:"placeholder_version,omitempty"`
	Ephemeral *bool `json:"ephemeral,omitempty"`
	Duration_secs float64 `json:"duration_secs,omitempty"`
	Waveform *string `json:"waveform,omitempty"`
	Flags *int `json:"flags,omitempty"`
	Clip_participants []User `json:"clip_participants,omitempty"`
	Clip_created_at *string `json:"clip_created_at,omitempty"`
	Application *Application `json:"application,omitempty"`
}

type Embed struct {
	Title *string `json:"title,omitempty"`
	Type *string `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
	Url *string `json:"url,omitempty"`
	Timestamp *string `json:"timestamp,omitempty"`
	Color *int `json:"color,omitempty"`
	Footer *EmbedFooter `json:"footer,omitempty"`
	Image *EmbedImage `json:"image,omitempty"`
	Thumbnail *EmbedImage `json:"thumbnail,omitempty"`
	Video *EmbedVideo `json:"video,omitempty"`
	Provider *EmbedProvider `json:"provider,omitempty"`
	Author *EmbedAuthor `json:"author,omitempty"`
	Fields []EmbedField `json:"fields,omitempty"`
}

type EmbedVideo struct {
	Url *string `json:"url,omitempty"`
	Proxy_url *string `json:"proxy_url,omitempty"`
	Height *int `json:"height,omitempty"`
	Width *int `json:"width,omitempty"`
	Content_type *string `json:"content_type,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Placeholder_version *int `json:"placeholder_version,omitempty"`
	Description *string `json:"description,omitempty"`
	Flags *int `json:"flags,omitempty"`
}

type EmbedImage struct {
	Url *string `json:"url,omitempty"`
	Proxy_url *string `json:"proxy_url,omitempty"`
	Height *int `json:"height,omitempty"`
	Width *int `json:"width,omitempty"`
	Content_type *string `json:"content_type,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Placeholder_version *int `json:"placeholder_version,omitempty"`
	Description *string `json:"description,omitempty"`
	Flags *int `json:"flags,omitempty"`
}

type EmbedProvider struct {
	Name *string `json:"name,omitempty"`
	Url *string `json:"url,omitempty"`
}

type EmbedAuthor struct {
	Name *string `json:"name,omitempty"`
	Url *string `json:"url,omitempty"`
	Icon_url *string `json:"icon_url,omitempty"`
	Proxy_icon_url *string `json:"proxy_icon_url,omitempty"`
}

type EmbedFooter struct {
	Text *string `json:"text,omitempty"`
	Icon_url *string `json:"icon_url,omitempty"`
	Proxy_icon_url *string `json:"proxy_icon_url,omitempty"`
}

type EmbedField struct {
	Name *string `json:"name,omitempty"`
	Value *string `json:"value,omitempty"`
	Inline *bool `json:"inline,omitempty"`
}