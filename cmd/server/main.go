package main

import (
	"github.com/gin-gonic/gin"
	"github.com/tranduythuat/go-url-shortener/internal/app"
	"github.com/tranduythuat/go-url-shortener/internal/infrastructure/db"
	redisInfra "github.com/tranduythuat/go-url-shortener/internal/infrastructure/redis"
)

func main() {

	db := db.InitDB()
	rdb := redisInfra.InitRedis()
	r := gin.Default()

	app.RegisterModules(r, db, rdb)

	r.Run(":8080")
}
