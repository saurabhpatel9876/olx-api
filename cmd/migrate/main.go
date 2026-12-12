package main

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/saurabhpatel9876/olx-api/internal/config"
)

// must replace github.com/golang-migrate/migrate/v4/source/file with this to which u copy
// from go migrate github github.com/golang-migrate/migrate/v4/source/github
func main() {

	//MIGRAGTION MEANS that jo database usko idhar use krna or apply krna
	//jo hamane migrations/creating_listing.sql wale ko idhar

	// fmt.Println(os.Args)
	if len(os.Args) < 2 {
		log.Fatal("usage: make migrate <up | down> ")
	}

	cfg := config.MustLoad()

	m, err := migrate.New(
		"file://migrations",
		cfg.DatabaseUrl)

	if err != nil {
		log.Fatalf("maigration.new %v", err)
	}
	switch os.Args[1] {
	case "up":
		// log.Println("up called.")
		if err := m.Up(); err != nil {
			log.Fatal(err)
		}
	case "down":
		// log.Print("down called.")
		if err := m.Down(); err != nil {
			log.Fatal(err)
		}
	case "force":
		if err := m.Force(-1); err != nil {
			log.Fatal(err)
		}

	default:
		log.Fatalf("unknown command: %s", os.Args[1])
	}

	fmt.Println("migration running")
}
