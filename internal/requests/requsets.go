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
