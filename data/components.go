package data

type ActionRow struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Components []any `json:"components,omitempty"`
}

type ActionRowButton struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Style *int `json:"style,omitempty"`
	Label *string `json:"label,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
	Url *string `json:"url,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Emoji *Emoji `json:"emoji,omitempty"`
}

type Button struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Style *int `json:"style,omitempty"`
	Label *string `json:"label,omitempty"`
	Emoji *Emoji `json:"emoji,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Sku_id *int64 `json:"sku_id,omitempty"`
	Url *string `json:"url,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

type StringSelect struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Options []StringSelectOption `json:"options,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Min_values *int `json:"min_values,omitempty"`
	Max_values *int `json:"max_values,omitempty"`
	Required *bool `json:"required,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

type StringSelectOption struct {
	Label *string `json:"label,omitempty"`
	Value *string `json:"value,omitempty"`
	Description *string `json:"description,omitempty"`
	Emoji *Emoji `json:"emoji,omitempty"`
	Default *bool `json:"default,omitempty"`
}

type StringSelectInteractionResponse struct {
	Type int `json:"type,omitempty"`
	Component_type *int `json:"component_type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Values []string `json:"values,omitempty"`
}

type TextInput struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Style *int `json:"style,omitempty"`
	Min_length *int `json:"min_length,omitempty"`
	Max_length *int `json:"max_length,omitempty"`
	Required *bool `json:"required,omitempty"`
	Value *string `json:"value,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
}

type TextInputInteractionResponse struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Value *string `json:"value,omitempty"`
}

type UserSelect struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values *int `json:"min_values,omitempty"`
	Max_values *int `json:"max_values,omitempty"`
	Required *bool `json:"required,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

type DefaultValue struct {
	Id *int64 `json:"id,omitempty"`
	Type *string `json:"type,omitempty"`
}

type UserSelectInteractionResponse struct {
	Type int `json:"type,omitempty"`
	Component_type *int `json:"component_type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Resolved *ResolvedData `json:"resolved,omitempty"`
	Values []int64 `json:"values,omitempty"`
}

type RoleSelect struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values *int `json:"min_values,omitempty"`
	Max_values *int `json:"max_values,omitempty"`
	Required *bool `json:"required,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

type RoleSelectInteractionResponse struct {
	Type int `json:"type,omitempty"`
	Component_type *int `json:"component_type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Resolved *ResolvedData `json:"resolved,omitempty"`
	Values []int64 `json:"values,omitempty"`
}

type MentionableSelect struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values *int `json:"min_values,omitempty"`
	Max_values *int `json:"max_values,omitempty"`
	Required *bool `json:"required,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

type MentionableSelectInteractionResponse struct {
	Type int `json:"type,omitempty"`
	Component_type *int `json:"component_type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Resolved *ResolvedData `json:"resolved,omitempty"`
	Values []int64 `json:"values,omitempty"`
}

type ChannelSelect struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values *int `json:"min_values,omitempty"`
	Max_values *int `json:"max_values,omitempty"`
	Required *bool `json:"required,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
}

type ChannelSelectInteractionResponse struct {
	Type int `json:"type,omitempty"`
	Component_type *int `json:"component_type,omitempty"`
	Id *int `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Resolved *ResolvedData `json:"resolved,omitempty"`
	Values []int64 `json:"values,omitempty"`
}

type Section struct {
	Type int `json:"type,omitempty"`
	Id *int `json:"id,omitempty"`
	Components []*ChildComponent `json:"components,omitempty"`
	Accessory *SectionAccessory `json:"accessory,omitempty"`
}