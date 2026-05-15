package main

import (
	"go-url-shortener/config"
	"go-url-shortener/internal/delivery/http"
	"go-url-shortener/internal/entity"
	"go-url-shortener/internal/repository"
	"go-url-shortener/internal/service"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// 1. Init database & config
	cfg := config.SetupDatabase()

	// 2. auto migration (opsional, mirip php artisan migrate)
	err := cfg.DB.AutoMigrate(&entity.URL{})
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	// 3. dependency injection (wiring)
	repo := repository.NewURLRepository(cfg.DB, cfg.Redis)
	svc := service.NewURLService(repo)
	handler := http.NewURLHandler(svc)

	// 4. Setup Fiber
	app := fiber.New()
	app.Use(logger.New()) // biar ada log request di terminal

	// 5. routing 
	app.Post("/api/shorten", handler.CreateShortURL)
	app.Get("/:shortCode", handler.Redirect)

	// 6. start server
	log.Fatal(app.Listen(":8080"))
}
