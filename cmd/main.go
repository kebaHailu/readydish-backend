package main

import (
	"log"
	"readydish-backend/initiator"
)

func main() {
	app, err := initiator.New() 
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer app.Close()

	// Start the server
	addr := ":" + app.Config.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := app.Router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
