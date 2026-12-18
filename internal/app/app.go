package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Barbagidon/voxchat/internal/chat"
	"github.com/Barbagidon/voxchat/internal/httpserver"
)

type App struct {
	server *httpserver.Server
}

func New() *App {
	hub := chat.NewHub()
	return &App{server: httpserver.New(hub)}
}

func (a *App) Run() error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.Start()
	}()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	select {
	case err := <-errCh:
		return err
	case <-stopCtx.Done():
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return a.server.Shutdown(ctx)
}
