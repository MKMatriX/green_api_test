package handlers

import (
	"encoding/json"
	"net/http"
	"test_green_api/internal/common"
	"test_green_api/internal/requests"
	"test_green_api/internal/responses"

	"github.com/labstack/echo/v5"
)

func (h *Handler) GetSettings(c *echo.Context) error {
	var request requests.GetSettingsRequest

	err := h.bindParam(c, &request)
	if err != nil {
		return err // we've already send response
	}
	err = h.validateRequest(c, &request)
	if err != nil {
		return err // we've already send response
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
