package data

type GuildTemplate struct {
	Code                    *string       `json:"code,omitempty"`
	Name                    *string       `json:"name,omitempty"`
	Description             *string       `json:"description,omitempty"`
	Usage_count             *int          `json:"usage_count,omitempty"`
	Creator_id              *string       `json:"creator_id,omitempty"`
	Creator                 *User         `json:"creator,omitempty"`
	Created_at              *string       `json:"created_at,omitempty"`
	Updated_at              *string       `json:"updated_at,omitempty"`
	Source_guild_id         *string       `json:"source_guild_id,omitempty"`
	Serialized_source_guild *PartialGuild `json:"serialized_source_guild,omitempty"`
	Is_dirty                *bool         `json:"is_dirty,omitempty"`
}
