package main

import (
	// "github.com/Novaic-Solutions/golang_discord_module/data"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	//"github.com/Novaic-Solutions/golang_discord_module/data"
	"github.com/Novaic-Solutions/golang_discord_module/events"

	//"math/rand/v2"
	"github.com/gorilla/websocket"

	// "net/url"
	// "os"
	// "os/signal"
	"time"
)




func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	writeMutex := new(sync.Mutex)

	wg.Go(func() {
		ServerManager(ctx, stop, &wg, writeMutex)
	})

	wg.Wait()

	fmt.Println("Server manager has exited.")

}