package server

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mrDen4/YP-go-final/pkg/api"
	"github.com/mrDen4/YP-go-final/pkg/db"
)

type Server struct {
	logger *log.Logger
	http   *http.Server
}

func New(logger *log.Logger) *Server {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}
	logger.Printf("Database initialized: %s", dbFile)

	r := chi.NewRouter()
	webDir := "./web"
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	api.Init(r)

	fileServer := http.FileServer(http.Dir(webDir))
	r.Handle("/*", fileServer)

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		logger: logger,
		http:   httpServer,
	}
}

func (s *Server) Start() error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	s.logger.Printf("Server is starting on :%s\n", port)

	if err := s.http.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
