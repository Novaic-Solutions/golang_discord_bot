package data

type ActionRow struct {
	Type       int   `json:"type,omitempty"`
	Id         *int  `json:"id,omitempty"`
	Components []any `json:"components,omitempty"`
}

type ActionRowButton struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Style     *int    `json:"style,omitempty"`
	Label     *string `json:"label,omitempty"`
	Disabled  *bool   `json:"disabled,omitempty"`
	Url       *string `json:"url,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Emoji     *Emoji  `json:"emoji,omitempty"`
}

type Button struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Style     *int    `json:"style,omitempty"`
	Label     *string `json:"label,omitempty"`
	Emoji     *Emoji  `json:"emoji,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Sku_id    *string `json:"sku_id,omitempty"`
	Url       *string `json:"url,omitempty"`
	Disabled  *bool   `json:"disabled,omitempty"`
}

type StringSelect struct {
	Type        int                  `json:"type,omitempty"`
	Id          *int                 `json:"id,omitempty"`
	Custom_id   *string              `json:"custom_id,omitempty"`
	Options     []StringSelectOption `json:"options,omitempty"`
	Placeholder *string              `json:"placeholder,omitempty"`
	Min_values  *int                 `json:"min_values,omitempty"`
	Max_values  *int                 `json:"max_values,omitempty"`
	Required    *bool                `json:"required,omitempty"`
	Disabled    *bool                `json:"disabled,omitempty"`
}

type StringSelectOption struct {
	Label       *string `json:"label,omitempty"`
	Value       *string `json:"value,omitempty"`
	Description *string `json:"description,omitempty"`
	Emoji       *Emoji  `json:"emoji,omitempty"`
	Default     *bool   `json:"default,omitempty"`
}

type StringSelectInteractionResponse struct {
	Type           int      `json:"type,omitempty"`
	Component_type *int     `json:"component_type,omitempty"`
	Id             *int     `json:"id,omitempty"`
	Custom_id      *string  `json:"custom_id,omitempty"`
	Values         []string `json:"values,omitempty"`
}

type TextInput struct {
	Type        int     `json:"type,omitempty"`
	Id          *int    `json:"id,omitempty"`
	Custom_id   *string `json:"custom_id,omitempty"`
	Style       *int    `json:"style,omitempty"`
	Min_length  *int    `json:"min_length,omitempty"`
	Max_length  *int    `json:"max_length,omitempty"`
	Required    *bool   `json:"required,omitempty"`
	Value       *string `json:"value,omitempty"`
	Placeholder *string `json:"placeholder,omitempty"`
}

type TextInputInteractionResponse struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Value     *string `json:"value,omitempty"`
}

type UserSelect struct {
	Type           int             `json:"type,omitempty"`
	Id             *int            `json:"id,omitempty"`
	Custom_id      *string         `json:"custom_id,omitempty"`
	Placeholder    *string         `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values     *int            `json:"min_values,omitempty"`
	Max_values     *int            `json:"max_values,omitempty"`
	Required       *bool           `json:"required,omitempty"`
	Disabled       *bool           `json:"disabled,omitempty"`
}

type DefaultValue struct {
	Id   *string `json:"id,omitempty"`
	Type *string `json:"type,omitempty"`
}

type UserSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}

type RoleSelect struct {
	Type           int             `json:"type,omitempty"`
	Id             *int            `json:"id,omitempty"`
	Custom_id      *string         `json:"custom_id,omitempty"`
	Placeholder    *string         `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values     *int            `json:"min_values,omitempty"`
	Max_values     *int            `json:"max_values,omitempty"`
	Required       *bool           `json:"required,omitempty"`
	Disabled       *bool           `json:"disabled,omitempty"`
}

type RoleSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}

