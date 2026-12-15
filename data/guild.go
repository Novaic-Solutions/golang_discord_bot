package data

type Guild struct {
	Id                            string         `json:"id"`
	Name                          string         `json:"name"`
	Icon                          *string        `json:"icon,omitempty"`
	Icon_hash                     *string        `json:"icon_hash,omitempty"`
	Splash                        *string        `json:"splash,omitempty"`
	Discovery_splash              *string        `json:"discovery_splash,omitempty"`
	Owner                         *bool          `json:"owner,omitempty"`
	Owner_id                      string         `json:"owner_id"`
	Permissions                   *string        `json:"permissions"`
	Region                        *string        `json:"region,omitempty"`
	Afk_channel_id                *string        `json:"afk_channel_id,omitempty"`
	Afk_timeout                   int            `json:"afk_timeout"`
	Widget_enabled                *bool          `json:"widget_enabled"`
	Widget_channel_id             *string        `json:"widget_channel_id"`
	Verification_level            int            `json:"verification_level"`
	Default_message_notifications int            `json:"default_message_notifications"`
	Explicit_content_filter       int            `json:"explicit_content_filter"`
	Roles                         []Role         `json:"roles"`
	Emojis                        []Emoji        `json:"emojis"`
	Features                      []string       `json:"features"`
	Mfa_level                     int            `json:"mfa_level"`
	Application_id                *string        `json:"application_id,omitempty"`
	System_channel_id             *string        `json:"system_channel_id,omitempty"`
	System_channel_flags          int            `json:"system_channel_flags"`
	Rules_channel_id              *string        `json:"rules_channel_id,omitempty"`
	Max_presences                 *int           `json:"max_presences,omitempty"`
	Max_members                   *int           `json:"max_members"`
	Vanity_url_code               *string        `json:"vanity_url_code,omitempty"`
	Description                   *string        `json:"description,omitempty"`
	Banner                        *string        `json:"banner,omitempty"`
	Premium_tier                  int            `json:"premium_tier"`
	Premium_subscription_count    *int           `json:"premium_subscription_count"`
	Preferred_local               string         `json:"preferred_local"`
	Public_updates_channel_id     *string        `json:"public_updates_channel_id,omitempty"`
	Max_video_channel_users       *int           `json:"max_video_channel_users"`
	Max_stage_video_channel_users *int           `json:"max_stage_video_channel_users"`
	Approximate_member_count      *int           `json:"approximate_member_count"`
	Approximate_presence_count    *int           `json:"approximate_presence_count"`
	Welcome_screen                *WelcomeScreen `json:"welcome_screen"`
	Nsfw_level                    int            `json:"nsfw_level"`
	Stickers                      []Sticker      `json:"stickers"`
	Premium_progress_bar_enabled  bool           `json:"premium_progress_bar_enabled"`
	Safety_alerts_channel_id      *string        `json:"safety_alerts_channel_id,omitempty"`
	Incidents_data                *IncidentsData `json:"incidents_data,omitempty"`
}

type UnavailableGuild struct {
	Id          string `json:"id"`
	Unavailable bool   `json:"unavailable"`
}

type PartialGuild struct {
	Id   string  `json:"id"`
	Name string  `json:"name"`
	Icon *string `json:"icon,omitempty"`
}

type GuildPreview struct {
	Id                         string    `json:"id"`
	Name                       string    `json:"name"`
	Icon                       *string   `json:"icon,omitempty"`
	Splash                     *string   `json:"splash,omitempty"`
	Discovery_splash           *string   `json:"discovery_splash,omitempty"`
	Emojis                     []Emoji   `json:"emojis"`
	Features                   []string  `json:"features"`
	Approximate_member_count   *int      `json:"approximate_member_count"`
	Approximate_presence_count *int      `json:"approximate_presence_count"`
	Description                *string   `json:"description,omitempty"`
	Stickers                   []Sticker `json:"stickers"`
}

type GuildWidgetSettings struct {
	Enabled    bool    `json:"enabled"`
	Channel_id *string `json:"channel_id,omitempty"`
}

type GuildWidget struct {
	Id             string        `json:"id"`
	Name           string        `json:"name"`
	Instant_invite *string       `json:"instant_invite,omitempty"`
	Channels       []Channel     `json:"channels"`
	Members        []PartialUser `json:"members"`
	Presence_count int           `json:"presence_count"`
}

