package requsts

type BasicApiRequest struct {
	IdInstance       uint `json:"idInstance"`
	ApiTokenInstance string `json:"ApiTokenInstance"`
}

type getSettingsRequest struct {
	BasicApiRequest
}
