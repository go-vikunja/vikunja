<template>
	<span
		v-if="displayName"
		v-tooltip="tooltip"
		class="user-name-tag"
		:style="{'--name-tag-hue': hue}"
		:tabindex="tooltip ? 0 : undefined"
	>{{ displayName }}</span>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import type {UserSearchResult} from '@/client/generated'
import {getDisplayName} from '@/helpers/user'
import {findProjectEmployeeNumber} from '@/client/queries/userSearch'

const props = defineProps<{
	user: Pick<UserSearchResult, 'id' | 'name' | 'username' | 'employee_number'>,
	projectId?: number,
}>()

const {t} = useI18n({useScope: 'global'})
const displayName = computed(() => getDisplayName(props.user))
const hue = computed(() => {
	const key = String(props.user.id ?? props.user.username ?? displayName.value)
	let hash = 0
	for (const char of key) {
		hash = (Math.imul(hash, 31) + char.charCodeAt(0)) | 0
	}
	return (Math.imul(hash, 137) >>> 0) % 360
})

const tooltip = computed(() => {
	const {id, employee_number: number} = props.user
	const projectId = props.projectId
	const name = displayName.value
	const formatNumber = (value: string) => t('misc.employeeNumber') + ': ' + value

	if (number?.trim()) return formatNumber(number.trim())
	if (!id || !projectId || projectId < 1) return undefined

	return {
		loadingContent: name,
		content: async () => {
			// Resolve only on hover/focus and through the existing project directory permissions.
			const value = await findProjectEmployeeNumber(projectId, id)
			return value ? formatNumber(value) : name
		},
	}
})
</script>

<style scoped lang="scss">
.user-name-tag {
	display: inline-block;
	max-inline-size: 100%;
	padding: .125em .65em;
	color: hsl(var(--name-tag-hue) 58% 29%);
	font-size: .8125rem;
	font-weight: 600;
	line-height: 1.5;
	overflow-wrap: anywhere;
	vertical-align: middle;
	background: hsl(var(--name-tag-hue) 70% 92%);
	border-radius: 999px;
}
</style>
