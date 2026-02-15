import api from './axios'

export async function getSettingsRequest() {
	return await api.get("getSettings")
}