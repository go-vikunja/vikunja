<template>
	<div
		v-if="webReferences.length > 0"
		class="content details"
	>
		<h2 class="task-section-title">
			<span class="icon is-grey">
				<Icon icon="link" />
			</span>
			{{ $t('task.reference.title') }}
		</h2>
		<ul class="task-references">
			<li
				v-for="reference in webReferences"
				:key="reference.id"
			>
				<a
					class="task-reference"
					:href="reference.url"
					target="_blank"
					rel="noopener noreferrer"
					data-cy="task-reference"
				>
					<Icon
						class="task-reference-icon"
						:icon="taskReferenceIcon(reference)"
						fixed-width
					/>
					<span
						v-tooltip="reference.title"
						class="task-reference-title"
					>{{ reference.title }}</span>
					<span
						v-if="reference.kind"
						class="task-reference-kind"
					>{{ reference.kind }}</span>
					<span
						v-if="reference.status"
						class="task-reference-status"
						:class="`is-${taskReferenceTone(reference.status)}`"
					>
						{{ reference.status.label }}
					</span>
					<Icon
						class="task-reference-external"
						icon="arrow-up-right-from-square"
					/>
					<span class="is-sr-only">{{ $t('task.reference.opensInNewTab') }}</span>
				</a>
			</li>
		</ul>
	</div>
</template>

<script setup lang="ts">
import {computed} from 'vue'

import {useTaskReferences} from '@/composables/useTaskReferences'
import {isValidHttpUrl} from '@/helpers/isValidHttpUrl'
import {
	taskReferenceIcon,
	taskReferenceTone,
} from '@/helpers/taskReference'

const props = defineProps<{
	taskId: number,
}>()

const {references} = useTaskReferences(() => props.taskId)
const webReferences = computed(() => references.value.filter(reference => isValidHttpUrl(reference.url)))
</script>

<style lang="scss" scoped>
.task-references {
	display: flex;
	flex-direction: column;
	gap: .25rem;
	margin: 0 0 1rem;
	padding: 0;
	list-style: none;
}

.task-reference {
	display: flex;
	align-items: center;
	gap: .5rem;
	padding: .375rem .5rem;
	border-radius: $radius;
	color: var(--text);
	transition: background-color $transition;

	&:hover,
	&:focus-visible {
		background-color: var(--grey-200);
	}
}

.task-reference-icon {
	flex-shrink: 0;
	color: var(--grey-500);
}

.task-reference-title {
	overflow: hidden;
	min-inline-size: 0;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.task-reference-kind {
	overflow: hidden;
	min-inline-size: 0;
	max-inline-size: 10rem;
	color: var(--grey-500);
	font-size: .85rem;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.task-reference-status {
	flex-shrink: 0;
	padding: 0 .5rem;
	border-radius: $radius;
	font-size: .75rem;
	line-height: 1.5rem;

	&.is-neutral {
		background-color: var(--grey-100);
		color: var(--grey-700);
	}

	&.is-info {
		background-color: var(--info-light);
		color: var(--info-dark);
	}

	&.is-success {
		background-color: var(--success-light);
		color: var(--success-dark);
	}

	&.is-warning {
		background-color: var(--warning-light);
		color: var(--warning-dark);
	}

	&.is-danger {
		background-color: var(--danger-light);
		color: var(--danger-dark);
	}
}

.task-reference-external {
	flex-shrink: 0;
	margin-inline-start: auto;
	color: var(--grey-500);
	font-size: .75rem;
}
</style>
