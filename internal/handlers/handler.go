package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Handler struct {
	r       *mux.Router
	clients (map[*websocket.Conn]bool)
}

func NewHandler(r *mux.Router, clients map[*websocket.Conn]bool) *Handler {
	return &Handler{
		clients: make(map[*websocket.Conn]bool),
		r:       r,
	}

}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *Handler) WsHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Info("upgrader.Upgrade(w,r, nil)")
	}
	defer ws.Close()
	h.clients[ws] = true
	slog.Info("new clients connected")
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			slog.Info("ws.ReadMessage()")
			delete(h.clients, ws)
			break

		}
		for client := range h.clients {
			if client != ws {
				err := client.WriteMessage(websocket.TextMessage, msg)
				if err != nil {
					slog.Info("client.WriteMessage")
				}
			}
		}
	}
}
