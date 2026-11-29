package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"github.com/Novaic-Solutions/golang_discord_module/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup

	LoggerChan := make(chan server.LoggerEvent, 100)
	HandlerChan := make(chan server.HandlerEvent, 100)
	SessionChan := make(chan interface{}, 1)

	newSession := server.Session{
		Token: "",
		ShouldReconnectOnError: true,
		LoggerChannel: LoggerChan,
		HandlerChannel: HandlerChan,
		SessionChannel: SessionChan,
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