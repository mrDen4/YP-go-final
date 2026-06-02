package main

import (
	"log"
	"os"

	"github.com/mrDen4/YP-go-final/pkg/server"
)

func main() {
	logger := log.New(os.Stdout, "[server] ", log.LstdFlags)
	srv, closer := server.New(logger)

	defer closer()

	if err := srv.Start(); err != nil {
		logger.Fatalf("Server error: %v", err)
	}
}
