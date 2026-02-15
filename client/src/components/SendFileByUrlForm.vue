<!-- src/components/SendFileByUrlForm.vue -->
<template>
	<div class="bg-white rounded-xl shadow-lg p-6 space-y-4">
		<h2 class="text-lg font-medium text-gray-800 border-b pb-2">sendFileByUrl</h2>

		<div class="space-y-4">
			<!-- chatId -->
			<label class="block">
				<span class="text-sm font-medium text-gray-700">chatId</span>
				<input
					v-model="store.sendFileForm.chatId"
					type="text"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
					placeholder="0123456789@c.us   или   120363xxxxxxxxxxxx@g.us"
				/>
			</label>

			<!-- URL файла -->
			<label class="block">
				<span class="text-sm font-medium text-gray-700">URL файла</span>
				<input
					v-model="store.sendFileForm.url"
					type="url"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
					placeholder="https://example.com/files/document.pdf"
				/>
			</label>

			<!-- Название файла -->
			<label class="block">
				<span class="text-sm font-medium text-gray-700">Название файла</span>
				<input
					v-model="store.sendFileForm.filename"
					rows="2"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
					placeholder="filename.jpg"
				/>
			</label>
		</div>

		<button
			@click="sendFileByUrl"
			:disabled="!store.canSendFile() || store.isLoading"
			:class="[
				'w-full px-4 py-2.5 rounded-md text-white font-medium transition',
				store.canSendFile() && !store.isLoading
					? 'bg-purple-600 hover:bg-purple-700'
					: 'bg-gray-400 cursor-not-allowed',
			]"
		>
			<span v-if="store.isLoading">Отправка...</span>
			<span v-else>sendFileByUrl</span>
		</button>
	</div>
</template>

<script setup lang="ts">
	import { useGreenApiStore } from '../stores/greenApi'
	import { sendFileByUrlRequest, type SendFileByUrlPayload } from '../api/test_task'

	const store = useGreenApiStore()

	const sendFileByUrl = async () => {
		if (!store.canSendFile) return

		store.isLoading = true
		store.clearResponse()

		try {
			const payload: SendFileByUrlPayload = {
					chatId: store.sendFileForm.chatId,
					urlFile: store.sendFileForm.url,
					fileName: store.sendFileForm.filename,

					// maybe later ^_^

					// Caption?: string;
					// quotedMessageId?: string;
					// typingTime?: number;
					// typingType?: string;
				}
				let data = await sendFileByUrlRequest(payload)
				store.setResponse(data.data)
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
