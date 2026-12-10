package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/saurabhpatel9876/olx-api/internal/config"
)

func main() {

	cfg := config.MustLoad()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .evn")
	}
	fmt.Println("olx-api server statting....")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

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
