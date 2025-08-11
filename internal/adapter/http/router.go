package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	Version string
	Commit  string
}

func New(d RouterDeps) http.Handler {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())

	// health & info
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/readyz", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"version": d.Version,
			"commit":  d.Commit,
		})
	})

	// API v1
	v1 := router.Group("/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})

	}

	return router
}
