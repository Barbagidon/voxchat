package httpserver

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Barbagidon/voxchat/internal/chat"
	"github.com/Barbagidon/voxchat/internal/protocol"
	"github.com/coder/websocket"
)

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	s.wg.Add(1)
	defer s.wg.Done()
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

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer conn.CloseNow()

		for msg := range client.Messages() {
			writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Write(writeCtx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}
		}

		_ = conn.Close(websocket.StatusGoingAway, "server shutting down")
	}()

	for {
		_, data, err := conn.Read(ctx)

		if err != nil {
			return
		}

		msg, err := protocol.DecodeChat(data)

		if err != nil {
			writeError(ctx, conn, err.Error())
			continue
		}

		out, err := protocol.Encode(protocol.TypeChat, msg)

		if err != nil {
			log.Printf("ws: encode chat: %v", err)
			continue
		}
		s.hub.Broadcast(out)
	}
}

func writeError(ctx context.Context, conn *websocket.Conn, message string) {
	out, err := protocol.Encode(protocol.TypeError, protocol.ErrorPayload{Message: message})

	if err != nil {
		log.Printf("ws: encode alert: %v", err)
		return
	}

	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := conn.Write(writeCtx, websocket.MessageText, out); err != nil {
		log.Printf("ws: write alert: %v", err)
		return
	}
}
