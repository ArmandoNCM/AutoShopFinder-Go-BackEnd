package main

import (
	"fmt"
	"log"
	"net/http"

	"autoshopfinder/golandbackend/internal/config"
	"autoshopfinder/golandbackend/internal/db"
	"autoshopfinder/golandbackend/internal/handler"
	"autoshopfinder/golandbackend/internal/httpserver"
	"autoshopfinder/golandbackend/internal/repository"
	"autoshopfinder/golandbackend/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	database, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer database.Close()

	repo := repository.NewShopRepository(database)
	svc := service.NewShopSearchService(repo)
	autoShops := handler.NewAutoShopsHandler(svc)
	router := httpserver.NewRouter(autoShops)

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Server listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
