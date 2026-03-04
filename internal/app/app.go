package app

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url"
	"gorm.io/gorm"
)

func RegisterModules(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	url.RegisterRoutes(r, db, rdb)
}
