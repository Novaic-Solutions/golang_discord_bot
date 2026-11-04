package data

type Interaction struct {
	Id                               *string         `json:"id,omitempty"`
	Application_id                   *string         `json:"application_id,omitempty"`
	Type                             int             `json:"type,omitempty"`
	Data                             any             `json:"data,omitempty"`
	Guild                            *PartialGuild   `json:"guild,omitempty"`
	Guild_id                         *string         `json:"guild_id,omitempty"`
	Channel                          *PartialChannel `json:"channel,omitempty"`
	Channel_id                       *string         `json:"channel_id,omitempty"`
	Member                           *GuildMember    `json:"member,omitempty"`
	User                             *User           `json:"user,omitempty"`
	Token                            *string         `json:"token,omitempty"`
	Version                          *int            `json:"version,omitempty"`
	Message                          *Message        `json:"message,omitempty"`
	App_permission                   *string         `json:"app_permission,omitempty"`
	Locale                           *string         `json:"locale,omitempty"`
	Guild_locale                     *string         `json:"guild_locale,omitempty"`
	Entitlements                     *[]Entitlement  `json:"entitlements,omitempty"`
	Authorization_integration_owners any             `json:"authorization_integration_owners,omitempty"`
	Context                          int             `json:"context,omitempty"`
	Attachment_size_limit            *int            `json:"attachment_size_limit,omitempty"`
}

type ApplicationCommand struct {
	Id        *string                               `json:"id,omitempty"`
	Name      *string                               `json:"name,omitempty"`
	Type      int                                   `json:"type,omitempty"`
	Resolved  ResolvedData                          `json:"resolved,omitempty"`
	Options   []ApplicationCommandInteractionOption `json:"options,omitempty"`
	Guild_id  *string                               `json:"guild_id,omitempty"`
	Target_id *string                               `json:"target_id,omitempty"`
}

type ResolvedData struct {
	Users       map[string]*User           `json:"users,omitempty"`
	Members     map[string]*GuildMember    `json:"members,omitempty"`
	Roles       map[string]*Role           `json:"roles,omitempty"`
	Channels    map[string]*PartialChannel `json:"channels,omitempty"`
	Messages    map[string]*Message        `json:"messages,omitempty"`
	Attachments map[string]*Attachment     `json:"attachments,omitempty"`
}

type ApplicationCommandInteractionOption struct {
	Name    *string                               `json:"name,omitempty"`
	Type    int                                   `json:"type,omitempty"`
	Value   any                                   `json:"value,omitempty"`
	Options []ApplicationCommandInteractionOption `json:"options,omitempty"`
	Focused *bool                                 `json:"focused,omitempty"`
}

type InteractionResponse struct {
	Type int `json:"type,omitempty"`
	Data any `json:"data,omitempty"`
}

type MessageCallback struct {
	Tts              *bool            `json:"tts,omitempty"`
	Content          *string          `json:"content,omitempty"`
	Embeds           *[]Embed         `json:"embeds,omitempty"`
	Allowed_mentions *AllowedMentions `json:"allowed_mentions,omitempty"`
	Flags            *int             `json:"flags,omitempty"`
	Components       *[]any           `json:"components,omitempty"`
	Attachments      *[]Attachment    `json:"attachments,omitempty"`
	Poll             *PollRequest     `json:"poll,omitempty"`
}

type AutocompleteCallback struct {
	Choices []AutocompleteChoice `json:"choices,omitempty"`
}

type AutocompleteChoice struct {
	Name  *string `json:"name,omitempty"`
	Value any     `json:"value,omitempty"`
}

type ModalCallback struct {
	Custom_id  *string `json:"custom_id,omitempty"`
	Title      *string `json:"title,omitempty"`
	Components *[]any  `json:"components,omitempty"`
}

type ModalSubmit struct {
	Custom_id  *string       `json:"custom_id,omitempty"`
	Components *[]any        `json:"components,omitempty"`
	Resolved   *ResolvedData `json:"resolved,omitempty"`
}

type InteractionCallback struct {
	Id                         *string `json:"id,omitempty"`
	Type                       int     `json:"type,omitempty"`
	Activity_instance_id       *string `json:"activity_instance_id,omitempty"`
	Response_message_id        *string `json:"response_message_id,omitempty"`
	Response_message_loading   *bool   `json:"response_message_loading,omitempty"`
	Response_message_ephemeral *bool   `json:"response_message_ephemeral,omitempty"`
}

type InteractionCallbackResource struct {
	Type              int                      `json:"type,omitempty"`
	Activity_instance ActivityInstanceResource `json:"activity_instance,omitempty"`
	Message           *Message                 `json:"message,omitempty"`
}

type ActivityInstanceResource struct {
	Id *string `json:"id,omitempty"`
}

type MessageComponent struct {
	Custom_id      *string       `json:"custom_id,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Values         []*string     `json:"values,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
}

type MessageInteraction struct {
	Id     *string      `json:"id,omitempty"`
	Type   int          `json:"type,omitempty"`
	Name   *string      `json:"name,omitempty"`
	User   *User        `json:"user,omitempty"`
	Member *GuildMember `json:"member,omitempty"`
}
