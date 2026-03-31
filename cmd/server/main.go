package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"excel-processor/internal/handlers"
	"excel-processor/internal/middleware"
	"excel-processor/internal/processor"
	"excel-processor/internal/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// Создаем необходимые директории
	os.MkdirAll("./uploads", 0755)
	os.MkdirAll("./web/templates", 0755)
	os.MkdirAll("./web/static/css", 0755)
	os.MkdirAll("./web/static/js", 0755) // Добавляем папку для JS

	// Инициализируем зависимости
	excelProcessor := processor.NewExcelProcessor()
	resultStorage := storage.NewResultStorage()

	// Инициализируем handlers
	indexHandler := handlers.NewIndexHandler()
	uploadHandler := handlers.NewUploadHandler(excelProcessor, resultStorage)
	downloadHandler := handlers.NewDownloadHandler(resultStorage)

	// Настройка Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Middleware
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RateLimit())

	// Статические файлы
	r.Static("/static", "./web/static")

	// Шаблоны
	r.LoadHTMLGlob("web/templates/*")

	// Маршруты
	r.GET("/", indexHandler.ServeHTTP)
	r.POST("/upload", uploadHandler.ServeHTTP)
	r.GET("/download/:taskID", downloadHandler.ServeHTTP)

	// Настройка HTTP сервера
	srv := &http.Server{
		Addr:         ":5000",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Запуск сервера в горутине
	go func() {
		log.Println("🚀 Сервер запущен на http://localhost:5000")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Ошибка запуска: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("🛑 Завершение работы сервера...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("❌ Ошибка при остановке:", err)
	}
	log.Println("✅ Сервер остановлен")
}
