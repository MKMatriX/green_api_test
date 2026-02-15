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

func (h *Handler) SendFileByUrl(c *echo.Context) error {
	var request requests.SendFileByUrlRequest
	err := h.bindAndValidateRequest(c, &request)
	if err != nil {
		return err // we've already send response in bindAndValidateRequest function
	}

	fullURL := h.makeFullUrl("sendFileByUrl", request.IdInstance, request.ApiTokenInstance)

	requestBody := requests.GreenApiSendFileByUrlRequest{
		ChatId:          request.ChatId,
		UrlFile:         request.UrlFile,
		FileName:        request.FileName,
		Caption:         request.Caption,
		QuotedMessageId: request.QuotedMessageId,
		TypingTime:      request.TypingTime,
		TypingType:      request.TypingType,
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

	var response responses.SendFileByUrlResponse
	err = json.Unmarshal([]byte(body), &response)
	if err != nil {
		return common.SendBadRequestResponse(c, err.Error())
	}

	return common.SendSuccessResponse(c, "Message sended", response)
}
