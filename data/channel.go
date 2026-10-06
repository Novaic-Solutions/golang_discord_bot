package data 

type Channel struct {
	Id int64 `json:"id"`
	Type int `json:"type"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Position *int `json:"position,omitempty"`
	Permission_overwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	Name *string `json:"name,omitempty"`
	Topic *string `json:"topic,omitempty"`
	Nsfw *bool `json:"nsfw,omitempty"`
	Last_message_id *int64 `json:"last_message_id,omitempty"`
	Bitrate *int `json:"bitrate,omitempty"`
	User_limit *int `json:"user_limit,omitempty"`
	Rate_limit_per_user *int `json:"rate_limit_per_user,omitempty"`
	Recipients []PartialUser `json:"recipients,omitempty"`
	Icon *string `json:"icon,omitempty"`
	Owner_id *int64 `json:"owner_id,omitempty"`
	Application_id *int64 `json:"application_id,omitempty"`
	Managed *bool `json:"managed,omitempty"`
	Parent_id *int64 `json:"parent_id,omitempty"`
	Last_pin_timestamp *string `json:"last_pin_timestamp,omitempty"`
	Rtc_region *string `json:"rtc_region,omitempty"`
	Video_quality_mode *int `json:"video_quality_mode,omitempty"`
	Message_count *int `json:"message_count,omitempty"`
	Member_count *int `json:"member_count,omitempty"`
	Thread_metadata *ThreadMetadata `json:"thread_metadata,omitempty"`
	Member *ThreadMember `json:"member,omitempty"`
	Default_auto_archive_duration *int `json:"default_auto_archive_duration,omitempty"`
	Permissions *string `json:"permissions,omitempty"`
	App_permissions *string `json:"app_permissions,omitempty"`
	Flags *int `json:"flags,omitempty"`
	Total_message_sent *int `json:"total_message_sent,omitempty"`
	Available_tags []ForumTag `json:"available_tags,omitempty"`
	Applied_tags []int64 `json:"applied_tags,omitempty"`
	Default_reaction_emoji *DefaultReactionEmoji `json:"default_reaction_emoji,omitempty"`
	Default_thread_rate_limit_per_user *int `json:"default_thread_rate_limit_per_user,omitempty"`
	Default_sort_order *int `json:"default_sort_order,omitempty"`
	Default_forum_layout *int `json:"default_forum_layout,omitempty"`
}