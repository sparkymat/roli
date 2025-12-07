package main

import (
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/sparkymat/roli/internal/config"
	"github.com/sparkymat/roli/internal/database"
	"github.com/sparkymat/roli/internal/dbx"
	"github.com/sparkymat/roli/internal/route"
	"github.com/sparkymat/roli/internal/service/user"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		panic(err)
	}

	dbDriver, err := database.New(cfg.DatabaseURL())
	if err != nil {
		slog.Error(err.Error())
		panic(err)
	}

	if err = dbDriver.AutoMigrate(); err != nil {
		slog.Error(err.Error())
		panic(err)
	}

	// Initialize web server
	db := dbx.New(dbDriver.DB())

	userService := user.New(db)

	e := echo.New()

	route.Setup(e, cfg, userService)

	e.Logger.Fatal(e.Start(":8080"))
}
