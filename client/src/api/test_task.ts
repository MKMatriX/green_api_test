import api from './axios'

export async function getSettingsRequest() {
	return await api.get("getSettings")
}

export async function getStateInstanceRequest() {
	return await api.get("getStateInstance")
}

export interface SendMessagePayload {
  chatId: string;
  message: string;
  quotedMessageId?: string;
  linkPreview?: boolean;
  typingTime?: number;
}

export async function sendMessageRequest(payload: SendMessagePayload) {
	return await api.post("sendMessage", payload)
}

export interface SendFileByUrlPayload {
  chatId: string;
  urlFile: string;
  fileName: string;
  Caption?: string;
  quotedMessageId?: string;
  typingTime?: number;
  typingType?: string;
}

export async function sendFileByUrlRequest(payload: SendFileByUrlPayload) {
	return await api.post("sendFileByUrl", payload)
}