package main

import (
	"log"

	"github.com/sba/rendez-vous-api/internal/config"
	"github.com/sba/rendez-vous-api/internal/database"
	"github.com/sba/rendez-vous-api/internal/seeds"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config:", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("database:", err)
	}

	log.Printf("seeding database (env=%s) ...", cfg.AppEnv)
	seeds.RunSeeds(db, cfg.AppEnv)
	log.Println("seeding complete")
}
