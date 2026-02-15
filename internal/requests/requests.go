package requests

type BasicApiRequest struct {
	IdInstance       uint   `json:"idInstance" query:"idInstance" validate:"required"`
	ApiTokenInstance string `json:"ApiTokenInstance" query:"ApiTokenInstance" validate:"required,alphanum"`
}

type GetSettingsRequest struct {
	BasicApiRequest
}

type GetInstanceRequest struct {
	BasicApiRequest
}

// GreenApiSendMessageRequest отправка сообщения
// https://green-api.com/docs/api/sending/SendMessage/
type GreenApiSendMessageRequest struct {
	ChatId          string            `json:"chatId" validate:"required,wachatid"`
	Message         string            `json:"message" validate:"required,max=20000"`
	QuotedMessageId string            `json:"quotedMessageId,omitempty" validate:"omitempty,alphanum"`
	LinkPreview     *bool             `json:"linkPreview,omitempty"` // pointer чтобы отличать unset от false
	TypePreview     string            `json:"typePreview,omitempty" validate:"omitempty,oneof=large small"`
	CustomPreview   *CustomPreviewObj `json:"customPreview,omitempty" validate:"omitempty,dive"`
	TypingTime      *uint             `json:"typingTime,omitempty" validate:"omitempty,gte=1000,lte=20000"`
}

type CustomPreviewObj struct {
	Title         string `json:"title" validate:"required,max=300"`
	Description   string `json:"description,omitempty" validate:"omitempty,max=300"`
	Link          string `json:"link,omitempty" validate:"omitempty,url,max=300"`
	UrlFile       string `json:"urlFile,omitempty" validate:"omitempty,url"`
	JpegThumbnail string `json:"jpegThumbnail,omitempty" validate:"omitempty,base64"`
}

type SendMessageRequest struct {
	BasicApiRequest
	GreenApiSendMessageRequest
}

// SendFileByUrlRequest отправка файла по URL
// https://green-api.com/docs/api/sending/SendFileByUrl/
type GreenApiSendFileByUrlRequest struct {
	ChatId          string `json:"chatId" validate:"required,wachatid"`
	UrlFile         string `json:"urlFile" validate:"required,url,startswith=http://|startswith=https://,max=1000"`
	FileName        string `json:"fileName" validate:"required,min=3,max=255,alphanumext"` // расширение обязательно
	Caption         string `json:"caption,omitempty" validate:"omitempty,max=20000"`
	QuotedMessageId string `json:"quotedMessageId,omitempty" validate:"omitempty,alphanum"`
	TypingTime      *int   `json:"typingTime,omitempty" validate:"omitempty,gte=1000,lte=20000"`
	TypingType      string `json:"typingType,omitempty" validate:"omitempty,oneof=recording"`
}

type SendFileByUrlRequest struct {
	BasicApiRequest
	GreenApiSendFileByUrlRequest
}
