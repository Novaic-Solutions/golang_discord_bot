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

	serverManager := server.NewManager(ctx, &wg)

	wg.Go(func() {
		serverManager.ServerManager()
	})

	wg.Wait()

	fmt.Println("Server manager has exited.")
}