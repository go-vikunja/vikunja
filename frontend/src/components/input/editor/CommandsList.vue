<template>
	<div
		ref="list"
		class="items"
	>
		<template v-if="items.length">
			<button
				v-for="(item, index) in items"
				:key="index"
				class="item"
				:class="{ 'is-selected': index === selectedIndex }"
				@click="selectItem(index)"
			>
				<Icon :icon="item.icon" />
				<div class="description">
					<p>{{ item.title }}</p>
					<p>{{ item.description }}</p>
				</div>
			</button>
		</template>
		<div
			v-else
			class="item"
		>
			No result
		</div>
	</div>
</template>

<script setup lang="ts">
import {useTemplateRef} from 'vue'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

import {useSuggestionList} from '@/composables/useSuggestionList'

interface CommandItem {
	icon: IconProp
	title: string
	description: string
	command: () => void
}

const props = defineProps<{
	items: CommandItem[]
	command: (item: CommandItem) => void
	loading?: boolean
}>()

const {selectedIndex, selectItem, onKeyDown} = useSuggestionList(props, useTemplateRef('list'))

defineExpose({onKeyDown})
</script>

<style lang="scss" scoped>
.items {
	padding: 0.2rem;
	position: relative;
	border-radius: 0.5rem;
	background: var(--white);
	color: var(--grey-900);
	overflow: hidden;
	font-size: 0.9rem;
	box-shadow: var(--shadow-md);
}

.item {
	display: flex;
	align-items: center;
	margin: 0;
	inline-size: 100%;
	text-align: start;
	background: transparent;
	border-radius: $radius;
	border: 0;
	padding: 0.2rem 0.4rem;
	transition: background-color $transition;

	&.is-selected, &:hover {
		background: var(--grey-100);
		cursor: pointer;
	}
	
	> svg {
		box-sizing: border-box;
		inline-size: 2rem;
		block-size: 2rem;
		border: 1px solid var(--grey-300);
		padding: .5rem;
		margin-inline-end: .5rem;
		border-radius: $radius;
		color: var(--grey-700);
	}
}

.description {
	display: flex;
	flex-direction: column;
	font-size: .9rem;
	color: var(--grey-800);
	
	p:last-child {
		font-size: .75rem;
		color: var(--grey-500);
	}
}
</style>
