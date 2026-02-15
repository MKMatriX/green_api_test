<template>
	<div class="bg-white rounded-xl shadow-lg p-6 space-y-4">
		<h2 class="text-lg font-medium text-gray-800 border-b pb-2">Авторизация</h2>

		<div class="space-y-3">
			<label class="block">
				<span class="text-sm font-medium text-gray-700">idInstance</span>
				<input
					v-model="store.idInstance"
					type="text"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm"
					placeholder="0123456789"
				/>
			</label>

			<label class="block">
				<span class="text-sm font-medium text-gray-700">ApiTokenInstance</span>
				<input
					v-model="store.apiTokenInstance"
					type="text"
					class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-emerald-500 focus:ring-emerald-500 sm:text-sm font-mono"
					placeholder="abcdef1234567890abcdef1234567890abcdef12"
				/>
			</label>
		</div>

		<div class="flex gap-3">
			<button
				@click="getSettings"
				:disabled="!store.isAuthenticated()"
				class="flex-1 bg-emerald-600 hover:bg-emerald-700 text-white px-4 py-2 rounded-md disabled:opacity-50 transition"
			>
				getSettings
			</button>
			<button
				@click="getStateInstance"
				:disabled="!store.isAuthenticated()"
				class="flex-1 bg-gray-600 hover:bg-gray-700 text-white px-4 py-2 rounded-md disabled:opacity-50 transition"
			>
				getStateInstance
			</button>
		</div>
	</div>
</template>

<script setup lang="ts">
	import { useGreenApiStore } from '../stores/greenApi'
	import { getSettingsRequest, getStateInstanceRequest } from '../api/test_task'

	const store = useGreenApiStore()

	const getSettings = async () => {
		store.isLoading = true
		store.clearResponse()

		try {
			let data = await getSettingsRequest()
			store.setResponse( data.data )
		} catch (err) {
			store.setError(
				err instanceof Error
					? err.message
					: 'Ошибка'
			)
		} finally {
			store.isLoading = false
		}
	}

	const getStateInstance = async () => {
		store.isLoading = true
		store.clearResponse()

		try {
			let data = await getStateInstanceRequest()
			store.setResponse( data.data )
		} catch (err) {
			store.setError(
				err instanceof Error
					? err.message
					: 'Ошибка'
			)
		} finally {
			store.isLoading = false
		}
	}
</script>
