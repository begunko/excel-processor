package handlers

import (
	"fmt"
	"net/http"
	"time"

	"excel-processor/internal/models"
	"excel-processor/internal/storage"

	"github.com/gin-gonic/gin"
)

type DownloadHandler struct {
	storage *storage.ResultStorage
}

func NewDownloadHandler(s *storage.ResultStorage) *DownloadHandler {
	return &DownloadHandler{
		storage: s,
	}
}

func (h *DownloadHandler) ServeHTTP(c *gin.Context) {
	taskID := c.Param("taskID")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Error:   "ID задачи не указан",
		})
		return
	}

	result, ok := h.storage.Get(taskID)
	if !ok {
		c.JSON(http.StatusNotFound, models.Response{
			Success: false,
			Error:   "Данные не найдены или устарели",
		})
		return
	}

	filename := fmt.Sprintf("result_%s.xlsx", time.Now().Format("20060102_150405"))

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", result.Data.Bytes())
}
