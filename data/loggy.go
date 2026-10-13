package data

type Lobby struct {
	Id int64 `json:"id"`
	Application_id *int64 `json:"application_id,omitempty"`
	Metadata *map[string]string `json:"metadata,omitempty"`
	Members *[]LobbyMember `json:"members,omitempty"`
	Linked_channel *Channel `json:"linked_channel,omitempty"`
}

type LobbyMember struct {
	Id int64 `json:"id"`
	Metadata *map[string]string `json:"metadata,omitempty"`
	Flags *int `json:"flags,omitempty"`
	Additional_name *string `json:"additional_name,omitempty"`
}