type GuildMember struct {
	User                         *User             `json:"user,omitempty"`
	Nick                         *string           `json:"nick,omitempty"`
	Avatar                       *string           `json:"avatar,omitempty"`
	Banner                       *string           `json:"banner,omitempty"`
	Roles                        []string          `json:"roles"`
	Joined_at                    string            `json:"joined_at"`
	Premium_since                *string           `json:"premium_since,omitempty"`
	Deaf                         bool              `json:"deaf"`
	Mute                         bool              `json:"mute"`
	Flags                        int               `json:"flags"`
	Pending                      *bool             `json:"pending,omitempty"`
	Permissions                  *string           `json:"permissions"`
	Communication_disabled_until *string           `json:"communication_disabled_until,omitempty"`
	Avatar_decoration_data       *AvatarDecoration `json:"avatar_decoration_data,omitempty"`
	Collectibles                 *[]Collectible    `json:"collectibles,omitempty"`
}

type Integration struct {
	Id                  string                  `json:"id"`
	Name                string                  `json:"name"`
	Type                int                     `json:"type"`
	Enabled             bool                    `json:"enabled"`
	Syncing             *bool                   `json:"syncing,omitempty"`
	Role_id             string                  `json:"role_id,omitempty"`
	Enable_emoticons    *bool                   `json:"enable_emoticons,omitempty"`
	Expire_behavior     *int                    `json:"expire_behavior,omitempty"`
	Expire_grace_period *int                    `json:"expire_grace_period,omitempty"`
	User                *User                   `json:"user,omitempty"`
	Account             *IntegrationAccount     `json:"account,omitempty"`
	Synced_at           *string                 `json:"synced_at,omitempty"`
	Subscriber_count    *int                    `json:"subscriber_count,omitempty"`
	Revoked             *bool                   `json:"revoked,omitempty"`
	Application         *IntegrationApplication `json:"application,omitempty"`
	Scopes              []string                `json:"scopes,omitempty"`
}

type PartialServerIntegration struct {
	Id          string                  `json:"id"`
	Name        string                  `json:"name"`
	Type        int                     `json:"type"`
	Enabled     bool                    `json:"enabled"`
	User        *User                   `json:"user,omitempty"`
	Account     *IntegrationAccount     `json:"account,omitempty"`
	Application *IntegrationApplication `json:"application,omitempty"`
	Scopes      []string                `json:"scopes,omitempty"`
}

type IntegrationAccount struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type IntegrationApplication struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Icon        *string `json:"icon,omitempty"`
	Description *string `json:"description,omitempty"`
	Bot         *User   `json:"bot,omitempty"`
}

type Ban struct {
	User   *User   `json:"user,omitempty"`
	Reason *string `json:"reason,omitempty"`
}

type WelcomeScreen struct {
	Description      *string                `json:"description,omitempty"`
	Welcome_channels []WelcomeScreenChannel `json:"welcome_channels,omitempty"`
}

type WelcomeScreenChannel struct {
	Channel_id  string  `json:"channel_id"`
	Description *string `json:"description,omitempty"`
	Emoji_id    *string `json:"emoji_id,omitempty"`
	Emoji_name  *string `json:"emoji_name,omitempty"`
}

type GuildOnboarding struct {
	Guild_id            string             `json:"guild_id"`
	Prompts             []OnboardingPrompt `json:"prompts"`
	Default_channel_ids []string           `json:"default_channel_ids"`
	Enabled             bool               `json:"enabled"`
	Mode                int                `json:"mode"`
}

type OnboardingPrompt struct {
	Id            string                   `json:"id"`
	Type          int                      `json:"type"`
	Options       []OnboardingPromptOption `json:"options,omitempty"`
	Title         string                   `json:"title"`
	Single_select bool                     `json:"single_select"`
	Required      bool                     `json:"required"`
	In_onboarding bool                     `json:"in_onboarding"`
}

type OnboardingPromptOption struct {
	Id             string   `json:"id"`
	Channel_ids    []string `json:"channel_ids,omitempty"`
	Role_ids       []string `json:"role_ids,omitempty"`
	Emoji          *Emoji   `json:"emoji,omitempty"`
	Emoji_id       *string  `json:"emoji_id,omitempty"`
	Emoji_name     *string  `json:"emoji_name,omitempty"`
	Emoji_animated *bool    `json:"emoji_animated,omitempty"`
	Title          string   `json:"title"`
	Description    *string  `json:"description,omitempty"`
}

type IncidentsData struct {
	Invites_disabled_until *string `json:"invites_disabled_until,omitempty"`
	Dms_disabled_until     *string `json:"dms_disabled_until,omitempty"`
	Dm_spam_detected_at    *string `json:"dm_spam_detected_at,omitempty"`
	Raid_detected_at       *string `json:"raid_detected_at,omitempty"`
}
