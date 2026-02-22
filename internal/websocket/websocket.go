package websocket

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// All active Websocket connections
var clients = make(map[*websocket.Conn]bool)

// Channel that queues messages to be broadcast
var broadcast = make(chan Message)

// Upgrader converts HTTP connection to WebSocket
// Allow all origins
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Message is the JSON structure sent between client and server
type Message struct {
	Message string `json:"message"`
}

// HandleClients upgrades the connection and listens for messages
func HandleClients(w http.ResponseWriter, r *http.Request) {
	//Start broadcaster once - handles sending to all clients
	go broadcastMessagesToClients()

	//Upgrade HTTP to Websocket
	websocket, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal("error upgrading GET request to a websovket ::", err)
	}
	defer websocket.Close()

	//Register new client
	clients[websocket] = true

	for {
		var message Message

		//Read incoming JSON message from this client
		err := websocket.ReadJSON(&message)
		if err != nil {
			//Client disconnected - remove from the map
			log.Printf("error occured while reading message : %v", err)
			delete(clients, websocket)
			break
		}
		//Push mesage into broadcast channel
		broadcast <- message
	}
}

// broadcastMessagesToClients sends every message to all connected clients
func broadcastMessagesToClients() {
	for {
		//Wait for a message on the channel
		message := <-broadcast

		for client := range clients {
			err := client.WriteJSON(message)
			if err != nil {
				//write failed - remove dead client
				log.Printf("error occured while writing message to client: %v", err)
				client.Close()
				delete(clients, client)
			}
		}
	}
}
