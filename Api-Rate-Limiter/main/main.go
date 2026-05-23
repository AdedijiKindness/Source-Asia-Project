package main

import (
	"sourceasiaproj/Api-Rate-Limiter/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	limiter := middleware.NewRateLimiter(5, time.Minute)

	ratelimit := router.Group("/rate")

	ratelimit.POST("/request", limiter.LimitMiddleWare())
	ratelimit.GET("/statistics/:userid", limiter.StatsMiddleware())

	router.Run("localhost:8000")
}
