package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // allow all origins
	// this needs to be limited in production
}

// opens ws://localhost:8080/ws

//You can use a Go channel to queue incoming messages.
// Each connected client runs in its own goroutine, and the broadcast loop reads from the channel and writes to all clients.

// Instead of map[*websocket.Conn]bool, we’ll track a little client struct:
type Client struct {
	conn *websocket.Conn
	name string
}

// pass message into a struct
type Incoming struct {
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
	Text string `json:"text,omitempty"`
}

// Hub manages all connections and broadcasting
type Hub struct {
	clients   map[*websocket.Conn]*Client // keep track of all connected clients
	broadcast chan []byte
	mu        sync.Mutex
}

func newHub() *Hub {
	return &Hub{
		clients:   make(map[*websocket.Conn]*Client),
		broadcast: make(chan []byte),
	}
}

func (h *Hub) run() {
	fmt.Println("hub running!")
	for {
		msg := <-h.broadcast
		h.mu.Lock()
		for client := range h.clients {
			err := client.WriteMessage(websocket.TextMessage, msg)
			if err != nil {
				client.Close()
				delete(h.clients, client)
			}
		}
		h.mu.Unlock()
	}
}

func (h *Hub) addClient(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[conn] = &Client{
		conn: conn,
		name: "Anonymous", // default name until client sets one
	}
}

func (h *Hub) removeClient(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, conn)
	conn.Close()
}

// //echo
func wsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Upgrade the HTTP connection to a websocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer conn.Close()

	// 2. Listen for messages from the client
	for {
		messageType, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			break
		}
		log.Printf("got message: %s", msg)

		// 3. Echo the message back to the client
		if err := conn.WriteMessage(messageType, msg); err != nil {
			log.Println("write error:", err)
			break
		}
	}
}

func serveWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	hub.addClient(conn)

	go func() {
		defer hub.removeClient(conn)

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				hub.removeClient(conn)
				break
			}

			var incoming Incoming
			if err := json.Unmarshal(msg, &incoming); err != nil {
				log.Println("Invalid message:", err)
				continue
			}

			switch incoming.Type {
			case "setName":
				hub.mu.Lock()
				if client, ok := hub.clients[conn]; ok {
					client.name = incoming.Name
				}
				hub.mu.Unlock()

			case "message":
				hub.mu.Lock()
				client := hub.clients[conn]
				hub.mu.Unlock()

				formatted := fmt.Sprintf("%s: %s", client.name, incoming.Text)
				fmt.Println(formatted)
				hub.broadcast <- []byte(formatted)
			}
		}
	}()
}

func main() {
	http.HandleFunc("/ws", wsHandler)

	hub := newHub()
	go hub.run()

	http.HandleFunc("/bc", func(w http.ResponseWriter, r *http.Request) {
		serveWS(hub, w, r)
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
