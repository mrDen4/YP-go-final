package main

import (
	"log"
	"os"

	"github.com/mrDen4/YP-go-final/pkg/server"
)

func main() {
	logger := log.New(os.Stdout, "[server] ", log.LstdFlags)
	srv := server.New(logger)

	srv.Start()
}
