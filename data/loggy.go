package data

type Lobby struct {
	Id             string             `json:"id"`
	Application_id *string            `json:"application_id,omitempty"`
	Metadata       *map[string]string `json:"metadata,omitempty"`
	Members        *[]LobbyMember     `json:"members,omitempty"`
	Linked_channel *Channel           `json:"linked_channel,omitempty"`
}

type LobbyMember struct {
	Id              string             `json:"id"`
	Metadata        *map[string]string `json:"metadata,omitempty"`
	Flags           *int               `json:"flags,omitempty"`
	Additional_name *string            `json:"additional_name,omitempty"`
}
