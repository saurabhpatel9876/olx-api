// package config

// import (
// 	"log"
// 	"os"

// 	"github.com/joho/godotenv"
// )

// type Config struct {
// 	Port        string
// 	Env         string
// 	DatabaseUrl string
// }

// func MustLoad() Config {
// 	godotenv.Load()

// 	err := godotenv.Load()
// 	if err != nil {
// 		log.Fatal("error loading .evn")
// 	}

// 	port := os.Getenv("PORT")
// 	if port == "" {
// 		panic("port is required")
// 	}

// 	env := os.Getenv("ENV")
// 	if env == "" {
// 		panic("Env is required")
// 	}

// 	dbUrl := os.Getenv("DATABASE_URL")
// 	if dbUrl == "" {
// 		panic("DatabaseUrl is required")
// 	}
// 	return Config{
// 		Port:        port,
// 		Env:         env,
// 		DatabaseUrl: dbUrl,
// 	}
// }

package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	Env                 string
	DatabaseUrl         string
	JwtKey              string
	StorageAccountID    string
	StorageAccessKey    string
	StorageAccessSecret string
	StorageBucket       string
}

func MustLoad() Config {
	// Load .env if available (mainly for local development).
	// On Render, environment variables are provided directly.
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		log.Fatal("ENV is required")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("DATABASE_URL is required")
	}

	jwtKey := os.Getenv("JWT_KEY")
	if jwtKey == "" {
		log.Fatal("jwtkey is required")
	}

	storageAccountID := os.Getenv("STORAGE_ACCOUNT_ID")
	if storageAccountID == "" {
		log.Fatal("STORAGE_ACCOUNT_ID is required")
	}

	storageAccessKey := os.Getenv("STORAGE_ACCESSKEY")
	if storageAccessKey == "" {
		log.Fatal("STORAGE_ACCESSKEY is required")
	}

	storageAccessSecret := os.Getenv("STORAGE_ACCESS_SECRET")
	if storageAccessSecret == "" {
		log.Fatal("STORAGE_ACCESS_SECRET is required")
	}

	bucket := os.Getenv("BUCKET")
	if bucket == "" {
		log.Fatal("bucket is required")
	}

	return Config{
		Port:                port,
		Env:                 env,
		DatabaseUrl:         dbUrl,
		JwtKey:              jwtKey,
		StorageAccountID:    storageAccountID,
		StorageAccessKey:    storageAccessKey,
		StorageAccessSecret: storageAccessSecret,
		StorageBucket:       bucket,
	}
}
