package data 

type Webhook struct {
	Id int64 `json:"id"`
	Type int `json:"type"`
	Guild_id int64 `json:"guild_id"`
	Channel_id int64 `json:"channel_id"` 
	User *User `json:"user,omitempty"`
	Name *string `json:"name,omitempty"`
	Avatar *string `json:"avatar,omitempty"`
	Token *string `json:"token,omitempty"`
	Application_id int64 `json:"application_id"`
	Source_guild *PartialGuild `json:"source_guild,omitempty"`
	Source_channel *PartialChannel `json:"source_channel,omitempty"`
	Url *string `json:"url,omitempty"`
}