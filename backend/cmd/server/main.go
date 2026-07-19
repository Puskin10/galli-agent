package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Puskin10/Galli-Agent/backend/config"
	"github.com/Puskin10/Galli-Agent/backend/internal/api/router"
	"github.com/Puskin10/Galli-Agent/backend/internal/app"
)

func main() {
	cfg := config.Load()

	application := app.New(cfg)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port

	log.Printf("Server started on %s", addr)

	err := http.ListenAndServe(
		addr,
		router.New(application),
	)

	if err != nil {
		log.Fatal(err)
	}
}