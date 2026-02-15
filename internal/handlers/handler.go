package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"test_green_api/internal/common"
	"test_green_api/internal/responses"
	"time"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	e *echo.Echo
}

func NewHandler(e *echo.Echo) *Handler {
	return &Handler{e: e}
}

func (h *Handler) GetSettings(c *echo.Context) error {
	fullURL := fmt.Sprintf("%s/waInstance%d/getSettings/%s",
		os.Getenv("GREEN_API_URL"),
		4100515824,
		"a1226b16dcdd4ce6be305f5dac8dca9ea6a9fb2b6bf6424d9f",
	)

	req, err := http.NewRequest("GET", fullURL, http.NoBody)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "test_task/1.0 (matrix-elf@yandex.ru)")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}
	defer resp.Body.Close()

	var body []byte
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		return common.SendBadRequestResponse(c, "External server returned non-200 status code")
	}

	var resonse responses.GetSettingsResponse

	err = json.Unmarshal([]byte(body), &resonse)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	return common.SendSuccessResponse(c, "Here is your config", resonse)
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
