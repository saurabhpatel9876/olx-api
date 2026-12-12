package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Env         string
	DatabaseUrl string
}

func MustLoad() Config {
	godotenv.Load()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .evn")
	}

	port := os.Getenv("PORT")
	if port == "" {
		panic("port is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("Env is required")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		panic("DatabaseUrl is required")
	}
	return Config{
		Port:        port,
		Env:         env,
		DatabaseUrl: dbUrl,
	}
}
