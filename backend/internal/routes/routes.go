package routes

import (
	"ishadam-admin/internal/config"
	"ishadam-admin/internal/handler"
	"ishadam-admin/internal/middleware"
	"ishadam-admin/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Register mounts all admin routes under the configured custom AdminPath.
func Register(r *gin.Engine, cfg *config.Config, db *gorm.DB) {
	r.Use(middleware.SecurityHeaders())

	adminRepo := repository.NewAdminRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	prodRepo := repository.NewProductRepository(db)
	svcRepo := repository.NewServiceRepository(db)
	settingsRepo := repository.NewSettingsRepository(db)
	crystalRepo := repository.NewCrystalRepository(db)

	limiter := middleware.NewBruteForceLimiter(5, 15*time.Minute)
	captcha := middleware.NewCaptchaStore()

	authH := handler.NewAuthHandler(cfg, adminRepo, limiter, captcha)
	dashH := handler.NewDashboardHandler(cfg.AdminPath, catRepo, prodRepo, svcRepo)
	catH := handler.NewCategoryHandler(cfg.AdminPath, catRepo)
	prodH := handler.NewProductHandler(cfg.AdminPath, prodRepo, catRepo)
	svcH := handler.NewServiceHandler(cfg.AdminPath, svcRepo, catRepo)
	settingsH := handler.NewSettingsHandler(cfg.AdminPath, settingsRepo)
	crystalH := handler.NewCrystalHandler(cfg.AdminPath, crystalRepo)

	// Public REST API
	api := r.Group("/api/v1")
	{
		api.GET("/settings", settingsH.PublicGet)
	}

	public := r.Group(cfg.AdminPath)
	{
		public.GET("/login", authH.LoginPage)
		public.POST("/login", authH.LoginSubmit)
		public.POST("/logout", authH.Logout)
		public.GET("/captcha/new", authH.CaptchaRefresh)
		public.GET("/captcha/:id", authH.CaptchaImage)
	}

	admin := r.Group(cfg.AdminPath)
	admin.Use(middleware.RequireAuth(cfg.AdminPath, cfg.SessionSecret))
	{
		admin.GET("", dashH.Index)
		admin.GET("/", dashH.Index)
		admin.GET("/daily-quote", dashH.DailyQuote)

		admin.GET("/password", authH.ChangePasswordPage)
		admin.POST("/password", authH.ChangePasswordSubmit)

		admin.GET("/categories", catH.List)
		admin.POST("/categories", catH.Create)
		admin.POST("/categories/:id/update", catH.Update)
		admin.POST("/categories/:id/delete", catH.Delete)

		admin.GET("/products", prodH.List)
		admin.POST("/products", prodH.Create)
		admin.POST("/products/:id/update", prodH.Update)
		admin.POST("/products/:id/delete", prodH.Delete)

		admin.GET("/services", svcH.List)
		admin.POST("/services", svcH.Create)
		admin.POST("/services/:id/update", svcH.Update)
		admin.POST("/services/:id/delete", svcH.Delete)

		admin.GET("/settings", settingsH.Page)
		admin.POST("/settings", settingsH.Update)

		admin.GET("/crystals", crystalH.List)
		admin.POST("/crystals", crystalH.Create)
		admin.POST("/crystals/:id/update", crystalH.Update)
		admin.POST("/crystals/:id/delete", crystalH.Delete)
	}
}
