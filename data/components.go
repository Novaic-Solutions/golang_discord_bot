package data

type Component interface {
	GetType() string
}

type CollapsibleComponent interface {
	Collapser() bool
}

//--------------------------------------------------------------------------------------------
//      Action Row
//--------------------------------------------------------------------------------------------
type ActionRow struct {
	Type       int   `json:"type,omitempty"`
	Id         *int  `json:"id,omitempty"`
	Components []any `json:"components,omitempty"`
}

func (a ActionRow) GetType() string {
	return "ActionRow"
}

func (a ActionRow) Collapser() bool {
	return true
}
//--------------------------------------------------------------------------------------------
//      Action Row Button
//--------------------------------------------------------------------------------------------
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

func (a ActionRowButton) GetType() string {
	return "ActionRowButton"
}

//--------------------------------------------------------------------------------------------
//      Button
//--------------------------------------------------------------------------------------------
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

func (b Button) GetType() string {
	return "Button"
}

//--------------------------------------------------------------------------------------------
//      String Select
//--------------------------------------------------------------------------------------------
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

func (s StringSelect) GetType() string {
	return "StringSelect"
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

//--------------------------------------------------------------------------------------------
//      Text Input
//--------------------------------------------------------------------------------------------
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

func (t TextInput) GetType() string {
	return "TextInput"
}

type TextInputInteractionResponse struct {
	Type      int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Custom_id *string `json:"custom_id,omitempty"`
	Value     *string `json:"value,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      User Select
//--------------------------------------------------------------------------------------------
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

func (u UserSelect) GetType() string {
	return "UserSelect"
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

//--------------------------------------------------------------------------------------------
//      Role Select
//--------------------------------------------------------------------------------------------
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

func (r RoleSelect) GetType() string {
	return "RoleSelect"
}

type RoleSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}


//--------------------------------------------------------------------------------------------
//      Mentionable Select
//--------------------------------------------------------------------------------------------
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

func (m MentionableSelect) GetType() string {
	return "MentionableSelect"
}

type MentionableSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      Channel Select
//--------------------------------------------------------------------------------------------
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

func (c ChannelSelect) GetType() string {
	return "ChannelSelect"
}

type ChannelSelectInteractionResponse struct {
	Type           int           `json:"type,omitempty"`
	Component_type *int          `json:"component_type,omitempty"`
	Id             *int          `json:"id,omitempty"`
	Custom_id      *string       `json:"custom_id,omitempty"`
	Resolved       *ResolvedData `json:"resolved,omitempty"`
	Values         []string      `json:"values,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      Section
//--------------------------------------------------------------------------------------------
type Section struct {
	Type       int    `json:"type,omitempty"`
	Id         *int   `json:"id,omitempty"`
	Components []*any `json:"components,omitempty"`
	Accessory  *any   `json:"accessory,omitempty"`
}

func (s Section) GetType() string {
	return "Section"
}

func (s Section) Collapser() bool {
	return true
}
//--------------------------------------------------------------------------------------------
//      Text Display
//--------------------------------------------------------------------------------------------
type TextDisplay struct {
	Type    int     `json:"type,omitempty"`
	Id      *int    `json:"id,omitempty"`
	Content *string `json:"content,omitempty"`
}

func (t TextDisplay) GetType() string {
	return "TextDisplay"
}

func (t TextDisplay) Collapser() bool {
	return true
}

type TestDisplayInteractionResponse struct {
	Type int  `json:"type,omitempty"`
	Id   *int `json:"id,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      Thumbnail
//--------------------------------------------------------------------------------------------
type Thumbnail struct {
	Type        int                `json:"type,omitempty"`
	Id          *int               `json:"id,omitempty"`
	Media       *UnfurledMediaItem `json:"media,omitempty"`
	Description *string            `json:"description,omitempty"`
	Spoiler     *bool              `json:"spoiler,omitempty"`
}

func (t Thumbnail) GetType() string {
	return "Thumbnail"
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

//--------------------------------------------------------------------------------------------
//      Media Gallery
//--------------------------------------------------------------------------------------------
type MediaGallery struct {
	Type  int                 `json:"type,omitempty"`
	Id    *int                `json:"id,omitempty"`
	Items []*MediaGalleryItem `json:"items,omitempty"`
}

func (m MediaGallery) GetType() string {
	return "MediaGallery"
}

func (m MediaGallery) Collapser() bool {
	return true
}

type MediaGalleryItem struct {
	Media       *UnfurledMediaItem `json:"media,omitempty"`
	Description *string            `json:"description,omitempty"`
	Spoiler     *bool              `json:"spoiler,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      File
//--------------------------------------------------------------------------------------------
type File struct {
	Type    int                `json:"type,omitempty"`
	Id      *int               `json:"id,omitempty"`
	File    *UnfurledMediaItem `json:"file,omitempty"`
	Spoiler *bool              `json:"spoiler,omitempty"`
	Name    *string            `json:"name,omitempty"`
	Size    *int               `json:"size,omitempty"`
}

func (f File) GetType() string {
	return "File"
}
func (f File) Collapser() bool {
	return true
}

//--------------------------------------------------------------------------------------------
//      Separator
//--------------------------------------------------------------------------------------------
type Separator struct {
	Type    int   `json:"type,omitempty"`
	Id      *int  `json:"id,omitempty"`
	Divider *bool `json:"divider,omitempty"`
	Spacing *int  `json:"spacing,omitempty"`
}

func (s Separator) GetType() string {
	return "Separator"
}

func (s Separator) Collapser() bool {
	return true
}
//--------------------------------------------------------------------------------------------
//      Container
//--------------------------------------------------------------------------------------------
type Container struct {
	Type         int    `json:"type,omitempty"`
	Id           *int   `json:"id,omitempty"`
	Components   []*any `json:"components,omitempty"`
	Accent_color *int   `json:"accent_color,omitempty"`
	Spoiler      *bool  `json:"spoiler,omitempty"`
}

func (c Container) GetType() string {
	return "Container"
}

//--------------------------------------------------------------------------------------------
//      Label
//--------------------------------------------------------------------------------------------
type Label struct {
	Type        int     `json:"type,omitempty"`
	Id          *int    `json:"id,omitempty"`
	Label       *string `json:"label,omitempty"`
	Description *string `json:"description,omitempty"`
	Component   *any    `json:"component,omitempty"`
}

func (l Label) GetType() string {
	return "Label"
}

type LabelInteractionResponse struct {
	Type      int  `json:"type,omitempty"`
	Id        *int `json:"id,omitempty"`
	Component *any `json:"component,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      File Upload
//--------------------------------------------------------------------------------------------
type FileUpload struct {
	Type       int       `json:"type,omitempty"`
	Id         *int      `json:"id,omitempty"`
	Custom_id  *string   `json:"custom_id,omitempty"`
	Min_values *int      `json:"min_values,omitempty"`
	Max_values *int      `json:"max_values,omitempty"`
	Required   *bool     `json:"required,omitempty"`
	File_types *[]string `json:"file_types,omitempty"`
}

func (f FileUpload) GetType() string {
	return "FileUpload"
}

type FileUploadInteractionResponse struct {
	Type      int       `json:"type,omitempty"`
	Id        *int      `json:"id,omitempty"`
	Custom_id *string   `json:"custom_id,omitempty"`
	Values    *[]string `json:"values,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      Radio Group
//--------------------------------------------------------------------------------------------
type RadioGroup struct {
	Type      int                 `json:"type,omitempty"`
	Id        *int                `json:"id,omitempty"`
	Custom_id *string             `json:"custom_id,omitempty"`
	Required  *bool               `json:"required,omitempty"`
	Options   *[]RadioGroupOption `json:"options,omitempty"`
}
func (r RadioGroup) GetType() string {
	return "RadioGroup"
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

//--------------------------------------------------------------------------------------------
//      Checkbox Group
//--------------------------------------------------------------------------------------------
type CheckboxGroup struct {
	Type       int                    `json:"type,omitempty"`
	Id         *int                   `json:"id,omitempty"`
	Custom_id  *string                `json:"custom_id,omitempty"`
	Options    *[]CheckboxGroupOption `json:"options,omitempty"`
	Min_values *int                   `json:"min_values,omitempty"`
	Max_values *int                   `json:"max_values,omitempty"`
	Required   *bool                  `json:"required,omitempty"`
}

func (c CheckboxGroup) GetType() string {
	return "CheckboxGroup"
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


//--------------------------------------------------------------------------------------------
//      Checkbox
//--------------------------------------------------------------------------------------------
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

func (c Checkbox) GetType() string {
	return "Checkbox"
}


//--------------------------------------------------------------------------------------------
//      Collapsible
//--------------------------------------------------------------------------------------------
type Collapsible struct {
	Type  	  int     `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Items     *[]CollapsibleItem `json:"items,omitempty"`
}

func (c Collapsible) GetType() string {
	return "Collapsible"
}

type CollapsibleItem struct {
	Label       *string `json:"label,omitempty"`
	Description *string `json:"description,omitempty"`
	Expanded    *bool   `json:"expanded,omitempty"`
	Components  []CollapsibleComponent `json:"components,omitempty"`
}

//--------------------------------------------------------------------------------------------
//      Overflow Menu
//--------------------------------------------------------------------------------------------
type OverflowMenu struct {
	Type int `json:"type,omitempty"`
	Id        *int    `json:"id,omitempty"`
	Groups []OverflowMenuGroup `json:"groups,omitempty"`
}

func (o OverflowMenu) GetType() string {
	return "OverflowMenu"
}

type OverflowMenuGroup struct {
	Label   string `json:"label,omitempty"`
	Components []MenuActionItem `json:"components,omitempty"`
}
//--------------------------------------------------------------------------------------------
//      Menu Action Item
//--------------------------------------------------------------------------------------------
type MenuActionItem struct {
	Type      	int `json:"type,omitempty"`
	Id        	int    `json:"id,omitempty"`
	Custom_id 	string `json:"custom_id,omitempty"`
	Label     	string `json:"label,omitempty"`
	Style     	int     `json:"style,omitempty"`
	Description string `json:"description,omitempty"`
	Url       	string `json:"url,omitempty"`
	Emoji     	PartialEmoji `json:"emoji,omitempty"`
	Disabled   	bool   `json:"disabled,omitempty"`
}

func (m MenuActionItem) GetType() string {
	return "MenuActionItem"
}

//--------------------------------------------------------------------------------------------
//      Color Picker
//--------------------------------------------------------------------------------------------
type ColorPicker struct {
	Type       int `json:"type,omitempty"`
	Id         int    `json:"id,omitempty"`
	Custom_id  string `json:"custom_id,omitempty"`
	Required   bool   `json:"required,omitempty"`
	Default    int     `json:"default,omitempty"`
}

func (c ColorPicker) GetType() string {
	return "ColorPicker"
}

type ColorPickerIteractionResponse struct {
	Type       int `json:"type,omitempty"`
	Id         int `json:"id,omitempty"`
	Custom_id  string `json:"custom_id,omitempty"`
	Value      string `json:"value,omitempty"`
}