package httpserver

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Barbagidon/voxchat/internal/chat"
	"github.com/coder/websocket"
)

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("ws: accept: %v", err)
		return
	}
	defer conn.CloseNow()

	ctx := r.Context()
	client := chat.NewClient()
	s.hub.Join(client)
	defer s.hub.Leave(client)

	go func() {
		defer conn.CloseNow()

		for msg := range client.Messages() {
			writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Write(writeCtx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}
		}
	}()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		s.hub.Broadcast(data)
	}
}
