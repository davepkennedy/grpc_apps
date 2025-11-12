package main

import (
	"context"
	// "os"
	"os/signal"
	"syscall"
	"davepkennedy.github.io/bookstore/internal/server"
)

const port = 50051

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	
	srv := server.New()
	err := srv.ListenAndServe(ctx, "0.0.0.0", port)
	
	if err != nil {
		panic(err)
	}
}