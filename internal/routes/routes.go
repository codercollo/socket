package routes

import (
	"net/http"
	"sockets/internal/handlers"
	"sockets/internal/websocket"
)

func Routes() http.Handler {
	//Create a servemux
	mux := http.NewServeMux()

	//serve static files
	fs := http.FileServer(http.Dir("./cmd/web/static"))
	mux.Handle("/static/", http.StripPrefix("/static", fs))

	//Page routes
	mux.HandleFunc("/", handlers.Home)

	//websocket route HTTP to WS connection
	mux.HandleFunc("/ws", websocket.HandleClients)

	return mux
}
