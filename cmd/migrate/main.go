package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"go-archeticture/internal/config"
	"go-archeticture/internal/infrastructure/migrations"
)

func main() {
	_ = godotenv.Load()

	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "configs/local.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatal(err)
	}

	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "migrations"
	}
	if err := migrations.Run(cfg.Postgres.DSN, dir); err != nil {
		log.Fatal(err)
	}
	log.Println("migrations applied")
}
