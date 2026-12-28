package data

type Emoji struct {
	Id             string       `json:"id"`
	Name           string       `json:"name"`
	Roles          []string     `json:"roles,omitempty"`
	User           *PartialUser `json:"user,omitempty"`
	Require_colons *bool        `json:"require_colons,omitempty"`
	Managed        *bool        `json:"managed,omitempty"`
	Animated       *bool        `json:"animated,omitempty"`
	Available      *bool        `json:"available,omitempty"`
}

type PartialEmoji struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Animated *bool  `json:"animated,omitempty"`
}