package main

import (
	"log"
	"net/http"
	"sockets/internal/routes"
)

func main() {

	//Start the server on port 8080
	log.Println("Starting server on port 8080")

	//Get the configured router
	mux := routes.Routes()

	//Listen fot incoming requests
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("error starting the server", err)
	}

}
