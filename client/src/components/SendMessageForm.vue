<template>
	<div class="bg-white rounded-xl shadow-lg p-6 space-y-4">
		<h2 class="text-lg font-medium text-gray-800 border-b pb-2">sendMessage</h2>

		<div class="space-y-3">
			<label class="block">
				<span class="text-sm font-medium text-gray-700">chatId</span>
				<input
					v-model="store.sendMessageForm.chatId"
					type="text"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
					placeholder="0123456789@c.us   или   120363xxxxxxxxxxxx@g.us"
				/>
			</label>

			<label class="block">
				<span class="text-sm font-medium text-gray-700">Сообщение</span>
				<input
					v-model="store.sendMessageForm.message"
					type="text"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm"
					placeholder="Текст сообщение"
				/>
			</label>
		</div>

		<button
			@click="sendMessage"
			:disabled="!store.canSendMessage()"
			class="w-full bg-blue-600 hover:bg-blue-700 text-white px-4 py-2.5 rounded-md disabled:opacity-50 transition"
		>
			sendMessage
		</button>
	</div>
</template>

<script setup lang="ts">
	import { useGreenApiStore } from '../stores/greenApi'
	import { sendMessageRequest, type SendMessagePayload } from '../api/test_task'

	const store = useGreenApiStore()

	const sendMessage = async () => {
		if (!store.canSendMessage()) return
		store.isLoading = true
    store.clearResponse()

		try {
			const payload: SendMessagePayload = {
				chatId: store.sendMessageForm.chatId,
				message: store.sendMessageForm.message,

				// maybe later ^_^

				// quotedMessageId?: string;
				// linkPreview?: boolean;
				// typingTime?: number;
			}
			let data = await sendMessageRequest(payload)
			store.setResponse(data.data)
		} catch (err) {
			store.setError(err instanceof Error ? err.message : 'Не удалось отправить сообщение')
		} finally {
			store.isLoading = false
		}
	}
</script>
