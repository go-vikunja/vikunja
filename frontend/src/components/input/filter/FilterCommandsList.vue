<template>
	<div
		v-if="items.length"
		id="filter-autocomplete-popup"
		ref="list"
		class="filter-autocompletes"
	>
		<button
			v-for="(item, index) in items"
			:key="`${item.fieldType}-${item.id}`"
			class="filter-autocomplete"
			:class="{ 'is-selected': index === selectedIndex }"
			@click="selectItem(index)"
		>
			<div class="filter-autocomplete__content">
				<XLabel
					v-if="item.fieldType === 'labels'"
					:label="(item.item as unknown as Label)"
					class="filter-autocomplete__label"
				/>
				<User
					v-else-if="item.fieldType === 'users'"
					:user="(item.item as unknown as IUser)"
					:avatar-size="20"
					class="filter-autocomplete__user"
				/>
				<div
					v-else
					class="filter-autocomplete__project"
				>
					{{ item.title }}
				</div>
			</div>
		</button>
	</div>
</template>

<script setup lang="ts">
import XLabel from '@/components/tasks/partials/Label.vue'
import User from '@/components/misc/User.vue'
import {useTemplateRef} from 'vue'
import type {Label, User as IUser} from '@/client/generated'
import type { AutocompleteItem } from './FilterAutocomplete'
import {useSuggestionList} from '@/composables/useSuggestionList'

interface Props {
	items: AutocompleteItem[]
	command: (item: AutocompleteItem) => void
	loading?: boolean
}

const props = defineProps<Props>()

const {selectedIndex, selectItem, onKeyDown} = useSuggestionList(props, useTemplateRef('list'))

defineExpose({
	onKeyDown,
})
</script>

<style lang="scss" scoped>
.filter-autocompletes {
	position: relative;
	border-radius: $radius;
	background: var(--white);
	color: var(--grey-900);
	overflow: hidden;
	font-size: 0.875rem;
	box-shadow: var(--shadow-md);
	border: 1px solid var(--grey-200);
	max-block-size: 12rem;
	overflow-y: auto;
}

.filter-autocomplete {
	display: flex;
	align-items: center;
	margin: 0;
	inline-size: 100%;
	text-align: start;
	background: transparent;
	color: inherit;
	border-radius: $radius;
	border: 0;
	padding: 0.375rem 0.5rem;
	transition: background-color $transition;
	cursor: pointer;

	&.is-selected,
	&:hover {
		background: var(--grey-100);
	}
}

.filter-autocomplete__content {
	display: flex;
	align-items: center;
	inline-size: 100%;
}

.filter-autocomplete__label {
	font-size: 0.75rem;
}

.filter-autocomplete__user {
	font-size: 0.875rem;
}

.filter-autocomplete__project {
	color: var(--grey-800);
	font-weight: 500;
}
</style>
