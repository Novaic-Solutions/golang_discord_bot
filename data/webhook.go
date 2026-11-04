package data

type Webhook struct {
	Id             string          `json:"id"`
	Type           int             `json:"type"`
	Guild_id       string          `json:"guild_id"`
	Channel_id     string          `json:"channel_id"`
	User           *User           `json:"user,omitempty"`
	Name           *string         `json:"name,omitempty"`
	Avatar         *string         `json:"avatar,omitempty"`
	Token          *string         `json:"token,omitempty"`
	Application_id string          `json:"application_id"`
	Source_guild   *PartialGuild   `json:"source_guild,omitempty"`
	Source_channel *PartialChannel `json:"source_channel,omitempty"`
	Url            *string         `json:"url,omitempty"`
}
