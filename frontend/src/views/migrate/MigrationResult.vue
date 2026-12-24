<template>
	<Message
		ref="message"
		:variant="migrationStore.hasFailed ? 'danger' : 'info'"
		role="status"
		aria-live="polite"
		tabindex="-1"
		class="mbe-4"
	>
		<template v-if="migrationStore.hasFailed">
			{{ $t(migrationStore.failureKey, {service, reason: migrationStore.errorMessage}) }}
		</template>
		<template v-else-if="migrationStore.isFinished">
			{{ $t('migrate.migrationFinished', {service}) }}
		</template>
		<template v-else>
			{{ $t('migrate.migrationStartedWillReciveEmail', {service}) }}
		</template>
	</Message>

	<XButton :to="{name: 'home'}">
		{{ $t('home.goToOverview') }}
	</XButton>
</template>

<script setup lang="ts">
import {onMounted, ref} from 'vue'

import Message from '@/components/misc/Message.vue'

import {useMigrationStore} from '@/stores/migration'

defineProps<{
	service: string
}>()

const migrationStore = useMigrationStore()
const message = ref<InstanceType<typeof Message> | null>(null)

// The button that started the migration unmounts, so move focus here
onMounted(() => message.value?.$el?.focus())
</script>
