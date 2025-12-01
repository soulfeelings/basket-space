package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"basket-space/internal/bot"
	"basket-space/internal/handlers"
	"basket-space/internal/services"
	"basket-space/internal/storage"
	"github.com/gin-gonic/gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := storage.NewDB("data/basket.db")
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := storage.RunMigrations(db); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	userService := services.NewUserService(db)
	taskService := services.NewTaskService(db)

	startBot(ctx, userService, taskService)

	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authenticated := r.Group("/", userResolverMiddleware(userService))

	userHandler := handlers.NewUserHandler(userService)
	taskHandler := handlers.NewTaskHandler(taskService)

	userHandler.RegisterRoutes(authenticated)
	taskHandler.RegisterRoutes(authenticated)

	srv := &http.Server{
		Addr:    ":" + getEnv("PORT", "8080"),
		Handler: r,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func startBot(ctx context.Context, userService *services.UserService, taskService *services.TaskService) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Println("TELEGRAM_BOT_TOKEN not set; bot will not start")
		return
	}

	b, err := bot.New(token, userService, taskService)
	if err != nil {
		log.Printf("failed to start bot: %v", err)
		return
	}

	go func() {
		if err := b.Run(ctx); err != nil && err != context.Canceled {
			log.Printf("bot stopped: %v", err)
		}
	}()
}

func userResolverMiddleware(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tgIDStr := c.GetHeader("X-Telegram-ID")
		if tgIDStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing X-Telegram-ID header"})
			return
		}

		tgID, err := strconv.ParseInt(tgIDStr, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid X-Telegram-ID header"})
			return
		}

		username := c.GetHeader("X-Telegram-Username")
		firstName := c.GetHeader("X-Telegram-First-Name")
		lastName := c.GetHeader("X-Telegram-Last-Name")

		user, err := userService.FindOrCreateByTelegram(tgID, username, firstName, lastName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Set(handlers.UserContextKey, user)
		c.Next()
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
