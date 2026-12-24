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
	"github.com/saurabhpatel9876/olx-api/internal/middleware"
)

func main() {

	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect %v", err)
	}

	//we will set here slog from DELETE func
	loggerHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo, //if slog.LevelDebug start from debug to error but if we put info then it will ignore debug
		//level always default set on info not debug
	})
	logger := slog.New(loggerHandler)
	slog.SetDefault(logger)
	// we set here slog default here in main()

	fmt.Println("database connected....")
	fmt.Println("olx-api server statting....")

	lh := handlers.NewListingHandler(db, logger)
	ah := handlers.NewAuthHandler(db, logger, cfg)
	requireAuth := middleware.RequireAuth(logger, cfg.JwtKey)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.Handle("DELETE /listings/{id}", requireAuth(http.HandlerFunc(lh.Delete)))
	mux.Handle("POST /listings", requireAuth(http.HandlerFunc(lh.Create)))
	mux.HandleFunc("POST /signup", ah.Signup)
	mux.HandleFunc("POST /signin", ah.Signin)

	handler := middleware.RequestId(mux)
	//now This means every request passing through this server will pass through Request ID middleware before reaching the router.

	serv := http.Server{
		// Addr:         ":" + os.Getenv("PORT"),
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	fmt.Println("Server running on port:", os.Getenv("PORT"))
	if err := serv.ListenAndServe(); err != nil {
		log.Fatalf("server failed:%v", err)
	}
}
