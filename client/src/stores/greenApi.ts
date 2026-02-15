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

  const sendMessageForm = ref({
    chatId: '',
    message: '',
  })

  const sendFileForm = ref({
    chatId: '',
    url: '',
    filename: "",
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
    sendFileForm.value.filename.trim().length > 8 && sendFileForm.value.filename.includes(".")

  // Actions
  function setCredentials(instance: string, token: string) {
    idInstance.value = instance.trim()
    apiTokenInstance.value = token.trim()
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