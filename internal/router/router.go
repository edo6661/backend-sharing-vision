package router

import (
	"net/http"

	"github.com/edo6661/backend-sharing-vision/internal/config"
	"github.com/edo6661/backend-sharing-vision/internal/handler"
	"github.com/edo6661/backend-sharing-vision/internal/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(cfg *config.Config, db *gorm.DB, postHandler *handler.PostHandler) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	engine.RedirectTrailingSlash = false

	var allowedOrigins []string
	if cfg != nil {
		allowedOrigins = cfg.AllowedOrigins()
	}
	engine.Use(middleware.CORS(allowedOrigins))

	engine.GET("/health", func(c *gin.Context) {
		dbStatus := "disconnected"
		if db != nil {
			if sqlDB, sqlErr := db.DB(); sqlErr == nil && sqlDB.Ping() == nil {
				dbStatus = "connected"
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"service":  "post-article-api",
			"database": dbStatus,
		})
	})

	articles := engine.Group("/article")
	{
		articles.POST("/", postHandler.Create)
		articles.POST("", postHandler.Create)
		articles.GET("/:id/:offset", postHandler.List)
		articles.GET("/:id", postHandler.GetByID)
		articles.PUT("/:id", postHandler.Update)
		articles.PATCH("/:id", postHandler.Update)
		articles.POST("/:id", postHandler.Update)
		articles.DELETE("/:id", postHandler.Delete)
	}

	return engine
}
