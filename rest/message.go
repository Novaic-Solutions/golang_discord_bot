package rest

import (
	"encoding/json"
	"github.com/Novaic-Solutions/golang_discord_module/data"
)

type RestChannelMessage struct {
	Content string `json:"content"`
	Nonce   string `json:"nonce"`
	Tts     bool   `json:"tts"`
	Embeds  []data.Embed `json:"embeds"`
	Allowed_mentions interface{} `json:"allowed_mentions"`
	Components []interface{} `json:"components"`
}

type RestComponentMessage struct {
	
}

func CreateMessage()