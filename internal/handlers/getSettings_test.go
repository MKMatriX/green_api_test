// handlers/getSettings_test.go
package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"test_green_api/internal/responses"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ──────────────────────────────────────────────────────────────
// Моки
// ──────────────────────────────────────────────────────────────

type MockHTTPClient struct {
	mock.Mock
}

func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	args := m.Called(req)
	return args.Get(0).(*http.Response), args.Error(1)
}

// ──────────────────────────────────────────────────────────────
// Тесты
// ──────────────────────────────────────────────────────────────

func TestGetSettings_Success(t *testing.T) {
	e := echo.New()
	query := "idInstance=1101823456&ApiTokenInstance=abcdef1234567890abcdef1234567890abcdef12"
	req := httptest.NewRequest(http.MethodGet, "/getSettings?"+query, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Мокаем внешний HTTP-запрос
	mockClient := new(MockHTTPClient)

	mockBody := `{
		"wid": "79138344275@c.us",
		"typeInstance": "",
		"webhookUrl": "",
		"webhookUrlToken": "",
		"delaySendMessagesMilliseconds": 500,
		"markIncomingMessagesReaded": "no",
		"markIncomingMessagesReadedOnReply": "no",
		"outgoingWebhook": "no",
		"outgoingMessageWebhook": "no",
		"outgoingAPIMessageWebhook": "no",
		"incomingWebhook": "no",
		"stateWebhook": "no",
		"keepOnlineStatus": "no",
		"editedMessageWebhook": "no",
		"deletedMessageWebhook": "no"
	}`

	mockResp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewBufferString(mockBody)),
		Header:     make(http.Header),
	}

	mockClient.On("Do", mock.MatchedBy(func(r *http.Request) bool {
		expectedURL := "https://api.green-api.com/waInstance1101823456/getSettings/abcdef1234567890abcdef1234567890abcdef12"
		return r.URL.String() == expectedURL &&
			r.Method == "GET" &&
			r.Header.Get("Content-Type") == "application/json"
	})).Return(mockResp, nil).Once()

	h := NewHandler(e, mockClient, "https://api.green-api.com")

	// Выполняем
	err := h.GetSettings(c)

	// Проверяем
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var apiResp struct {
		Success bool        `json:"success"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}
	json.Unmarshal(rec.Body.Bytes(), &apiResp)

	assert.True(t, apiResp.Success)
	assert.Equal(t, "Here is your config", apiResp.Message)

	// Проверяем содержимое data
	dataBytes, _ := json.Marshal(apiResp.Data)
	var settings responses.GetSettingsResponse
	json.Unmarshal(dataBytes, &settings)

	assert.Equal(t, "79138344275@c.us", settings.Wid)
	assert.Equal(t, 500, settings.DelaySendMessagesMilliseconds)
	assert.Equal(t, "no", settings.MarkIncomingMessagesReaded)
}

func TestGetSettings_MissingRequiredParams(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/getSettings", nil) // без параметров
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockClient := new(MockHTTPClient)
	h := NewHandler(e, mockClient, "https://api.green-api.com")

	err := h.GetSettings(c)

	// Проверяем статус
	assert.Equal(t, http.StatusBadRequest, rec.Code, "должен быть 400")

	// Проверяем тело ответа
	body := rec.Body.String()
	assert.Contains(t, body, `"success":false`, "должен быть success: false")
	assert.Contains(t, body, `"message":"Input data validation failed"`, "сообщение от валидатора")
	assert.Contains(t, body, `"idInstance"`, "упоминание поля idInstance")
	assert.Contains(t, body, `"ApiTokenInstance"`, "упоминание поля ApiTokenInstance")
	assert.Contains(t, body, `"required"`, "упоминание тега required")

	// Можно даже распарсить и проверить структуру полностью
	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Errors  []struct {
			Error     string `json:"Error"`
			Field     string `json:"Field"`
			Condition string `json:"Condition"`
		} `json:"errors"`
	}

	err = json.Unmarshal(rec.Body.Bytes(), &resp)
	assert.NoError(t, err, "ответ должен быть валидным JSON")

	assert.False(t, resp.Success)
	assert.Equal(t, "Input data validation failed", resp.Message)
	assert.Len(t, resp.Errors, 2, "должно быть две ошибки валидации")

	// Проверяем конкретные ошибки (можно в любом порядке)
	hasIdErr := false
	hasTokenErr := false
	for _, e := range resp.Errors {
		if e.Field == "idInstance" && e.Condition == "required" {
			hasIdErr = true
		}
		if e.Field == "ApiTokenInstance" && e.Condition == "required" {
			hasTokenErr = true
		}
	}
	assert.True(t, hasIdErr, "должна быть ошибка по idInstance required")
	assert.True(t, hasTokenErr, "должна быть ошибка по ApiTokenInstance required")
}

func TestGetSettings_InvalidIdInstance(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/getSettings?idInstance=not-a-number&ApiTokenInstance=valid", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockClient := new(MockHTTPClient)
	h := NewHandler(e, mockClient, "https://api.green-api.com")

	err := h.GetSettings(c)

	assert.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "strconv.ParseUint")
}

func TestGetSettings_ExternalServerError(t *testing.T) {
	e := echo.New()
	query := "idInstance=1101823456&ApiTokenInstance=abcdef1234567890abcdef1234567890abcdef12"
	req := httptest.NewRequest(http.MethodGet, "/getSettings?"+query, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	t.Setenv("GREEN_API_URL", "https://api.green-api.com")

	mockClient := new(MockHTTPClient)

	mockResp := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Body:       io.NopCloser(bytes.NewBufferString(`{"error":"Unauthorized"}`)),
		Header:     make(http.Header),
	}

	mockClient.On("Do", mock.Anything).Return(mockResp, nil).Once()

	h := NewHandler(e, mockClient, "https://api.green-api.com")

	err := h.GetSettings(c)

	assert.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "non-200 status code")
}
