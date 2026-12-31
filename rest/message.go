package rest

import (
	"encoding/json"
	"github.com/Novaic-Solutions/golang_discord_module/data"
)

//----------------------------------------------------------------------------------------------
//				Channel message
//----------------------------------------------------------------------------------------------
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
	Attachments []data.AttachmentRequest `json:"attachments"`
	Flags int `json:"flags"`
	Enforce_nonce bool `json:"enforce_nonce"`
	Poll data.Poll `json:"poll"`
	Shared_Client_Theme data.SharedClientTheme `json:"shared_client_theme"`
}

// function for creating a new RestChannelMessage object

type RestComponentMessage struct {
	
}

func CreateMessage()