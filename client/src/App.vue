<template>
  <div class="min-h-screen bg-gray-50 flex flex-col">
    <header class="bg-emerald-700 text-white p-4 shadow">
      <h1 class="text-xl font-semibold">Тестовое Кучеров М.Н.</h1>
    </header>

    <main class="flex-grow flex p-6 gap-6">
      <div class="w-5/12 flex flex-col gap-6 overflow-y-auto max-h-[calc(100vh-120px)]">
        <ApiAuthForm />
        <SendMessageForm />
        <SendFileByUrlForm />
      </div>

      <ResponsePanel class="w-7/12" />
    </main>
  </div>
</template>

<script setup lang="ts">
  import ApiAuthForm from './components/ApiAuthForm.vue'
  import SendMessageForm from './components/SendMessageForm.vue'
  import SendFileByUrlForm from './components/SendFileByUrlForm.vue'
  import ResponsePanel from './components/ResponsePanel.vue'
</script>