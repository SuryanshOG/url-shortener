package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/suryanshog/url-shortener/internal/storage"
)

type Handler struct {
	Store *storage.Storage
}

type ShortenRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (h *Handler) ShortenURL(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid URL"})
		return
	}

	baseURL := "http://localhost:8080"

	for i := 0; i < 3; i++ {
		code, err := gonanoid.New(8)
		if err != nil {
			continue
		}

		err = h.Store.SaveURL(c.Request.Context(), code, req.URL)
		if err == nil {
			c.JSON(http.StatusCreated, gin.H{
				"short_url":    baseURL + "/" + code,
				"short_code":   code,
				"original_url": req.URL,
			})
			return
		}
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"error": "failed to generate unique short code",
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("shortCode")
	originalURL, err := h.Store.GetURL(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}
	go h.RecordAnalytics(code, c.ClientIP(), c.Request.UserAgent())
	c.Redirect(http.StatusFound, originalURL)
}

func (h *Handler) RecordAnalytics(code, ip, ua string) {
	ctx := context.Background()
	event := code + "|" + ip + "|" + ua + "|" + time.Now().Format(time.RFC3339)
	h.Store.RedisClient.LPush(ctx, "analytics", event).Err()
	// log.Printf("Tracking clicks for %s from IP %s", code, ip)
}

func (h *Handler) GetStats(c *gin.Context) {
	code := c.Param("shortCode")
	stats, err := h.Store.GetURLStats(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot get stats"})
		return
	}
	c.JSON(http.StatusOK, stats)
}
