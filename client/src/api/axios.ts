// src/api/axios.ts  или src/services/api.ts
import axios from 'axios'
import { useGreenApiStore } from "../stores/greenApi";

export const BASE_URL = 'http://localhost:8080/'

const api = axios.create({
	baseURL: BASE_URL,
	timeout: 10000,
	headers: {
		'Content-Type': 'application/json',
	},
})

api.interceptors.request.use(
	(config) => {
		const store = useGreenApiStore()

		// get
		if (config.method?.toUpperCase() === 'GET') {
			config.params = {
				...config.params,
				idInstance: store.idInstance || "",
				apiTokenInstance: store.apiTokenInstance || "",
			}
			return config
		}

		// other
		const currentData = config.data || {}
		config.data = {
			idInstance: parseInt(store.idInstance) || 0,
			apiTokenInstance: store.apiTokenInstance || "",
			...currentData,  // пользовательские данные идут после → могут перезаписать, если конфликт
		}

		console.log(config.data);


		return config
	},
	(error) => Promise.reject(error)
)


api.interceptors.response.use(
	response => response.data,   // сразу возвращаем .data для 2xx
	error => {
		const data = error.response?.data

		// если у нас был бы какой-то JWT, то нам это нужно для рефреша
		// if (error.response?.status === 401) {
		// 	return Promise.reject(error)
		// }

		if (error.response && error.response.statusText !== 'OK') {
			const message =
				(data && data.message) ||
				(typeof data === 'string' ? data : 'Request failed')

			const store = useGreenApiStore()
			store.setError(message)
			return Promise.reject(new Error(message))
		}
		return Promise.reject(error) // другие ошибки пробрасываем как есть
	}
)

export default api