package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"test_green_api/internal/common"
	"test_green_api/internal/requests"
	"test_green_api/internal/responses"

	"github.com/labstack/echo/v5"
)

func (h *Handler) SendMessage(c *echo.Context) error {
	var request requests.SendMessageRequest
	err := h.bindAndValidateRequest(c, &request)
	if err != nil {
		return err // we've already send response in bindAndValidateRequest function
	}

	fullURL := h.makeFullUrl("sendMessage", request.IdInstance, request.ApiTokenInstance)

	requestBody := requests.GreenApiSendMessageRequest{
		ChatId:          request.ChatId,
		Message:         request.Message,
		QuotedMessageId: request.QuotedMessageId,
		LinkPreview:     request.LinkPreview,
		TypePreview:     request.TypePreview,
		CustomPreview:   request.CustomPreview,
		TypingTime:      request.TypingTime,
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
