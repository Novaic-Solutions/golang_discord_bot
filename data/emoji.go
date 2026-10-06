package data

type Emoji struct {
	Id int64 `json:"id"`
	Name string `json:"name"`
	Roles []int64 `json:"roles,omitempty"`
	User *PartialUser `json:"user,omitempty"`
	Require_colons *bool `json:"require_colons,omitempty"`
	Managed *bool `json:"managed,omitempty"`
	Animated *bool `json:"animated,omitempty"`
	Available *bool `json:"available,omitempty"`
}