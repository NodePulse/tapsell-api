package main

import (
	"fmt"
	"log"
	"os"

	"github.com/NodePulse/tapsell-api/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	fmt.Println(os.Args)
	if len(os.Args) < 2 {
		log.Fatal("Usage: migrate <up | down>")
	}

	cfg := config.MustLoad()

	m, err := migrate.New(
		"file://migrations", cfg.DbUrl)
	if err != nil {
		log.Fatalf("migrate.New: %v", err)
	}

	switch os.Args[1] {
	case "up":
		if err := m.Up(); err != nil {
			log.Fatalf("migrate up: %v", err)
		}
	case "down":
		if err := m.Down(); err != nil {
			log.Fatalf("migrate down: %v", err)
		}
	default:
		log.Fatal("Unknown command")
	}
}
