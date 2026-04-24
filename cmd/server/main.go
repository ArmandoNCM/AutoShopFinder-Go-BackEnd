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

	shopRepo := repository.NewShopRepository(database)
	shopSvc := service.NewShopSearchService(shopRepo)
	autoShops := handler.NewAutoShopsHandler(shopSvc)

	userRepo := repository.NewUserRepository()
	brandRepo := repository.NewBrandRepository()
	vehRepo := repository.NewVehicleRepository()
	towRepo := repository.NewTowRepository()

	authSvc := service.NewAuthService(database, userRepo, cfg)
	userSvc := service.NewUserService(database, userRepo, cfg)
	vehSvc := service.NewVehicleService(database, vehRepo, brandRepo)
	towSvc := service.NewTowService(database, towRepo, vehRepo, userRepo)
	hookSvc := service.NewHookTowService(database, towRepo)

	deps := httpserver.Deps{
		Config:    cfg,
		AutoShops: autoShops,
		Auth:      handler.NewAuthHandler(authSvc),
		Users:     handler.NewUsersHandler(userSvc),
		Vehicles:  handler.NewVehiclesHandler(vehSvc),
		Brands:    handler.NewBrandsHandler(database, brandRepo),
		Tow:       handler.NewTowRequestsHandler(towSvc),
		HookTow:   handler.NewHookTowHandler(hookSvc),
	}

	if cfg.JWTSecret == "" {
		log.Print("warning: JWT_SECRET is empty; user auth routes will fail token issuance/validation")
	}

	router := httpserver.NewRouter(deps)

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Server listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
