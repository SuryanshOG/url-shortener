package main

import (
	"github.com/gin-gonic/gin"
	"github.com/suryanshog/url-shortener/internal/analytics"
	"github.com/suryanshog/url-shortener/internal/api"
	"github.com/suryanshog/url-shortener/internal/storage"
)

func main() {
	store, err := storage.NewStorage("mongodb://localhost:27017", "localhost:6379", "shortener")
	if err != nil {
		panic(err)
	}
	analytics.StartWorker(store)
	h := &api.Handler{Store: store}
	r := gin.Default()
	r.POST("/shorten", h.ShortenURL)
	r.GET("/:shortCode", h.Redirect)
	r.GET("/stats/:shortCode", h.GetStats)
	r.Run(":8080")
}
