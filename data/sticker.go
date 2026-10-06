package data

type Sticker struct {
	Id int64 `json:"id"`
	Pack_id *int64 `json:"pack_id,omitempty"`
	Name string `json:"name"`
	Description *string `json:"description,omitempty"`
	Tags *string `json:"tags,omitempty"`
	Type *int `json:"type,omitempty"`
	Format_type *int `json:"format_type,omitempty"`
	Available *bool `json:"available,omitempty"`
	Guild_id *int64 `json:"guild_id,omitempty"`
	User *PartialUser `json:"user,omitempty"`
	Sort_value *int `json:"sort_value,omitempty"`
}

type StickerItem struct {
	Id int64 `json:"id"`
	Name string `json:"name"`
	Format_type *int `json:"format_type,omitempty"`
}

type StickerPack struct {
	Id int64 `json:"id"`
	Stickers []Sticker `json:"stickers"`
	Name string `json:"name"`
	Sku_id int64 `json:"sku_id"`
	Cover_sticker_id *int64 `json:"cover_sticker_id,omitempty"`
	Description *string `json:"description,omitempty"`
	Banner_asset_id *string `json:"banner_asset_id,omitempty"`
}