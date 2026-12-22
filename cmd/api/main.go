package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/NodePulse/tapsell-api/internal/config"
	"github.com/NodePulse/tapsell-api/internal/db"
	"github.com/NodePulse/tapsell-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DbUrl)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}
	fmt.Println("Database connected!")

	lh := handlers.NewListingHandler(db)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("Server is Listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
