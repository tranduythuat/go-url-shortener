package url

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url/handler"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url/repository"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url/service"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	repo := repository.NewURLRepository(db)
	svc := service.NewURLService(repo, rdb)
	h := handler.NewURLHandler(svc)

	api := r.Group("/api/v1")
	{
		api.GET("/test", h.Test)
		api.POST("/shorten", h.Shorten)
	}
	r.GET("/:code", h.Redirect)
}
