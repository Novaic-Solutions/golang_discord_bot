package rest

import (
	"encoding/json"
	"github.com/Novaic-Solutions/golang_discord_module/data"
)

// Represents a channel message JSON that can be sent to the Discord API
type RestChannelMessage struct {
	Content string `json:"content"`
	Nonce   string `json:"nonce"`
	Tts     bool   `json:"tts"`
	Embeds  []data.Embed `json:"embeds"`
	Allowed_mentions data.AllowedMentions `json:"allowed_mentions"`
	Components []data.Component `json:"components"`
	Sticker_ids []string `json:"sticker_ids"`
	Files []data.File `json:"files"`
	Payload_json *string `json:"payload_json"`
	Attachments 
}

type RestComponentMessage struct {
	
}

func CreateMessage()