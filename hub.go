package main

// Hub поддерживает активные клиенты и рассылает сообщения клиентам.
type Hub struct {
	// Зарегистрированные клиенты.
	clients map[*Client]bool

	// Входящие сообщения от клиентов.
	broadcast chan []byte

	// Запросы на регистрацию от клиентов.
	register chan *Client

	// Запросы на отключение от клиентов.
	unregister chan *Client
}

func newHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}
