package data

type Application struct {
	Id                                   string                            `json:"id"`
	Name                                 string                            `json:"name"`
	Icon                                 *string                           `json:"icon"`
	Description                          string                            `json:"description"`
	Rpc_origins                          *[]string                         `json:"rpc_origins,omitempty"`
	Bot_public                           bool                              `json:"bot_public"`
	Bot_require_code_grant               bool                              `json:"bot_require_code_grant"`
	Terms_of_service_url                 *string                           `json:"terms_of_service_url,omitempty"`
	Privacy_policy_url                   *string                           `json:"privacy_policy_url,omitempty"`
	Owner                                *User                             `json:"owner,omitempty"`
	Verify_key                           *string                           `json:"verify_key,omitempty"`
	Team                                 *Team                             `json:"team"`
	Guild_id                             *string                           `json:"guild_id,omitempty"`
	Guild                                *Guild                            `json:"guild,omitempty"`
	Primary_sku_id                       *string                           `json:"primary_sku_id,omitempty"`
	Slug                                 *string                           `json:"slug,omitempty"`
	Cover_image                          *string                           `json:"cover_image,omitempty"`
	Flags                                *int                              `json:"flags,omitempty"`
	Flags_new                            *string                           `json:"flags_new,omitempty"`
	Approximate_guild_count              *int                              `json:"approximate_guild_count,omitempty"`
	Approximate_user_install_count       *int                              `json:"approximate_user_install_count,omitempty"`
	Approximate_user_authorization_count *int                              `json:"approximate_user_authorization_count,omitempty"`
	Redirect_uris                        *[]string                         `json:"redirect_uris,omitempty"`
	Interactions_endpoint_url            *string                           `json:"interactions_endpoint_url,omitempty"`
	Role_connections_verification_url    *string                           `json:"role_connections_verification_url,omitempty"`
	Event_webhook_url                    *string                           `json:"event_webhook_url,omitempty"`
	Event_webhooks_status                *int                              `json:"event_webhooks_status,omitempty"`
	Event_webhooks_types                 *[]string                         `json:"event_webhooks_types,omitempty"`
	Tags                                 *[]string                         `json:"tags,omitempty"`
	Install_params                       *InstallParams                    `json:"install_params,omitempty"`
	Integration_types_config             *map[string]IntegrationTypeConfig `json:"integration_types_config,omitempty"`
	Custom_install_url                   *string                           `json:"custom_install_url,omitempty"`
}

type IntegrationTypeConfig struct {
	Oauth2_install_params *InstallParams `json:"oauth2_install_params,omitempty"`
}

type InstallParams struct {
	Scopes      []string `json:"scopes"`
	Permissions string   `json:"permissions"`
}

type ActivityInstance struct {
	Application_id string           `json:"application_id"`
	Instance_id    string           `json:"instance_id"`
	Launch_id      string           `json:"launch_id"`
	Location       ActivityLocation `json:"location"`
	Users          []string         `json:"users"`
}

type ActivityLocation struct {
	Id         string  `json:"id"`
	Kind       string  `json:"kind"`
	Channel_id string  `json:"channel_id"`
	Guild_id   *string `json:"guild_id,omitempty"`
}

type ApplicationRoleConnectionMetadata struct {
	Type                  string             `json:"type"`
	Key                   string             `json:"key"`
	Name                  string             `json:"name"`
	Name_Locations        *map[string]string `json:"name_locations,omitempty"`
	Description           *string            `json:"description,omitempty"`
	Description_Locations *map[string]string `json:"description_locations,omitempty"`
}

type ApplicationIdentity struct {
	Provider_type           string  `json:"provider_type"`
	Provider_id             *string `json:"provider_id,omitempty"`
	Provider_issued_user_id string  `json:"provider_issued_user_id"`
}

type ApplicationIdentityProfile struct {
	Username *string      `json:"username,omitempty"`
	Metadata *any         `json:"metadata,omitempty"`
	Data     *ProfileData `json:"data,omitempty"`
}

type ProfileData struct {
	Primary *PrimaryProfileData `json:"primary,omitempty"`
	Dynamic *[]DynamicField     `json:"dynamic,omitempty"`
}

type PrimaryProfileData struct {
	Season                          *string `json:"season,omitempty"`
	Rank_Name                       *string `json:"rank_name,omitempty"`
	Rank_Image                      *string `json:"rank_image,omitempty"`
	Highest_Rank                    *string `json:"highest_rank,omitempty"`
	Highest_Rank_Image              *string `json:"highest_rank_image,omitempty"`
	Featured_Played_Character       *string `json:"featured_played_character,omitempty"`
	Featured_Played_Character_Image *string `json:"featured_played_character_image,omitempty"`
	Playtime_Hours                  *string `json:"playtime_hours,omitempty"`
	Total_Wins                      *int    `json:"total_wins,omitempty"`
	Current_period_wins             *int    `json:"current_period_wins,omitempty"`
	Total_games                     *int    `json:"total_games,omitempty"`
	Current_period_games            *int    `json:"current_period_games,omitempty"`
	Total_kills                     *int    `json:"total_kills,omitempty"`
	Current_period_kills            *int    `json:"current_period_kills,omitempty"`
	Total_assists                   *int    `json:"total_assists,omitempty"`
	Current_period_assists          *int    `json:"current_period_assists,omitempty"`
	Total_deaths                    *int    `json:"total_deaths,omitempty"`
	Current_period_deaths           *int    `json:"current_period_deaths,omitempty"`
}

type DynamicField struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value *any   `json:"value,omitempty"`
}

type DynamicStringField struct {
	Type  int     `json:"type"`
	Name  string  `json:"name"`
	Value *string `json:"value,omitempty"`
}

type DynamicNumberField struct {
	Type  int      `json:"type"`
	Name  string   `json:"name"`
	Value *float64 `json:"value,omitempty"`
}

type DynamicMediaField struct {
	Type  int               `json:"type"`
	Name  string            `json:"name"`
	Value *ApplicationMedia `json:"value,omitempty"`
}

type ApplicationMedia struct {
	Url *string `json:"url,omitempty"`
}

type Team struct {
	Icon          *string      `json:"icon,omitempty"`
	Id            string       `json:"id"`
	Members       []TeamMember `json:"members"`
	Name          string       `json:"name"`
	Owner_user_id string       `json:"owner_user_id"`
}

type TeamMember struct {
	Membership_state int     `json:"membership_state"`
	Team_id          string  `json:"team_id"`
	User             *User   `json:"user,omitempty"`
	Role             *string `json:"role,omitempty"`
}
