package data

const (
	CROSSPOSTED = 1 << 0
	IS_CROSSPOST = 1 << 1
	SUPPRESS_EMBEDS = 1 << 2
	SOURCE_MESSAGE_DELETED = 1 << 3
	URGENT = 1 << 4
	HAS_THREAD = 1 << 5
	EPHEMERAL = 1 << 6
	LOADING = 1 << 7
	FAILED_TO_MENTION_SOME_ROLES_IN_THREAD = 1 << 8
	SUPPRESS_NOTIFICATIONS = 1 << 12
	IS_VOICE_MESSAGE = 1 << 13
	HAS_SNAPSHOT =  1 << 14
	IS_COMPONENT_V2 = 1 << 15
)

type Message struct {
	Id                     string                      `json:"id"`
	Channel_id             string                      `json:"channel_id"`
	Author                 *User                       `json:"author,omitempty"`
	Content                *string                     `json:"content,omitempty"`
	Timestamp              *string                     `json:"timestamp,omitempty"`
	Edited_timestamp       *string                     `json:"edited_timestamp,omitempty"`
	Tts                    *bool                       `json:"tts,omitempty"`
	Mention_everyone       *bool                       `json:"mention_everyone,omitempty"`
	Mentions               []User                      `json:"mentions,omitempty"`
	Mentioned_roles        []string                    `json:"mentioned_roles,omitempty"`
	Mention_channels       []ChannelMention            `json:"mention_channels,omitempty"`
	Attachments            []Attachment                `json:"attachments,omitempty"`
	Embeds                 []Embed                     `json:"embeds,omitempty"`
	Reactions              []Reaction                  `json:"reactions,omitempty"`
	Nonce                  *string                     `json:"nonce,omitempty"`
	Pinned                 *bool                       `json:"pinned,omitempty"`
	Webhook_id             *string                     `json:"webhook_id,omitempty"`
	Type                   *int                        `json:"type,omitempty"`
	Activity               *int                        `json:"activity,omitempty"`
	Application            *Application                `json:"application,omitempty"`
	Application_id         *string                     `json:"application_id,omitempty"`
	Flags                  *int                        `json:"flags,omitempty"`
	Message_reference      *MessageReference           `json:"message_reference,omitempty"`
	Message_snapshots      []MessageSnapshot           `json:"message_snapshots,omitempty"`
	Referenced_message     *Message                    `json:"referenced_message,omitempty"`
	Interaction_metadata   *MessageInteractionMetadata `json:"interaction_metadata,omitempty"`
	Interaction            *MessageInteraction         `json:"interaction,omitempty"`
	Thread                 *Channel                    `json:"thread,omitempty"`
	Components             []any                       `json:"components,omitempty"`
	Sticker_items          []StickerItem               `json:"sticker_items,omitempty"`
	Stickers               []Sticker                   `json:"stickers,omitempty"`
	Position               *int                        `json:"position,omitempty"`
	Role_subscription_data *RoleSubscriptionData       `json:"role_subscription_data,omitempty"`
	Resolved               *ResolvedData               `json:"resolved,omitempty"`
	Poll                   *Poll                       `json:"poll,omitempty"`
	Call                   *MessageCall                `json:"call,omitempty"`
	Shared_client_theme    *SharedClientTheme          `json:"shared_client_theme,omitempty"`
}

type ChannelMention struct {
	Id       string  `json:"id"`
	Guild_id string  `json:"guild_id"`
	Type     *int    `json:"type,omitempty"`
	Name     *string `json:"name,omitempty"`
}

type Attachment struct {
	Id                  string       `json:"id"`
	Filename            *string      `json:"filename,omitempty"`
	Title               *string      `json:"title,omitempty"`
	Description         *string      `json:"description,omitempty"`
	Content_type        *string      `json:"content_type,omitempty"`
	Size                *int         `json:"size,omitempty"`
	Url                 *string      `json:"url,omitempty"`
	Proxy_url           *string      `json:"proxy_url,omitempty"`
	Height              *int         `json:"height,omitempty"`
	Width               *int         `json:"width,omitempty"`
	Placeholder         *string      `json:"placeholder,omitempty"`
	Placeholder_version *int         `json:"placeholder_version,omitempty"`
	Ephemeral           *bool        `json:"ephemeral,omitempty"`
	Duration_secs       float64      `json:"duration_secs,omitempty"`
	Waveform            *string      `json:"waveform,omitempty"`
	Flags               *int         `json:"flags,omitempty"`
	Clip_participants   []User       `json:"clip_participants,omitempty"`
	Clip_created_at     *string      `json:"clip_created_at,omitempty"`
	Application         *Application `json:"application,omitempty"`
}

type Embed struct {
	Title       *string        `json:"title,omitempty"`
	Type        *string        `json:"type,omitempty"`
	Description *string        `json:"description,omitempty"`
	Url         *string        `json:"url,omitempty"`
	Timestamp   *string        `json:"timestamp,omitempty"`
	Color       *int           `json:"color,omitempty"`
	Footer      *EmbedFooter   `json:"footer,omitempty"`
	Image       *EmbedImage    `json:"image,omitempty"`
	Thumbnail   *EmbedImage    `json:"thumbnail,omitempty"`
	Video       *EmbedVideo    `json:"video,omitempty"`
	Provider    *EmbedProvider `json:"provider,omitempty"`
	Author      *EmbedAuthor   `json:"author,omitempty"`
	Fields      []EmbedField   `json:"fields,omitempty"`
}

