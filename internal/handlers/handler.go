package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"test_green_api/internal/common"
	"test_green_api/internal/requests"
	"test_green_api/internal/responses"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	e *echo.Echo
}

func NewHandler(e *echo.Echo) *Handler {
	return &Handler{e: e}
}

func (h *Handler) bindRequest(c *echo.Context, request interface{}) error {
	if err := echo.BindBody(c, request); err != nil {
		common.SendBadRequestResponse(c, err.Error())
		return errors.New("Bind error")
	}

	return nil
}

func (h *Handler) validateRequest(c *echo.Context, request interface{}) error {
	validationErrors := h.ValidateBodyRequest(request)
	if validationErrors != nil {
		common.SendFailedValidateResponse(c, validationErrors)
		return errors.New("Validations errors")
	}

	return nil
}

func (h *Handler) bindAndValidateRequest(c *echo.Context, request interface{}) error {
	err := h.bindRequest(c, request)
	if err != nil {
		return err
	}

	err = h.validateRequest(c, request)
	if err != nil {
		return err
	}

	return nil
}

func (h *Handler) GetSettings(c *echo.Context) error {
	var request requests.GetSettingsRequest

	err := h.bindAndValidateRequest(c, &request)
	if err != nil {
		return err // we've already send response in bindAndValidateRequest function
	}

	fullURL := fmt.Sprintf("%s/waInstance%d/getSettings/%s",
		os.Getenv("GREEN_API_URL"),
		request.IdInstance,
		request.ApiTokenInstance,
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
