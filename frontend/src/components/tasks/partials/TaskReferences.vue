<template>
	<ul
		v-if="webReferences.length > 0"
		class="task-references"
		:aria-label="$t('task.reference.title')"
	>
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
					class="task-reference-title"
					:title="reference.title"
				>{{ reference.title }}</span>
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
</template>

<script setup lang="ts">
import {computed} from 'vue'

import {useTaskReferences} from '@/composables/useTaskReferences'
import {
	isWebUrl,
	taskReferenceIcon,
	taskReferenceTone,
} from '@/helpers/taskReference'

const props = defineProps<{
	taskId: number,
}>()

const {references} = useTaskReferences(() => props.taskId)
const webReferences = computed(() => references.value.filter(reference => isWebUrl(reference.url)))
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
		color: var(--success-text);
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

.dark .task-reference-status {
	&.is-info {
		background-color: hsla(var(--info-h), var(--info-s), var(--info-l), .15);
		color: var(--info);
	}

	&.is-success {
		background-color: hsla(var(--success-h), var(--success-s), var(--success-l), .15);
		color: var(--success);
	}

	&.is-warning {
		background-color: hsla(var(--warning-h), var(--warning-s), var(--warning-l), .15);
		color: var(--warning);
	}

	&.is-danger {
		background-color: hsla(var(--danger-h), var(--danger-s), var(--danger-l), .15);
		color: var(--danger);
	}
}

.task-reference-external {
	flex-shrink: 0;
	margin-inline-start: auto;
	color: var(--grey-500);
	font-size: .75rem;
}
</style>
