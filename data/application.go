package data


type Application struct {
	id int64 `json:"id"`
	name string `json:"name"`
	icon *string `json:"icon"`
	description string `json:"description"`
	rpc_origins *[]string `json:"rpc_origins,omitempty"`
	bot_public bool `json:"bot_public"`
	bot_require_code_grant bool `json:"bot_require_code_grant"`
	terms_of_service_url *string `json:"terms_of_service_url,omitempty"`
	privacy_policy_url *string `json:"privacy_policy_url,omitempty"`
	owner *User `json:"owner,omitempty"`
	verify_key *string `json:"verify_key,omitempty"`
	team *Team `json:"team"`
	guild_id *int64 `json:"guild_id,omitempty"`
	guild *Guild `json:"guild,omitempty"`
	primary_sku_id *int64 `json:"primary_sku_id,omitempty"`
	slug *string `json:"slug,omitempty"`
	cover_image *string `json:"cover_image,omitempty"`
	flags *int `json:"flags,omitempty"`
	flags_new *int `json:"flags_new,omitempty"`
	approximate_guild_count *int `json:"approximate_guild_count,omitempty"`
	approximate_user_install_count *int `json:"approximate_user_install_count,omitempty"`
	approximate_user_authorization_count *int `json:"approximate_user_authorization_count,omitempty"`
	redirect_uris *[]string `json:"redirect_uris,omitempty"`
	interactions_endpoint_url *string `json:"interactions_endpoint_url,omitempty"`
	role_connections_verification_url *string `json:"role_connections_verification_url,omitempty"`
	event_webhook_url *string `json:"event_webhook_url,omitempty"`
	event_webhooks_status *int `json:"event_webhooks_status,omitempty"`
	event_webhooks_types *[]string `json:"event_webhooks_types,omitempty"`
	tags *[]string `json:"tags,omitempty"`
	install_params *InstallParams `json:"install_params,omitempty"`
	integration_types_config *map[string]IntegrationTypeConfig `json:"integration_types_config,omitempty"`
	custom_install_url *string `json:"custom_install_url,omitempty"`
}

type IntegrationTypeConfig struct {
	oauth2_install_params *InstallParams `json:"oauth2_install_params,omitempty"`
}

type InstallParams struct {
	scopes []string `json:"scopes"`
	permissions string `json:"permissions"`
}

