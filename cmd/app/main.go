package main

import (
	"cats-who-rate-back/internal/common/auth"
	"cats-who-rate-back/internal/common/config"
	"cats-who-rate-back/internal/repository"
	"cats-who-rate-back/internal/repository/database"
	"cats-who-rate-back/internal/service"
	appHTTP "cats-who-rate-back/internal/web/http"
	"cats-who-rate-back/internal/web/http/handler"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// @Title      		Unnamed App API
// @Version         1.0
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	db, err := database.NewDB(cfg.Database)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.Migrate(db, cfg.Database.DSN); err != nil {
		logger.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	jwtManager, err := auth.NewJWTManager(cfg.Auth)
	if err != nil {
		logger.Error("failed to create jwt manager", "error", err)
		os.Exit(1)
	}

	userRepo := repository.NewUserRepo()
	categoryRepo := repository.NewCategoryRepo()
	restaurantRepo := repository.NewRestaurantRepo()
	ratingRepo := repository.NewRatingRepo()
	visitRepo := repository.NewVisitRepo()
	commentRepo := repository.NewCommentRepo()

	authService := service.NewAuthService(db, userRepo, jwtManager)
	categoryService := service.NewCategoryService(db, categoryRepo)
	restaurantService := service.NewRestaurantService(db, restaurantRepo)
	ratingService := service.NewRatingService(db, ratingRepo)
	visitService := service.NewVisitService(db, visitRepo)
	commentService := service.NewCommentService(db, commentRepo)

	docsHandler := handler.NewDocsHandler()
	authHandler := handler.NewAuthHandler(logger, authService)
	categoryHandler := handler.NewCategoryHandler(logger, categoryService)
	restaurantHandler := handler.NewRestaurantHandler(logger, restaurantService)
	ratingHandler := handler.NewRatingHandler(logger, ratingService)
	visitHandler := handler.NewVisitHandler(logger, visitService)
	commentHandler := handler.NewCommentHandler(logger, commentService)

	router := appHTTP.NewRouter(logger, jwtManager, cfg.CORS, docsHandler, authHandler,
		categoryHandler, restaurantHandler, ratingHandler, visitHandler, commentHandler)

	srv := &http.Server{
		Addr:    cfg.Server.Address(),
		Handler: router,
	}

	srvErrCh := make(chan error, 1)
	go func() {
		logger.Info("server starting", "addr", srv.Addr)
		srvErrCh <- srv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case err := <-srvErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
		}
	case sig := <-sigCh:
		logger.Info("signal received", "signal", sig.String())
	}

	// --- SHUTDOWN ---
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http shutdown", "error", err)
	}

}
