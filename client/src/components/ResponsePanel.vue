<template>
  <div class="w-7/12 bg-white rounded-xl shadow-lg p-6 flex flex-col">
    <h2 class="text-lg font-medium text-gray-800 mb-4">Ответ сервера</h2>

    <div
      class="flex-grow bg-gray-900 text-green-400 font-mono text-sm p-4 rounded-lg overflow-auto whitespace-pre-wrap"
    >
      <div v-if="store.error" class="text-red-400">{{ store.error }}</div>
      <div v-else-if="store.response">{{ store.response }}</div>
      <div v-else class="text-gray-500 italic">
        Ответ появится здесь после выполнения запроса...
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useGreenApiStore } from '../stores/greenApi'
const store = useGreenApiStore()
</script>