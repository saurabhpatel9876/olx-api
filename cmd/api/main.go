package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/saurabhpatel9876/olx-api/internal/config"
	"github.com/saurabhpatel9876/olx-api/internal/db"
	"github.com/saurabhpatel9876/olx-api/internal/handlers"
)

func main() {

	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect %v", err)
	}

	fmt.Println("database connected....")
	fmt.Println("olx-api server statting....")

	lh := handlers.NewListingHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)

	serv := http.Server{
		// Addr:         ":" + os.Getenv("PORT"),
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	fmt.Println("Server running on port:", os.Getenv("PORT"))
	if err := serv.ListenAndServe(); err != nil {
		log.Fatalf("server failed:%v", err)
	}
}
