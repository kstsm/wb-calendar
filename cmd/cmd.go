package cmd

import (
	"context"
	"errors"
	"fmt"
	"github.com/gookit/slog"
	"github.com/kstsm/wb-calendar/internal/cache"
	"github.com/kstsm/wb-calendar/internal/config"
	"github.com/kstsm/wb-calendar/internal/handler"
	"github.com/kstsm/wb-calendar/internal/service"
	"github.com/kstsm/wb-calendar/internal/validatorx"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Run запускает HTTP-сервер календаря и обрабатывает его корректное завершение.
func Run() {
	cfg := config.GetConfig()
	validate := validatorx.NewValidator()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repo := storage.NewStorage()
	svc := service.NewService(repo)
	router := handler.NewHandler(svc, validate)

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router.NewRouter(),
	}

	errChan := make(chan error, 1)

	go func() {
		slog.Infof("Starting server on %s:%d", cfg.Server.Host, cfg.Server.Port)
		errChan <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		slog.Info("Finishing the server...")
	case err := <-errChan:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Fatal("Error starting server", "error", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Error while shutting down the server", "error", err)
	}
}
