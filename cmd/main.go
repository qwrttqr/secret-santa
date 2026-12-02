package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	v1 "secret-santa/api/v1"
	docs "secret-santa/docs/api"
	"secret-santa/internal/config"
	service2 "secret-santa/internal/service"
	"syscall"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "server configuration file")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	logger := mustMakeLogger(cfg.LogLevel)

	logger.Info("starting server")
	logger.Debug("debug messages are enabled")

	crypto := service2.NewCrypto(logger, &service2.Pairs{})
	mainMux := http.NewServeMux()
	mainMux.Handle("/api/v1/", v1.RegisterRoutes(crypto))
	mainMux.HandleFunc("GET /api/v1/openapi.yaml", docs.ServeOpenAPI)
	mainMux.Handle("/docs/", docs.RegisterRoutes())

	server := http.Server{
		Addr:        cfg.HTTPConfig.Address,
		Handler:     mainMux,
		ReadTimeout: cfg.HTTPConfig.Timeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		logger.Debug("shutting down server")
		if err := server.Shutdown(context.Background()); err != nil {
			logger.Error("erroneous shutdown", "error", err)
		}
	}()

	logger.Info("Running HTTP server", "address", cfg.HTTPConfig.Address)
	if err := server.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server closed unexpectedly", "error", err)
			return
		}
	}
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var level slog.Level
	switch logLevel {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	default:
		panic("unknown log level: " + logLevel)
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	return slog.New(handler)
}
