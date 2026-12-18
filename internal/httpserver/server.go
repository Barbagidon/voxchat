package httpserver

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/Barbagidon/voxchat/internal/chat"
)

type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
	hub        *chat.Hub
	wg         sync.WaitGroup
}

func New(hub *chat.Hub) *Server {
	router := http.NewServeMux()

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	server := &Server{
		httpServer: httpServer,
		mux:        router,
		hub:        hub,
	}

	server.registerRoutes()
	return server
}

func (s *Server) Start() error {
	err := s.httpServer.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	s.hub.Close()

	done := make(chan struct{})

	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return err

	case <-ctx.Done():
		return ctx.Err()
	}

}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /health", health)
	s.mux.HandleFunc("GET /ws", s.handleChat)
}
