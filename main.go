package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/shegai01/tls/internal/handlers"
)

func main() {
	r := mux.NewRouter()
	lients := make(map[*websocket.Conn]bool)
	hand := handlers.NewHandler(r, lients)
	r.HandleFunc("/ws", hand.WsHandler)
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
		println(errors.New("fatal"))
	}
}
