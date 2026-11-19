package httpserver

import (
	"log"
	"net/http"

	"github.com/coder/websocket"
)

func echo(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("ws: accept: %v", err)
		return
	}
	defer conn.CloseNow()

	ctx := r.Context()

	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}

		if err := conn.Write(ctx, typ, data); err != nil {
			return
		}
	}
}
