package data 

type Invite struct {
	Type *int `json:"type,omitempty"`
	Code *string `json:"code,omitempty"`
	Guild *PartialGuild `json:"guild,omitempty"`
	Channel *PartialChannel `json:"channel,omitempty"`
	Inviter *User `json:"inviter,omitempty"`
	Target_type *int `json:"target_type,omitempty"`
	Target_user *User `json:"target_user,omitempty"`
	Target_application *Application `json:"target_application,omitempty"`
	Approximate_member_count *int `json:"approximate_member_count,omitempty"`
	Approximate_presence_count *int `json:"approximate_presence_count,omitempty"`
	Expires_at *string `json:"expires_at,omitempty"`
	Guild_scheduled_event *GuildScheduledEvent `json:"guild_scheduled_event,omitempty"`
	Flags *int `json:"flags,omitempty"`
	Roles []*Role `json:"roles,omitempty"`	
}

type InviteMetadata struct {
	Uses *int `json:"uses,omitempty"`
	Max_uses *int `json:"max_uses,omitempty"`
	Max_age *int `json:"max_age,omitempty"`
	Temporary *bool `json:"temporary,omitempty"`
	Created_at *string `json:"created_at,omitempty"`
}

type InviteStageInstance struct {
	Members []*GuildMember `json:"members,omitempty"`
	Participant_count *int `json:"participant_count,omitempty"`
	Speaker_count *int `json:"speaker_count,omitempty"`
	Topic *string `json:"topic,omitempty"`
}