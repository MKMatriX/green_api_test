package requests

type BasicApiRequest struct {
	IdInstance       uint   `json:"idInstance" validate:"required"`
	ApiTokenInstance string `json:"ApiTokenInstance" validate:"required"`
}

type GetSettingsRequest struct {
	BasicApiRequest
}

type GetInstanceRequest struct {
	BasicApiRequest
}

type SendMessageRequest struct {
	ChatId  string `json:"chatId" validate:"required"`
	Message string `json:"message" validate:"required"`
	BasicApiRequest
}

type GreenApiSendMessageRequest struct {
	ChatId  string `json:"chatId"`
	Message string `json:"message"`
	// QuotedMessageId *string           `json:"quotedMessageId"`
	// LinkPreview     *bool             `json:"linkPreview"`
	// TypePreview     *string           `json:"typePreview"`
	// CustomPreview   *CustomPreviewObj `json:"customPreview"`
	// TypingTime      *int              `json:"typingTime"`
}

type CustomPreviewObj struct {
	Title         string  `json:"title"`
	Description   *string `json:"description"`
	Link          *string `json:"link"`
	UrlFile       *string `json:"urlFile"`
	JpegThumbnail *string `json:"jpegThumbnail"`
}
