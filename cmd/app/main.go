package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"

	"test_green_api/internal/handlers"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("failed to load end", "error", err)
	}

	e := echo.New()
	h := handlers.NewHandler(e)

	// health check
	e.GET("/health", func(ctx *echo.Context) error {
		return ctx.String(http.StatusOK, "Echo is up")
	})

	// making routes
	e.GET("/getSettings", h.GetSettings)
	e.GET("/getStateInstance", h.GetStateInstance)
	e.POST("/sendMessage", h.SendMessage)
	e.POST("/sendFileByUrl", h.SendFileByUrl)

	startMessage := fmt.Sprintf("Server starting on :%s", os.Getenv("INTERNAL_APP_PORT"))
	log.Println(startMessage)

	address := fmt.Sprintf(":%s", os.Getenv("INTERNAL_APP_PORT"))
	if err := e.Start(address); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}
