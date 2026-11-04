package data

type Soundboard struct {
	Name       *string  `json:"name,omitempty"`
	Sound_id   *string  `json:"sound_id,omitempty"`
	Volume     *float64 `json:"volume,omitempty"`
	Emoji_id   *string  `json:"emoji_id,omitempty"`
	Emoji_name *string  `json:"emoji_name,omitempty"`
	Guild_id   *string  `json:"guild_id,omitempty"`
	Available  *bool    `json:"available,omitempty"`
	User       *User    `json:"user,omitempty"`
}
