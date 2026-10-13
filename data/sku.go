package data 

type SKU struct {
	Id int64 `json:"id"`
	Type int `json:"type"` 
	Application_id *int64 `json:"application_id,omitempty"`
	Name *string `json:"name,omitempty"`
	Slug *string `json:"slug,omitempty"`
	Flags *int `json:"flags,omitempty"`
}