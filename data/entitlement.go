package data

type Entitlement struct {
	Id int64 `json:"id"`
	Sku_id int64 `json:"sku_id"`
	Application_id int64 `json:"application_id"`
	User_id int64 `json:"user_id"`
	Type int `json:"type"`
	Deleted bool `json:"deleted"`
	Starts_at *string `json:"starts_at,omitempty"`
	Ends_at *string `json:"ends_at,omitempty"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Consumed bool `json:"consumed"`
}