type EmbedVideo struct {
	Url                 *string `json:"url,omitempty"`
	Proxy_url           *string `json:"proxy_url,omitempty"`
	Height              *int    `json:"height,omitempty"`
	Width               *int    `json:"width,omitempty"`
	Content_type        *string `json:"content_type,omitempty"`
	Placeholder         *string `json:"placeholder,omitempty"`
	Placeholder_version *int    `json:"placeholder_version,omitempty"`
	Description         *string `json:"description,omitempty"`
	Flags               *int    `json:"flags,omitempty"`
}

type EmbedImage struct {
	Url                 *string `json:"url,omitempty"`
	Proxy_url           *string `json:"proxy_url,omitempty"`
	Height              *int    `json:"height,omitempty"`
	Width               *int    `json:"width,omitempty"`
	Content_type        *string `json:"content_type,omitempty"`
	Placeholder         *string `json:"placeholder,omitempty"`
	Placeholder_version *int    `json:"placeholder_version,omitempty"`
	Description         *string `json:"description,omitempty"`
	Flags               *int    `json:"flags,omitempty"`
}

type EmbedProvider struct {
	Name *string `json:"name,omitempty"`
	Url  *string `json:"url,omitempty"`
}

type EmbedAuthor struct {
	Name           *string `json:"name,omitempty"`
	Url            *string `json:"url,omitempty"`
	Icon_url       *string `json:"icon_url,omitempty"`
	Proxy_icon_url *string `json:"proxy_icon_url,omitempty"`
}

type EmbedFooter struct {
	Text           *string `json:"text,omitempty"`
	Icon_url       *string `json:"icon_url,omitempty"`
	Proxy_icon_url *string `json:"proxy_icon_url,omitempty"`
}

type EmbedField struct {
	Name   *string `json:"name,omitempty"`
	Value  *string `json:"value,omitempty"`
	Inline *bool   `json:"inline,omitempty"`
}

type Reaction struct {
	Count         *int                  `json:"count,omitempty"`
	Count_details *ReactionCountDetails `json:"count_details,omitempty"`
	Me            *bool                 `json:"me,omitempty"`
	Me_burst      *bool                 `json:"me_burst,omitempty"`
	Emoji         *Emoji                `json:"emoji,omitempty"`
	Burst_colors  *[]string             `json:"burst_colors,omitempty"`
}

type MessageReference struct {
	Type               *int    `json:"type,omitempty"`
	Message_id         *string `json:"message_id,omitempty"`
	Channel_id         *string `json:"channel_id,omitempty"`
	Guild_id           *string `json:"guild_id,omitempty"`
	Fail_if_not_exists *bool   `json:"fail_if_not_exists,omitempty"`
}

type MessageSnapshot struct {
	Message *Message `json:"message,omitempty"`
}

type MessageInteractionMetadata struct {
	Id                             *string `json:"id,omitempty"`
	Type                           int     `json:"type,omitempty"`
	User                           *User   `json:"user,omitempty"`
	Authorizing_integration_owners any     `json:"authorizing_integration_owners,omitempty"`
	Original_response_message_id   *string `json:"original_response_message_id,omitempty"`
	Target_user                    *User   `json:"target_user,omitempty"`
	Target_message_id              *string `json:"target_message_id,omitempty"`
}

type PollResults struct {
	Poll_question_text *string `json:"poll_question_text,omitempty"`
}

type AttachmentRequest struct {
	Id            *string `json:"id,omitempty"`
	Filename      *string `json:"filename,omitempty"`
	Title         *string `json:"title,omitempty"`
	Description   *string `json:"description,omitempty"`
	Duration_secs float64 `json:"duration_secs,omitempty"`
	Waveform      *string `json:"waveform,omitempty"`
	Is_spoiler    *bool   `json:"is_spoiler,omitempty"`
}

type AllowedMentions struct {
	Parse        *[]string `json:"parse,omitempty"`
	Users        *[]string `json:"users,omitempty"`
	Roles        *[]string `json:"roles,omitempty"`
	Replied_user *bool     `json:"replied_user,omitempty"`
}

type RoleSubscriptionData struct {
	Role_subscription_listing_id *string `json:"role_subscription_listing_id,omitempty"`
	Tier_name                    *string `json:"tier_name,omitempty"`
	Total_months_subscribed      *string `json:"total_months_subscribed,omitempty"`
	Is_renewal                   *bool   `json:"is_renewal,omitempty"`
}

type Pin struct {
	Pinned_at *string  `json:"pinned_at,omitempty"`
	Message   *Message `json:"message,omitempty"`
}

type SharedClientTheme struct {
	Colors         *[]string `json:"colors,omitempty"`
	Gradient_angle int       `json:"gradient_angle,omitempty"`
	Base_mix       int       `json:"base_mix,omitempty"`
	Base_theme     *int      `json:"base_theme,omitempty"`
}

type MessageCall struct {
	Participants    []string `json:"participants,omitempty"`
	Ended_timestamp *string  `json:"ended_timestamp,omitempty"`
}

type ReactionCountDetails struct {
	Burst  *int `json:"burst,omitempty"`
	Normal *int `json:"normal,omitempty"`
}
