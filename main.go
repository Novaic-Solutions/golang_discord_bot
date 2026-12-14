package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"github.com/Novaic-Solutions/golang_discord_module/server"
	//"github.com/Novaic-Solutions/golang_discord_module/events"
	"github.com/gorilla/websocket"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup

	LoggerChan := make(chan server.LoggerEvent, 100)
	//HandlerChan := make(chan events.GatewayEvent, 100)
	SendChannel := make(chan server.SendEvent, 100)

	newSession := server.Session{
		Token: "",
		ShouldReconnectOnError: true,
		LoggerChannel: LoggerChan,
		//HandlerChannel: HandlerChan,
		SendChannel: SendChannel,
		Dialer: websocket.DefaultDialer,
		RestClient: &http.Client{Timeout: (20 * time.Second)},
		RateLimitRetry: true,
		MaxRestRetries: 3,
		UserAgent: "DiscordBot (https://github.com/Novaic-Solutions/golang_discord_module, v0.1)",
		LastHeartbeatAck: time.Now().UTC(),
		WGroup: &wg,
		SeshContext: ctx,
	}

	Logger := server.NewLogger(ctx, LoggerChan)

	wg.Go(func() {
		Logger.StartLogging()
	})

	err := newSession.OpenWS()
	if err != nil {
		fmt.Printf("Error opening websocket: %v\n", err)
	}
	

	wg.Wait()

	fmt.Println("Server manager has exited.")
}