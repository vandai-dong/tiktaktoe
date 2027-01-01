package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vandai-dong/tiktaktoe/internal/httpapi"
	"github.com/vandai-dong/tiktaktoe/internal/memory"
	"github.com/vandai-dong/tiktaktoe/internal/service"
)

func main() {
	c, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	listener, err := net.Listen("tcp", c.addr)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Printf("Listening on %s", listener.Addr())
	if err := serve(ctx, listener, c); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, listener net.Listener, c config) error {
	store := memory.NewWithCapacity(c.ttl, c.maxGames)
	server := &http.Server{
		Handler:           httpapi.New(service.New(store)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ticker.C:
			store.Sweep()
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			return server.Shutdown(shutdown)
		}
	}
}
