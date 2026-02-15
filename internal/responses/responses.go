package responses

// {
//     "wid": "",
//     "typeInstance": "telegram",
//     "webhookUrl": "",
//     "webhookUrlToken": "",
//     "delaySendMessagesMilliseconds": 500,
//     "markIncomingMessagesReaded": "no",
//     "markIncomingMessagesReadedOnReply": "no",
//     "outgoingWebhook": "no",
//     "outgoingMessageWebhook": "no",
//     "outgoingAPIMessageWebhook": "no",
//     "incomingWebhook": "no",
//     "stateWebhook": "no",
//     "keepOnlineStatus": "no",
//     "editedMessageWebhook": "no",
//     "deletedMessageWebhook": "no"
// }

type GetSettingsResponse struct {
	Wid                               string `json:"wid"`
	TypeInstance                      string `json:"typeInstance"`
	WebhookUrl                        string `json:"webhookUrl"`
	WebhookUrlToken                   string `json:"webhookUrlToken"`
	DelaySendMessagesMilliseconds     int    `json:"delaySendMessagesMilliseconds"`
	MarkIncomingMessagesReaded        string `json:"markIncomingMessagesReaded"`
	MarkIncomingMessagesReadedOnReply string `json:"markIncomingMessagesReadedOnReply"`
	OutgoingWebhook                   string `json:"outgoingWebhook"`
	OutgoingMessageWebhook            string `json:"outgoingMessageWebhook"`
	OutgoingAPIMessageWebhook         string `json:"outgoingAPIMessageWebhook"`
	IncomingWebhook                   string `json:"incomingWebhook"`
	StateWebhook                      string `json:"stateWebhook"`
	KeepOnlineStatus                  string `json:"keepOnlineStatus"`
	EditedMessageWebhook              string `json:"editedMessageWebhook"`
	DeletedMessageWebhook             string `json:"deletedMessageWebhook"`
}

type GetStateInstanceResponse struct {
	StateInstance string `json:"stateInstance"`
}

type SendMessageResponse struct {
	IdMessage string `json:"idMessage"`
}

type SendFileByUrlResponse struct {
	SendMessageResponse
}
