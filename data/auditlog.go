package data

type AuditLog struct {
	Application_commands   []ApplicationCommand  `json:"application_commands,omitempty"`
	Audit_log_entries      []AuditLogEntry       `json:"audit_log_entries,omitempty"`
	Auto_moderation_rules  []AutoModerationRule  `json:"auto_moderation_rules,omitempty"`
	Guild_scheduled_events []GuildScheduledEvent `json:"guild_scheduled_events,omitempty"`
	Integrations           []Integration         `json:"integrations,omitempty"`
	Threads                []Channel             `json:"threads,omitempty"`
	Users                  []User                `json:"users,omitempty"`
	Webhooks               []Webhook             `json:"webhooks,omitempty"`
}

type AuditLogEntry struct {
	Target_id   *string             `json:"target_id,omitempty"`
	Changes     []AuditLogChange    `json:"changes,omitempty"`
	User_id     *string             `json:"user_id,omitempty"`
	Id          string              `json:"id"`
	Action_type int                 `json:"action_type"`
	Options     *OptionalAuditEntry `json:"options,omitempty"`
	Reason      *string             `json:"reason,omitempty"`
}

type OptionalAuditEntry struct {
	Application_id                    *string `json:"application_id,omitempty"`
	Auto_moderation_rule_id           *string `json:"auto_moderation_rule_id,omitempty"`
	Auto_moderation_rule_trigger_type *string `json:"auto_moderation_rule_trigger_type,omitempty"`
	Channel_id                        *string `json:"channel_id,omitempty"`
	Count                             int     `json:"count,omitempty"`
	Delete_member_days                *int    `json:"delete_member_days,omitempty"`
	Id                                *string `json:"id,omitempty"`
	Members_removed                   *string `json:"members_removed,omitempty"`
	Role_name                         *string `json:"role_name,omitempty"`
	Type                              *string `json:"type,omitempty"`
	Integration_type                  *string `json:"integration_type,omitempty"`
	Status                            *string `json:"status,omitempty"`
}

type AuditLogChange struct {
	Key       *string `json:"key,omitempty"`
	Old_value *any    `json:"old_value,omitempty"`
	New_value *any    `json:"new_value,omitempty"`
}
