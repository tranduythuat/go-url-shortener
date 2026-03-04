package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tranduythuat/go-url-shortener/internal/modules/url/service"
)

type URLHandler struct {
	service *service.URLService
}

func NewURLHandler(service *service.URLService) *URLHandler {
	return &URLHandler{
		service: service,
	}
}

func (h *URLHandler) Shorten(c *gin.Context) {
	fmt.Println("Shorten handler layer reached")
	var req ShortenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	code, err := h.service.Shorten(req.URL)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to create short url"})
		return
	}

	c.JSON(200, gin.H{
		"short_url": "http://localhost:8080/" + code,
	})
}

func (h *URLHandler) Redirect(c *gin.Context) {
	code := c.Param("code")
	originalURL, err := h.service.Redirect(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}
	c.Redirect(http.StatusFound, originalURL)
}

func (h *URLHandler) Test(c *gin.Context) {
	fmt.Println("Handler layer reached")

	result := h.service.TestService()

	c.JSON(http.StatusOK, gin.H{
		"message": result,
	})
}
