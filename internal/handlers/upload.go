package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"excel-processor/internal/models"
	"excel-processor/internal/processor"
	"excel-processor/internal/storage"

	"github.com/gin-gonic/gin"
)

const maxUploadSize = 50 << 20 // 50 MB

var allowedExtensions = map[string]bool{
	".xls": true,
}

type UploadHandler struct {
	processor *processor.ExcelProcessor
	storage   *storage.ResultStorage
}

func NewUploadHandler(p *processor.ExcelProcessor, s *storage.ResultStorage) *UploadHandler {
	return &UploadHandler{
		processor: p,
		storage:   s,
	}
}

func (h *UploadHandler) ServeHTTP(c *gin.Context) {
	// Получаем файл
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Error:   "Файл не найден",
		})
		return
	}

	// Проверяем размер
	if file.Size > maxUploadSize {
		c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Error:   "Файл слишком большой (макс. 50MB)",
		})
		return
	}

	// Проверяем расширение
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Error:   "Разрешены только .xls файлы",
		})
		return
	}

	// Сохраняем временный файл
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Error:   "Ошибка открытия файла",
		})
		return
	}
	defer src.Close()

	tempFile, err := os.CreateTemp("./uploads", fmt.Sprintf("upload-*%s", ext))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Error:   "Ошибка сохранения файла",
		})
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = io.Copy(tempFile, src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Error:   "Ошибка сохранения файла",
		})
		return
	}

	// Обрабатываем файл
	result, err := h.processor.Process(tempFile.Name(), file.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Сохраняем результат для скачивания
	taskID := h.storage.Save(result.ExcelData, result.Filename)

	// Добавляем task_id в ответ
	response := result.Response
	response.TaskID = taskID

	c.JSON(http.StatusOK, response)
}
