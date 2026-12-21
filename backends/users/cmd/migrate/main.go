package main

import (
	"log/slog"
	"os"

	"github.com/chishkin-afk/ripped/backends/users/internal/app"
	pgclient "github.com/chishkin-afk/ripped/backends/users/internal/persistence/postgres"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		slog.Warn("can't load .env file", slog.String("error", err.Error()))
	}

	var di app.DI

	if err := pgclient.Migrate(&di.Config().Persistence); err != nil {
		di.Log().Error("can't up migrations",
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	di.Log().Info("all the migrations has been applied")
}
