package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type IndexHandler struct{}

func NewIndexHandler() *IndexHandler {
	return &IndexHandler{}
}

func (h *IndexHandler) ServeHTTP(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Обработка Excel XML файлов",
	})
}
