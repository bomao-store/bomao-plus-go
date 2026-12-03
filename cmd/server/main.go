package main

import (
	"flag"
	"log/slog"
	"os"

	"bomaos-admin-api-go/internal/app"
	"bomaos-admin-api-go/internal/config"
)

func main() {
	envFile := flag.String("env-file", ".env", "path to a .env file")
	migrateOnly := flag.Bool("migrate", false, "apply additive schema changes and exit")
	flag.Parse()

	cfg, err := config.Load(*envFile)
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	level := slog.LevelInfo
	switch cfg.Log.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))

	if err := app.Run(cfg, *migrateOnly); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}
