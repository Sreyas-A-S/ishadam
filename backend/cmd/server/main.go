package main

import (
	"ishadam-admin/internal/config"
	"ishadam-admin/internal/database"
	"ishadam-admin/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	r := gin.Default()
	if err := r.SetTrustedProxies([]string{"127.0.0.1"}); err != nil {
		log.Fatalf("set trusted proxies: %v", err)
	}
	r.LoadHTMLFiles(
		"web/templates/layouts/header.html",
		"web/templates/layouts/footer.html",
		"web/templates/login.html",
		"web/templates/dashboard.html",
		"web/templates/categories.html",
		"web/templates/products.html",
		"web/templates/services.html",
		"web/templates/password.html",
		"web/templates/settings.html",
		"web/templates/crystals.html",
	)

	routes.Register(r, cfg, db)

	log.Printf("Ishadam Admin running on :%s%s", cfg.Port, cfg.AdminPath)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
