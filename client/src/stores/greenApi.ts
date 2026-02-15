import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useGreenApiStore = defineStore('greenApi', () => {
  // Credentials
  const idInstance = ref<string>('')
  const apiTokenInstance = ref<string>('')

  const getIdInstance = () => {
    idInstance
  }

  const getApiTokenInstance = () => {
    apiTokenInstance
  }

  // Формы (можно хранить здесь или в компонентах — здесь удобнее для сброса/обмена)
  const sendMessageForm = ref({
    chatId: '',
    message: 'Hello World!',
  })

  const sendFileForm = ref({
    chatId: '',
    url: 'https://example.com/image.png',
  })

  // Ответ API
  const response = ref<string>('')
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  // Геттеры
  const isAuthenticated = () => Boolean(idInstance.value && apiTokenInstance.value.trim())

  const canSendMessage = () =>
    isAuthenticated() &&
    sendMessageForm.value.chatId.trim().length > 8 &&
    sendMessageForm.value.message.trim().length > 0

  const canSendFile = () =>
    isAuthenticated() &&
    sendFileForm.value.chatId.trim().length > 8 &&
    sendFileForm.value.url.startsWith('http')

  // Actions
  function setCredentials(instance: string, token: string) {
    idInstance.value = instance.trim()
    apiTokenInstance.value = token.trim()
    // можно сохранить в localStorage если нужно персистентность
    // localStorage.setItem('greenApiCreds', JSON.stringify({ instance, token }))
  }

  function clearResponse() {
    response.value = ''
    error.value = null
  }

  function setResponse(text: string) {
    response.value = text
    error.value = null
  }

  function setError(msg: string) {
    error.value = msg
    response.value = ''
  }

  // можно добавить async actions для реальных запросов позже

  return {
    idInstance,
    apiTokenInstance,
    sendMessageForm,
    sendFileForm,
    response,
    isLoading,
    error,
    isAuthenticated,
    canSendMessage,
    canSendFile,
    setCredentials,
    clearResponse,
    setResponse,
    setError,
    getIdInstance,
    getApiTokenInstance,
  }
})