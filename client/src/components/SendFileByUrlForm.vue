<!-- src/components/SendFileByUrlForm.vue -->
<template>
  <div class="bg-white rounded-xl shadow-lg p-6 space-y-4">
    <h2 class="text-lg font-medium text-gray-800 border-b pb-2">
      sendFileByUrl
    </h2>

    <div class="space-y-4">
      <!-- chatId -->
      <label class="block">
        <span class="text-sm font-medium text-gray-700">chatId</span>
        <input
          v-model="store.sendFileForm.chatId"
          type="text"
          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm
                 focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
          placeholder="77771234567@c.us   или   120363xxxxxxxxxxxx@g.us"
        />
      </label>

      <!-- URL файла -->
      <label class="block">
        <span class="text-sm font-medium text-gray-700">URL файла</span>
        <input
          v-model="store.sendFileForm.url"
          type="url"
          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm
                 focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
          placeholder="https://example.com/files/document.pdf"
        />
      </label>

      <!-- Опционально: caption (подпись к файлу) -->
      <label class="block">
        <span class="text-sm font-medium text-gray-700">Подпись (caption) — опционально</span>
        <textarea
          v-model="store.sendFileForm.caption"
          rows="2"
          class="mt-1 block w-full rounded-md border-gray-300 shadow-sm
                 focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm"
          placeholder="Фото с вечеринки"
        />
      </label>
    </div>

    <button
      @click="sendFileByUrl"
      :disabled="!store.canSendFile || store.isLoading"
      :class="[
        'w-full px-4 py-2.5 rounded-md text-white font-medium transition',
        store.canSendFile && !store.isLoading
          ? 'bg-purple-600 hover:bg-purple-700'
          : 'bg-gray-400 cursor-not-allowed'
      ]"
    >
      <span v-if="store.isLoading">Отправка...</span>
      <span v-else>sendFileByUrl</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { useGreenApiStore } from '../stores/greenApi'

const store = useGreenApiStore()

// Пока используем симуляцию ответа
// В реальном проекте здесь будет axios-запрос
const sendFileByUrl = async () => {
  if (!store.canSendFile) return

  store.isLoading = true
  store.clearResponse()

  try {
    // Симуляция успешного ответа от Green-API
    await new Promise(resolve => setTimeout(resolve, 1200)) // имитация задержки сети

    const simulatedResponse = {
      idMessage: "3EB0FC7C70DF8787C7C0F9",
      sendByUrl: true,
      urlFile: store.sendFileForm.url,
      fileName: store.sendFileForm.url.split('/').pop() || 'file',
      caption: store.sendFileForm.caption || undefined,
      chatId: store.sendFileForm.chatId
    }

    store.setResponse(JSON.stringify(simulatedResponse, null, 2))
  } catch (err) {
    store.setError(
      err instanceof Error
        ? err.message
        : 'Не удалось отправить файл'
    )
  } finally {
    store.isLoading = false
  }
}
</script>