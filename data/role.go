package data

type Role struct {
	Id            string      `json:"id"`
	Name          string      `json:"name"`
	Color         int         `json:"color"`
	Colors        []RoleColor `json:"colors,omitempty"`
	Hoist         bool        `json:"hoist"`
	Icon          *string     `json:"icon,omitempty"`
	Unicode_emoji *string     `json:"unicode_emoji,omitempty"`
	Position      int         `json:"position"`
	Permissions   string      `json:"permissions"`
	Managed       bool        `json:"managed"`
	Mentionable   bool        `json:"mentionable"`
	Tags          *RoleTags   `json:"tags,omitempty"`
	Flags         int         `json:"flags"`
}

type RoleTags struct {
	Bot_id                  *string `json:"bot_id,omitempty"`
	Integration_id          *string `json:"integration_id,omitempty"`
	Premium_subscriber      bool    `json:"premium_subscriber,omitempty"`
	Subscription_listing_id *string `json:"subscription_listing_id,omitempty"`
	Available_for_purchase  bool    `json:"available_for_purchase,omitempty"`
	Guild_connections       bool    `json:"guild_connections,omitempty"`
}

type RoleColor struct {
	Primary_color   int `json:"primary_color"`
	Secondary_color int `json:"secondary_color,omitempty"`
	Tertiary_color  int `json:"tertiary_color,omitempty"`
}
