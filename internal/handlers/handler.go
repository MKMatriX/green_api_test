package handlers

import (
	"bytes"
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

func (h *Handler) makeFullUrl(method string, idInstance uint, apiTokenInstance string) string {
	return fmt.Sprintf("%s/waInstance%d/%s/%s",
		os.Getenv("GREEN_API_URL"),
		idInstance,
		method,
		apiTokenInstance,
	)
}

func (h *Handler) makeRequest(req *http.Request, c *echo.Context) ([]byte, error) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "test_task/1.0 (matrix-elf@yandex.ru)")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		common.SendBadRequestResponse(c, err.Error())
		return nil, errors.New("request error")
	}
	defer resp.Body.Close()

	var body []byte
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		common.SendBadRequestResponse(c, err.Error())
		return nil, errors.New("request error")
	}

	if resp.StatusCode != http.StatusOK {
		message := fmt.Sprintf("Status code: %d. Body: '%s'", resp.StatusCode, string(body))
		common.SendBadRequestResponse(c, "External server returned non-200 status code."+message)
		return nil, errors.New("request error")
	}

	return body, nil
}

func (h *Handler) GetSettings(c *echo.Context) error {
	var request requests.GetSettingsRequest
	err := h.bindAndValidateRequest(c, &request)
	if err != nil {
		return err // we've already send response in bindAndValidateRequest function
	}

	fullURL := h.makeFullUrl("getSettings", request.IdInstance, request.ApiTokenInstance)

	req, err := http.NewRequest("GET", fullURL, http.NoBody)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	body, err := h.makeRequest(req, c)
	if err != nil {
		return err // we've already send response
	}

	var response responses.GetSettingsResponse
	err = json.Unmarshal([]byte(body), &response)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	return common.SendSuccessResponse(c, "Here is your config", response)
}

func (h *Handler) GetStateInstance(c *echo.Context) error {
	var request requests.GetInstanceRequest
	err := h.bindAndValidateRequest(c, &request)
	if err != nil {
		return err // we've already send response in bindAndValidateRequest function
	}

	fullURL := h.makeFullUrl("getStateInstance", request.IdInstance, request.ApiTokenInstance)

	req, err := http.NewRequest("GET", fullURL, http.NoBody)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	body, err := h.makeRequest(req, c)
	if err != nil {
		return err // we've already send response
	}

	var response responses.GetStateInstanceResponse
	err = json.Unmarshal([]byte(body), &response)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	return common.SendSuccessResponse(c, "Status of your instance auth is", response)
}

func (h *Handler) SendMessage(c *echo.Context) error {
	var request requests.SendMessageRequest
	err := h.bindAndValidateRequest(c, &request)
	if err != nil {
		return err // we've already send response in bindAndValidateRequest function
	}

	fullURL := h.makeFullUrl("sendMessage", request.IdInstance, request.ApiTokenInstance)

	requestBody := requests.GreenApiSendMessageRequest{
		ChatId:  request.ChatId,
		Message: request.Message,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	body, err := h.makeRequest(req, c)
	if err != nil {
		return err // we've already send response
	}

	var response responses.SendMessageResponse
	err = json.Unmarshal([]byte(body), &response)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	return common.SendSuccessResponse(c, "Message sended", response)
}

func (h *Handler) SendFileByUrl(c *echo.Context) error {
	return nil
}
