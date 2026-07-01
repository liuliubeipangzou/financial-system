package main

import (
	"context"
	"log"

	"financial-system/backend/internal/api/router"
	"financial-system/backend/internal/config"
	"financial-system/backend/internal/repository"
	"financial-system/backend/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := repository.OpenMySQL(cfg.DatabaseDSN(), cfg.DBLogLevel)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	if cfg.AutoMigrate {
		if err := repository.AutoMigrateAndSeed(context.Background(), db, cfg); err != nil {
			log.Fatalf("migrate and seed: %v", err)
		}
	} else {
		log.Print("skip auto migrate and seed because AUTO_MIGRATE=false")
	}

	redisClient := repository.OpenRedis(cfg.RedisAddr, cfg.RedisUsername, cfg.RedisPassword, cfg.RedisDB)
	repos := repository.NewStore(db)
	services := service.NewContainer(cfg, repos, redisClient)

	r := router.New(cfg, services)
	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("start http server: %v", err)
	}
}
