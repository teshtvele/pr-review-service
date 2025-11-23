package main

import (
	"log"
	"math/rand"
	"pr-review-service/internal/database"
	"pr-review-service/internal/handlers"
	"pr-review-service/internal/repository"
	"pr-review-service/internal/service"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	// Инициализация логгера
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer logger.Sync()

	// Инициализация базы данных
	db, err := database.NewDB()
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Выполнение миграций
	if err := db.RunMigrations(); err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Инициализация repository, service и handlers
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	handler := handlers.NewHandler(svc, logger)

	// Настройка маршрутизатора
	router := setupRouter(handler)

	// Запуск сервера
	logger.Info("Starting server on port 8080")
	if err := router.Run(":8080"); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

func setupRouter(h *handlers.Handler) *gin.Engine {
	router := gin.Default()

	// Добавление CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Маршруты для команд
	router.POST("/team/add", h.CreateTeam)
	router.GET("/team/get", h.GetTeam)

	// Маршруты для пользователей
	router.POST("/users/setIsActive", h.SetUserActive)
	router.GET("/users/getReview", h.GetUserReviews)

	// Маршруты для Pull Request
	router.POST("/pullRequest/create", h.CreatePullRequest)
	router.POST("/pullRequest/merge", h.MergePullRequest)
	router.POST("/pullRequest/reassign", h.ReassignReviewer)

	// Проверка здоровья сервиса
	router.GET("/health", h.HealthCheck)

	// Эндпойнт статистики (дополнительная функция)
	router.GET("/statistics", h.GetStatistics)

	return router
}
