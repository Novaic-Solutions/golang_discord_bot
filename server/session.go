package server

import (
	"sync"
	"time"

	"errors"

	"github.com/gorilla/websocket"
	"github.com/Novaic-Solutions/golang_discord_module/events"
)


var ErrWSAlreadyOpen = errors.New("web socket already opened")

var ErrWSNotFound = errors.New("no websocket connection exists")

var ErrWSShardBounds = errors.New("ShardID must be less than ShardCount")


type Session struct {
	sync.RWMutex

	Token string

	ShouldReconnectOnError bool

	Identify events.SendIdentify

	status int32

	LastHeartbeatInterval time.Time
	NextHeartbeatInterval time.Time

	Dialer *websocket.Dialer
	Conn   *websocket.Conn

	LoggerChannel 

	Sequence *int
	ResumeGatewayUrl string
	Gateway string
	SessionID string
	socketMutex sync.Mutex
}

//-----------------------------------------------------------------------------
//      Create a websocket connection to Discord
//      See: https://discord.com/developers/docs/topics/gateway#connecting
//-----------------------------------------------------------------------------
func (s *Session) OpenWS() error {

}