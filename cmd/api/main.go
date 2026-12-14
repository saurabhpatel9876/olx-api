package main

import (
	"fmt"
	"log"
	"log/slog"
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

	//we will set here slog from DELETE func
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo, //if slog.LevelDebug start from debug to error but if we put info then it will ignore debug
		//level always default set on info not debug
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
	// we set here slog default here in main()

	fmt.Println("database connected....")
	fmt.Println("olx-api server statting....")

	lh := handlers.NewListingHandler(db, logger)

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
