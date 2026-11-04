package data

type Entitlement struct {
	Id             string  `json:"id"`
	Sku_id         string  `json:"sku_id"`
	Application_id string  `json:"application_id"`
	User_id        string  `json:"user_id"`
	Type           int     `json:"type"`
	Deleted        bool    `json:"deleted"`
	Starts_at      *string `json:"starts_at,omitempty"`
	Ends_at        *string `json:"ends_at,omitempty"`
	Guild_id       *string `json:"guild_id,omitempty"`
	Consumed       bool    `json:"consumed"`
}
