package data

type Channel struct {
	Id                                 string                `json:"id"`
	Type                               int                   `json:"type"`
	Guild_id                           *string               `json:"guild_id,omitempty"`
	Position                           *int                  `json:"position,omitempty"`
	Permission_overwrites              []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	Name                               *string               `json:"name,omitempty"`
	Topic                              *string               `json:"topic,omitempty"`
	Nsfw                               *bool                 `json:"nsfw,omitempty"`
	Last_message_id                    *string               `json:"last_message_id,omitempty"`
	Bitrate                            *int                  `json:"bitrate,omitempty"`
	User_limit                         *int                  `json:"user_limit,omitempty"`
	Rate_limit_per_user                *int                  `json:"rate_limit_per_user,omitempty"`
	Recipients                         []PartialUser         `json:"recipients,omitempty"`
	Icon                               *string               `json:"icon,omitempty"`
	Owner_id                           *string               `json:"owner_id,omitempty"`
	Application_id                     *string               `json:"application_id,omitempty"`
	Managed                            *bool                 `json:"managed,omitempty"`
	Parent_id                          *string               `json:"parent_id,omitempty"`
	Last_pin_timestamp                 *string               `json:"last_pin_timestamp,omitempty"`
	Rtc_region                         *string               `json:"rtc_region,omitempty"`
	Video_quality_mode                 *int                  `json:"video_quality_mode,omitempty"`
	Message_count                      *int                  `json:"message_count,omitempty"`
	Member_count                       *int                  `json:"member_count,omitempty"`
	Thread_metadata                    *ThreadMetadata       `json:"thread_metadata,omitempty"`
	Member                             *ThreadMember         `json:"member,omitempty"`
	Default_auto_archive_duration      *int                  `json:"default_auto_archive_duration,omitempty"`
	Permissions                        *string               `json:"permissions,omitempty"`
	App_permissions                    *string               `json:"app_permissions,omitempty"`
	Flags                              *int                  `json:"flags,omitempty"`
	Total_message_sent                 *int                  `json:"total_message_sent,omitempty"`
	Available_tags                     []ForumTag            `json:"available_tags,omitempty"`
	Applied_tags                       []string              `json:"applied_tags,omitempty"`
	Default_reaction_emoji             *DefaultReactionEmoji `json:"default_reaction_emoji,omitempty"`
	Default_thread_rate_limit_per_user *int                  `json:"default_thread_rate_limit_per_user,omitempty"`
	Default_sort_order                 *int                  `json:"default_sort_order,omitempty"`
	Default_forum_layout               *int                  `json:"default_forum_layout,omitempty"`
}

type PartialChannel struct {
	Id   string  `json:"id"`
	Name *string `json:"name,omitempty"`
}

type FollowedChannel struct {
	Channel_id string `json:"channel_id"`
	Webhook_id string `json:"webhook_id"`
}

type PermissionOverwrite struct {
	Id    string `json:"id"`
	Type  int    `json:"type"`
	Allow string `json:"allow"`
	Deny  string `json:"deny"`
}

type ThreadMetadata struct {
	Archived              *bool   `json:"archived,omitempty"`
	Auto_archive_duration *int    `json:"auto_archive_duration,omitempty"`
	Archive_timestamp     *string `json:"archive_timestamp,omitempty"`
	Locked                *bool   `json:"locked,omitempty"`
	Invitable             *bool   `json:"invitable,omitempty"`
	Created_timestamp     *string `json:"created_timestamp,omitempty"`
}

type ThreadMember struct {
	Id             *string      `json:"id,omitempty"`
	User_id        *string      `json:"user_id,omitempty"`
	Join_timestamp *string      `json:"join_timestamp,omitempty"`
	Flags          *int         `json:"flags,omitempty"`
	Member         *GuildMember `json:"member,omitempty"`
}

type DefaultReactionEmoji struct {
	Emoji_id   *string `json:"emoji_id,omitempty"`
	Emoji_name *string `json:"emoji_name,omitempty"`
}

type ForumTag struct {
	Id         string  `json:"id"`
	Name       string  `json:"name"`
	Moderated  *bool   `json:"moderated,omitempty"`
	Emoji_id   *string `json:"emoji_id,omitempty"`
	Emoji_name *string `json:"emoji_name,omitempty"`
}
