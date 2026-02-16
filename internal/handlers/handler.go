package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"test_green_api/internal/common"

	"github.com/labstack/echo/v5"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Handler struct {
	e          *echo.Echo
	httpClient HTTPClient
	baseURL    string
}

func NewHandler(e *echo.Echo, httpClient HTTPClient, baseURL string) *Handler {
	return &Handler{
		e:          e,
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (h *Handler) bindRequest(c *echo.Context, request interface{}) error {
	if err := echo.BindBody(c, request); err != nil {
		common.SendBadRequestResponse(c, err.Error())
		return errors.New("Bind error")
	}

	return nil
}

func (h *Handler) bindParam(c *echo.Context, request interface{}) error {
	err := echo.BindQueryParams(c, request)

	if err != nil {
		common.SendBadRequestResponse(c, "Couldn't bind params: "+err.Error())
		return errors.New("Binding Id param error")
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
		h.baseURL,
		idInstance,
		method,
		apiTokenInstance,
	)
}

func (h *Handler) makeRequest(req *http.Request, c *echo.Context) ([]byte, error) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "test_task/1.0 (matrix-elf@yandex.ru)")

	resp, err := h.httpClient.Do(req)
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
