package handlers

import "github.com/labstack/echo/v5"

type Handler struct {
	e *echo.Echo
}

func NewHandler(e *echo.Echo) *Handler {
	return &Handler{e: e}
}

func (h *Handler) GetSettings(c *echo.Context) error {
	return nil
}

func (h *Handler) GetStateInstance(c *echo.Context) error {
	return nil
}

func (h *Handler) SendMessage(c *echo.Context) error {
	return nil
}

func (h *Handler) SendFileByUrl(c *echo.Context) error {
	return nil
}
