package data

type GuildScheduledEvent struct {
	Id                   *string                            `json:"id,omitempty"`
	Guild_id             *string                            `json:"guild_id,omitempty"`
	Channel_id           *string                            `json:"channel_id,omitempty"`
	Creator_id           *string                            `json:"creator_id,omitempty"`
	Name                 *string                            `json:"name,omitempty"`
	Description          *string                            `json:"description,omitempty"`
	Scheduled_start_time *string                            `json:"scheduled_start_time,omitempty"`
	Scheduled_end_time   *string                            `json:"scheduled_end_time,omitempty"`
	Privacy_level        *int                               `json:"privacy_level,omitempty"`
	Status               *int                               `json:"status,omitempty"`
	Entity_type          *int                               `json:"entity_type,omitempty"`
	Entity_id            *string                            `json:"entity_id,omitempty"`
	Entity_metadata      *GuildScheduledEventEntityMetadata `json:"entity_metadata,omitempty"`
	Creator              *User                              `json:"creator,omitempty"`
	User_count           *int                               `json:"user_count,omitempty"`
	Image                *string                            `json:"image,omitempty"`
	Recurrence_rule      *string                            `json:"recurrence_rule,omitempty"`
}

type GuildScheduledEventEntityMetadata struct {
	Location *string `json:"location,omitempty"`
}

type GuildScheduledEventUser struct {
	Guild_scheduled_event_id *string      `json:"guild_scheduled_event_id,omitempty"`
	User                     *User        `json:"user,omitempty"`
	Member                   *GuildMember `json:"member,omitempty"`
}

type GuildScheduledEventRecurrenceRule struct {
	Start        *string `json:"start,omitempty"`
	End          *string `json:"end,omitempty"`
	Frequency    *string `json:"frequency,omitempty"`
	Interval     *int    `json:"interval,omitempty"`
	By_weekday   *[]int  `json:"by_weekday,omitempty"`
	By_month     *[]int  `json:"by_month,omitempty"`
	By_month_day *[]int  `json:"by_month_day,omitempty"`
	By_year_day  *[]int  `json:"by_year_day,omitempty"`
	Count        *int    `json:"count,omitempty"`
}
