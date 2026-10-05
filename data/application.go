package data


type Application struct {
	Id int64 `json:"id"`
	Name string `json:"name"`
	Icon *string `json:"icon"`
	Description string `json:"description"`
	Rpc_origins *[]string `json:"rpc_origins,omitempty"`
	Bot_public bool `json:"bot_public"`
	Bot_require_code_grant bool `json:"bot_require_code_grant"`
	Terms_of_service_url *string `json:"terms_of_service_url,omitempty"`
	Privacy_policy_url *string `json:"privacy_policy_url,omitempty"`
	Owner *User `json:"owner,omitempty"`
	Verify_key *string `json:"verify_key,omitempty"`
	Team *Team `json:"team"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	Guild *Guild `json:"guild,omitempty"`
	Primary_sku_id *int64 `json:"primary_sku_id,omitempty"`
	Slug *string `json:"slug,omitempty"`
	Cover_image *string `json:"cover_image,omitempty"`
	Flags *int `json:"flags,omitempty"`
	Flags_new *int `json:"flags_new,omitempty"`
	Approximate_guild_count *int `json:"approximate_guild_count,omitempty"`
	Approximate_user_install_count *int `json:"approximate_user_install_count,omitempty"`
	Approximate_user_authorization_count *int `json:"approximate_user_authorization_count,omitempty"`
	Redirect_uris *[]string `json:"redirect_uris,omitempty"`
	Interactions_endpoint_url *string `json:"interactions_endpoint_url,omitempty"`
	Role_connections_verification_url *string `json:"role_connections_verification_url,omitempty"`
	Event_webhook_url *string `json:"event_webhook_url,omitempty"`
	Event_webhooks_status *int `json:"event_webhooks_status,omitempty"`
	Event_webhooks_types *[]string `json:"event_webhooks_types,omitempty"`
	Tags *[]string `json:"tags,omitempty"`
	Install_params *InstallParams `json:"install_params,omitempty"`
	Integration_types_config *map[string]IntegrationTypeConfig `json:"integration_types_config,omitempty"`
	Custom_install_url *string `json:"custom_install_url,omitempty"`
}

type IntegrationTypeConfig struct {
	Oauth2_install_params *InstallParams `json:"oauth2_install_params,omitempty"`
}

type InstallParams struct {
	Scopes []string `json:"scopes"`
	Permissions string `json:"permissions"`
}

type ActivityInstance struct {
	Application_id int64 `json:"application_id"`
	Instance_id int64 `json:"instance_id"`
	Launch_id int64 `json:"launch_id"`
	Location ActivityLocation `json:"location"`
	Users []int64 `json:"users"`
}

type ActivityLocation struct {
	Id int64 `json:"id"`
	Kind string `json:"kind"`
	Channel_id int64 `json:"channel_id"`
	Guild_id *int64 `json:"guild_id,omitempty"`
}

type ApplicationRoleConnectionMetadata struct {
	Type string `json:"type"`
	Key string `json:"key"`
	Name string `json:"name"`
	Name_Locations *map[string]string `json:"name_locations,omitempty"`
	Description *string `json:"description,omitempty"`
	Description_Locations *map[string]string `json:"description_locations,omitempty"`
}

type ApplicationIdentity struct {
	Provider_type string `json:"provider_type"`
	Provider_id *string `json:"provider_id,omitempty"`
	Provider_issued_user_id string `json:"provider_issued_user_id"`
}

type ApplicationIdentityProfile struct {
	Username *string `json:"username,omitempty"`
	Metadata *any `json:"metadata,omitempty"`
	Data *ProfileData `json:"data,omitempty"`
}

type ProfileData struct {
	Primary *PrimaryProfileData `json:"primary,omitempty"`
	Dynamic *[]DynamicField `json:"dynamic,omitempty"`
}

