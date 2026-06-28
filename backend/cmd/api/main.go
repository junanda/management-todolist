// Command api is the entrypoint for the TaskFlow HTTP API server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	taskflowdb "github.com/squad2/taskflow/db"
	_ "github.com/squad2/taskflow/docs" // generated OpenAPI spec
	"github.com/squad2/taskflow/internal/config"
	"github.com/squad2/taskflow/internal/handler"
	mw "github.com/squad2/taskflow/internal/middleware"
	appjwt "github.com/squad2/taskflow/internal/pkg/jwt"
	"github.com/squad2/taskflow/internal/repository"
	"github.com/squad2/taskflow/internal/service"
)

// @title           TaskFlow API
// @version         1.0
// @description      To-Do List & Calendar API. Authenticate via /auth/login, then
// @description      send the access token as `Authorization: Bearer <token>`.
// @BasePath         /api/v1
// @securityDefinitions.apikey BearerAuth
// @in               header
// @name             Authorization
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Apply database migrations before serving traffic.
	if err := taskflowdb.RunMigrations(cfg.DatabaseURL); err != nil {
		return err
	}
	logger.Info("database migrations applied")

	// Root context cancelled on SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := repository.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("connected to postgres")

	rdb, err := repository.NewRedisClient(ctx, cfg.RedisURL)
	if err != nil {
		return err
	}
	defer func() { _ = rdb.Close() }()
	logger.Info("connected to redis")

	router := newRouter(cfg, logger, pool, rdb)

	srv := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	logger.Info("server stopped gracefully")
	return nil
}

func newRouter(cfg *config.Config, logger *slog.Logger, pool *pgxpool.Pool, rdb *redis.Client) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(mw.RequestLogger(logger))
	r.Use(mw.Recoverer(logger))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	health := handler.NewHealthHandler(pool, rdb)
	r.Get("/healthz", health.Health)

	// Swagger UI at /swagger/index.html (spec served at /swagger/doc.json).
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))

	// --- Auth wiring ---
	jwtMgr := appjwt.NewManager(cfg.JWTSecret)
	userRepo := repository.NewUserRepository(pool)
	sessionStore := repository.NewSessionStore(rdb)
	authService := service.NewAuthService(userRepo, sessionStore, jwtMgr, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	authHandler := handler.NewAuthHandler(authService, cfg.IsProduction())

	authenticator := mw.Authenticator(jwtMgr, sessionStore)
	authRateLimiter := mw.RateLimiter(rdb, 10, time.Minute)

	// --- Task wiring ---
	taskService := service.NewTaskService(repository.NewTaskRepository(pool))
	taskHandler := handler.NewTaskHandler(taskService)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(mw.SecureHeaders)
		r.Route("/auth", func(r chi.Router) {
			authHandler.RegisterRoutes(r, authenticator, authRateLimiter)
		})
		r.Route("/tasks", func(r chi.Router) {
			taskHandler.RegisterRoutes(r, authenticator)
		})
	})

	return r
}
