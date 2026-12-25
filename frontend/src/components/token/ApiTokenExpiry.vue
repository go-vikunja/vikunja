<script setup lang="ts">
import {ref, watch} from 'vue'
import {useIntervalFn, useNow} from '@vueuse/core'
import Datepicker from '@/components/input/Datepicker.vue'
import {MILLISECONDS_A_DAY} from '@/constants/date'

const DEFAULT_DAYS = 30
const now = useNow({scheduler: cb => useIntervalFn(cb, 60_000)})
const preset = ref<30 | 60 | 90 | 'custom'>(DEFAULT_DAYS)
const customDate = ref<Date | null>(null)
const valid = ref(true)

function expiryDateIn(days: number) {
	return new Date(Date.now() + days * MILLISECONDS_A_DAY)
}

watch(preset, (value, previous) => {
	valid.value = true
	if (value === 'custom' && previous !== 'custom') {
		customDate.value = expiryDateIn(previous)
	}
})

function getExpiry() {
	const date = preset.value === 'custom' ? customDate.value : expiryDateIn(preset.value)
	valid.value = date !== null && date.getTime() > Date.now()
	return valid.value ? date?.toISOString() : undefined
}

function reset() {
	preset.value = DEFAULT_DAYS
	customDate.value = null
	valid.value = true
}

defineExpose({getExpiry, reset})
</script>

<template>
	<div class="field">
		<label
			class="label"
			for="apiTokenExpiry"
		>
			{{ $t('user.settings.apiTokens.attributes.expiresAt') }}
		</label>
		<div class="is-flex">
			<div class="control select">
				<select
					id="apiTokenExpiry"
					v-model="preset"
					class="select"
				>
					<option :value="30">
						{{ $t('user.settings.apiTokens.30d') }}
					</option>
					<option :value="60">
						{{ $t('user.settings.apiTokens.60d') }}
					</option>
					<option :value="90">
						{{ $t('user.settings.apiTokens.90d') }}
					</option>
					<option value="custom">
						{{ $t('misc.custom') }}
					</option>
				</select>
			</div>
			<div
				v-if="preset === 'custom'"
				class="control mis-2"
			>
				<Datepicker
					v-model="customDate"
					:choose-date-label="$t('user.settings.apiTokens.attributes.expiresAt')"
					:show-shortcuts="false"
					:min-date="now"
					@update:modelValue="valid = true"
				/>
			</div>
		</div>
		<p
			v-if="!valid"
			class="help is-danger"
		>
			{{ $t('user.settings.apiTokens.expiryInvalid') }}
		</p>
	</div>
</template>
