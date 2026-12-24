<template>
	<nav
		v-if="totalPages > 1"
		aria-label="pagination"
		class="pagination is-centered p-4"
		role="navigation"
	>
		<PaginationItem
			variant="previous"
			:disabled="currentPage <= 1"
			v-bind="pageTarget(currentPage - 1)"
		>
			{{ $t('misc.previous') }}
		</PaginationItem>
		<PaginationItem
			variant="next"
			:disabled="currentPage >= totalPages"
			v-bind="pageTarget(currentPage + 1)"
		>
			{{ $t('misc.next') }}
		</PaginationItem>
		<ul class="pagination-list">
			<li
				v-for="(p, i) in pages"
				:key="`page-${i}`"
			>
				<span
					v-if="p.isEllipsis"
					class="pagination-ellipsis"
				>&hellip;</span>
				<PaginationItem
					v-else
					variant="link"
					:is-current="p.number === currentPage"
					:aria-label="'Goto page ' + p.number"
					v-bind="pageTarget(p.number)"
				>
					{{ p.number }}
				</PaginationItem>
			</li>
		</ul>
	</nav>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import {useRoute} from 'vue-router'

import PaginationItem from '@/components/misc/PaginationItem.vue'

interface PaginationPage {
	number: number
	isEllipsis: boolean
}

const props = withDefaults(defineProps<{
	totalPages: number,
	currentPage: number,
	/** Without a listener, the pages are links that set the `page` query parameter. */
	onPageChanged?: (page: number) => void,
}>(), {
	onPageChanged: undefined,
})

const route = useRoute()

function pageTarget(page: number) {
	const {onPageChanged} = props
	if (onPageChanged) {
		return {onClick: () => onPageChanged(page)}
	}

	return {
		to: {
			name: route.name,
			params: route.params,
			query: {...route.query, page},
		},
	}
}

function createPagination(totalPages: number, currentPage: number): PaginationPage[] {
	const pages: PaginationPage[] = []
	for (let i = 0; i < totalPages; i++) {
		if (
			i > 0 &&
			(i + 1) < totalPages &&
			((i + 1) > currentPage + 1 || (i + 1) < currentPage - 1)
		) {
			const prevPage = pages[i - 1]
			if (prevPage && !prevPage.isEllipsis) {
				pages.push({
					number: 0,
					isEllipsis: true,
				})
			}
			continue
		}

		pages.push({
			number: i + 1,
			isEllipsis: false,
		})
	}
	return pages
}

const pages = computed(() => createPagination(props.totalPages, props.currentPage))
</script>

<style lang="scss" scoped>
.pagination {
	align-items: center;
	display: flex;
	font-size: $size-normal;
	justify-content: center;
	margin: -0.25rem;
	padding-block-end: 1rem;
	text-align: center;
}

.pagination-list {
	align-items: center;
	display: flex;
	flex-wrap: wrap;
	justify-content: center;
	text-align: center;

	&, & li {
		margin-block-start: 0;
	}

	li {
		list-style: none;
	}
}

.pagination-ellipsis {
	appearance: none;
	align-items: center;
	border: 1px solid transparent;
	border-radius: $radius;
	box-shadow: none;
	display: inline-flex;
	font-size: 1em;
	block-size: 2.5em;
	justify-content: center;
	line-height: 1.5;
	margin: 0.25rem;
	padding: calc(0.5em - 1px) 0.5em;
	position: relative;
	text-align: center;
	vertical-align: top;

	-webkit-touch-callout: none;
	user-select: none;

	color: var(--grey-light);
	pointer-events: none;
}

@media screen and (max-width: $tablet - 1px) {
	.pagination {
		flex-wrap: wrap;
	}

	.pagination-list li {
		flex-grow: 1;
		flex-shrink: 1;
	}
}

@media screen and (min-width: $tablet), print {
	.pagination-list {
		flex-grow: 1;
		flex-shrink: 1;
	}

	.pagination-ellipsis {
		margin-block: 0;
	}

	.pagination {
		justify-content: space-between;
		margin-block: 0;

		&.is-centered {
			.pagination-list {
				justify-content: center;
				order: 2;
			}
		}
	}
}
</style>
