package main

import (
	"log"
	"net/http"
)

// serveWs обрабатывает запросы на пути "/ws".
func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{hub: hub, conn: conn, send: make(chan []byte, 256)}
	client.hub.register <- client

	// Запускаем чтение и запись в отдельных горутинах
	go client.writePump()
	go client.readPump()
}
