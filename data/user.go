package data

type User struct {
	Id string `json:"id"`
	Username string `json:"username"`
	Discriminator string `json:"discriminator"`
	Global_name *string `json:"global_name,omitempty"`
	Avatar *string `json:"avatar,omitempty"`
	Bot bool `json:"bot,omitempty"`
	System bool `json:"system,omitempty"`
	Mfa_enabled bool `json:"mfa_enabled,omitempty"`
	Banner *string `json:"banner,omitempty"`
	Accent_color *int `json:"accent_color,omitempty"`
	Locale *string `json:"locale,omitempty"`
	Verified bool `json:"verified,omitempty"`
	Email *string `json:"email,omitempty"`
	Flags int `json:"flags"`
	Premium_type int `json:"premium_type,omitempty"`
	Public_flags int `json:"public_flags,omitempty"`
	Avatar_decoration *AvatarDecoration `json:"avatar_decoration,omitempty"`
	Collectibles *[]Collectible `json:"collectibles,omitempty"`
	Primary_guild *PrimaryGuild `json:"primary_guild,omitempty"`
}

type PartialUser struct {
	Id string `json:"id"`
	Username string `json:"username"`
	Discriminator string `json:"discriminator"`
	Avatar *string `json:"avatar,omitempty"`
	Status *string `json:"status,omitempty"`
	Avatar_url *string `json:"avatar_url,omitempty"`
}

type PrimaryGuild struct {
	Identity_guild_id string `json:"identity_guild_id"`
	Identity_enabled bool `json:"identity_enabled"`
	Tag *string `json:"tag,omitempty"`
	Badge *string `json:"badge,omitempty"`
}

type AvatarDecoration struct {
	Asset string `json:"asset"`
	Sku_id string `json:"sku_id"`
}

type Collectible struct {
	Nameplate Nameplate `json:"nameplate"`
}

type Nameplate struct {
	Sku_id string `json:"sku_id"`
	Asset string `json:"asset"`
	Label string `json:"label"`
	Pallette string `json:"pallette"`
}

type Connection struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Revoked *bool `json:"revoked,omitempty"`
	Integrations *[]PartialServerIntegration `json:"integrations,omitempty"`
	Verified bool `json:"verified,omitempty"`
	Friend_sync bool `json:"friend_sync,omitempty"`
	Show_activity bool `json:"show_activity,omitempty"`
	Two_way_link bool `json:"two_way_link,omitempty"`
	Visibility int `json:"visibility,omitempty"`
}

type ApplicationRoleConnection struct {
	Platform_name string `json:"platform_name"`
	Metadata *any `json:"metadata,omitempty"`
}