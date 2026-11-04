package data

type SKU struct {
	Id             string  `json:"id"`
	Type           int     `json:"type"`
	Application_id *string `json:"application_id,omitempty"`
	Name           *string `json:"name,omitempty"`
	Slug           *string `json:"slug,omitempty"`
	Flags          *int    `json:"flags,omitempty"`
}