type MentionableSelect struct {
	Type           int             `json:"type,omitempty"`
	Id             *int            `json:"id,omitempty"`
	Custom_id      *string         `json:"custom_id,omitempty"`
	Placeholder    *string         `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values     *int            `json:"min_values,omitempty"`
	Max_values     *int            `json:"max_values,omitempty"`
	Required       *bool           `json:"required,omitempty"`
	Disabled       *bool           `json:"disabled,omitempty"`
}

type MentionableSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}

type ChannelSelect struct {
	Type           int             `json:"type,omitempty"`
	Id             *int            `json:"id,omitempty"`
	Custom_id      *string         `json:"custom_id,omitempty"`
	Placeholder    *string         `json:"placeholder,omitempty"`
	Default_Values []*DefaultValue `json:"default_values,omitempty"`
	Min_values     *int            `json:"min_values,omitempty"`
	Max_values     *int            `json:"max_values,omitempty"`
	Required       *bool           `json:"required,omitempty"`
	Disabled       *bool           `json:"disabled,omitempty"`
}

type ChannelSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}

type Section struct {
	Type       int    `json:"type,omitempty"`
	Id         *int   `json:"id,omitempty"`
	Components []*any `json:"components,omitempty"`
	Accessory  *any   `json:"accessory,omitempty"`
}

// ChildComponent of a Section
type TextDisplay struct {
	Type    int     `json:"type,omitempty"`
	Id      *int    `json:"id,omitempty"`
	Content *string `json:"content,omitempty"`
}

type TestDisplayInteractionResponse struct {
	Type int  `json:"type,omitempty"`
	Id   *int `json:"id,omitempty"`
}

// Section Accessory Components
type Thumbnail struct {
	Type        int                `json:"type,omitempty"`
	Id          *int               `json:"id,omitempty"`
	Media       *UnfurledMediaItem `json:"media,omitempty"`
	Description *string            `json:"description,omitempty"`
	Spoiler     *bool              `json:"spoiler,omitempty"`
}

type UnfurledMediaItem struct {
	Url                 *string `json:"url,omitempty"`
	Proxy_url           *string `json:"proxy_url,omitempty"`
	Height              *int    `json:"height,omitempty"`
	Width               *int    `json:"width,omitempty"`
	Placeholder         *string `json:"placeholder,omitempty"`
	Placeholder_version *int    `json:"placeholder_version,omitempty"`
	Content_type        *string `json:"content_type,omitempty"`
	Flags               *int    `json:"flags,omitempty"`
	Attachment_id       *string `json:"attachment_id,omitempty"`
}

type MediaGallery struct {
	Type  int                 `json:"type,omitempty"`
	Id    *int                `json:"id,omitempty"`
	Items []*MediaGalleryItem `json:"items,omitempty"`
}

type MediaGalleryItem struct {
	Media       *UnfurledMediaItem `json:"media,omitempty"`
	Description *string            `json:"description,omitempty"`
	Spoiler     *bool              `json:"spoiler,omitempty"`
}

type File struct {
	Type    int                `json:"type,omitempty"`
	Id      *int               `json:"id,omitempty"`
	File    *UnfurledMediaItem `json:"file,omitempty"`
	Spoiler *bool              `json:"spoiler,omitempty"`
	Name    *string            `json:"name,omitempty"`
	Size    *int               `json:"size,omitempty"`
}

type Separator struct {
	Type    int   `json:"type,omitempty"`
	Id      *int  `json:"id,omitempty"`
	Divider *bool `json:"divider,omitempty"`
	Spacing *int  `json:"spacing,omitempty"`
}

type Container struct {
	Type         int    `json:"type,omitempty"`
	Id           *int   `json:"id,omitempty"`
	Components   []*any `json:"components,omitempty"`
	Accent_color *int   `json:"accent_color,omitempty"`
	Spoiler      *bool  `json:"spoiler,omitempty"`
}

type Label struct {
	Type        int     `json:"type,omitempty"`
	Id          *int    `json:"id,omitempty"`
	Label       *string `json:"label,omitempty"`
	Description *string `json:"description,omitempty"`
	Component   *any    `json:"component,omitempty"`
}

type LabelInteractionResponse struct {
	Type      int  `json:"type,omitempty"`
	Id        *int `json:"id,omitempty"`
	Component *any `json:"component,omitempty"`
}

type FileUpload struct {
	Type       int       `json:"type,omitempty"`
	Id         *int      `json:"id,omitempty"`
	Custom_id  *string   `json:"custom_id,omitempty"`
	Min_values *int      `json:"min_values,omitempty"`
	Max_values *int      `json:"max_values,omitempty"`
	Required   *bool     `json:"required,omitempty"`
	File_types *[]string `json:"file_types,omitempty"`
}

type FileUploadInteractionResponse struct {
	Type      int       `json:"type,omitempty"`
	Id        *int      `json:"id,omitempty"`
	Custom_id *string   `json:"custom_id,omitempty"`
	Values    *[]string `json:"values,omitempty"`
}

type RadioGroup struct {
	Type      int                 `json:"type,omitempty"`
	Id        *int                `json:"id,omitempty"`
	Custom_id *string             `json:"custom_id,omitempty"`
	Required  *bool               `json:"required,omitempty"`
	Options   *[]RadioGroupOption `json:"options,omitempty"`
}

type RadioGroupOption struct {
	Value       *string `json:"value,omitempty"`
	Label       *string `json:"label,omitempty"`
	Description *string `json:"description,omitempty"`
	Default     *bool   `json:"default,omitempty"`
}

type RadioGroupInteractionResponse struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Value     *string `json:"value,omitempty"`
}

type CheckboxGroup struct {
	Type       int                    `json:"type,omitempty"`
	Id         *int                   `json:"id,omitempty"`
	Custom_id  *string                `json:"custom_id,omitempty"`
	Options    *[]CheckboxGroupOption `json:"options,omitempty"`
	Min_values *int                   `json:"min_values,omitempty"`
	Max_values *int                   `json:"max_values,omitempty"`
	Required   *bool                  `json:"required,omitempty"`
}

type CheckboxGroupOption struct {
	Value       *string `json:"value,omitempty"`
	Label       *string `json:"label,omitempty"`
	Description *string `json:"description,omitempty"`
	Default     *bool   `json:"default,omitempty"`
}

type CheckboxGroupInteractionResponse struct {
	Type      int       `json:"type,omitempty"`
	Id        *int      `json:"id,omitempty"`
	Custom_id *string   `json:"custom_id,omitempty"`
	Values    *[]string `json:"values,omitempty"`
}

type Checkbox struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Default   *bool   `json:"default,omitempty"`
}

type CheckboxInteractionResponse struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Value     *bool   `json:"value,omitempty"`
}
