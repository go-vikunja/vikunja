<template>
	<svg
		class="gantt-row-bars"
		:width="totalWidth"
		height="40"
		xmlns="http://www.w3.org/2000/svg"
		role="img"
		:aria-label="$t('project.gantt.taskBarsForRow', { rowId })"
	>
		<g
			role="slider"
			tabindex="0"
			:aria-valuemin="dateFromDate.valueOf()"
			:aria-valuemax="dateToDate.valueOf()"
			:aria-valuenow="bar.start.valueOf()"
			:aria-valuetext="`${bar.start.toLocaleString()} – ${bar.end.toLocaleString()}`"
			:aria-label="bar.meta?.label
				? $t('project.gantt.taskAriaLabel', { task: bar.meta.label })
				: $t('project.gantt.taskAriaLabelById', { id: bar.id })"
			@keydown="onKeyDown"
			@keydown.enter.prevent="emit('openTask', bar)"
		>
			<!-- Gradient definitions for partial-date bars -->
			<defs v-if="bar.meta?.dateType === 'startOnly' || bar.meta?.dateType === 'endOnly'">
				<linearGradient
					:id="`gradient-${bar.id}`"
					x1="0"
					y1="0"
					x2="1"
					y2="0"
				>
					<stop
						v-if="bar.meta?.dateType === 'endOnly'"
						offset="0%"
						:stop-color="getBarFill(bar)"
						stop-opacity="0"
					/>
					<stop
						v-if="bar.meta?.dateType === 'endOnly'"
						offset="40%"
						:stop-color="getBarFill(bar)"
						stop-opacity="1"
					/>
					<stop
						v-if="bar.meta?.dateType === 'startOnly'"
						offset="60%"
						:stop-color="getBarFill(bar)"
						stop-opacity="1"
					/>
					<stop
						v-if="bar.meta?.dateType === 'startOnly'"
						offset="100%"
						:stop-color="getBarFill(bar)"
						stop-opacity="0"
					/>
				</linearGradient>
			</defs>

			<!-- Main bar (regular task) -->
			<rect
				v-if="!bar.meta?.isParent"
				v-tooltip="getBarTooltip(bar)"
				:x="x"
				:y="4"
				:width="width"
				:height="32"
				:rx="4"
				:fill="getBarFillAttr(bar)"
				:opacity="bar.meta?.isDone ? 0.5 : 1"
				:stroke="getBarStroke(bar)"
				:stroke-width="getBarStrokeWidth(bar)"
				:stroke-dasharray="isDateless(bar) ? '5,5' : 'none'"
				class="gantt-bar"
				role="button"
				:aria-label="getBarAriaLabel(bar)"
				@pointerdown="handleBarPointerDown(bar, $event)"
			/>

			<!-- Parent summary bar (full height with diamond endpoints) -->
			<g
				v-if="bar.meta?.isParent"
				v-tooltip="getBarTooltip(bar)"
				class="gantt-bar gantt-parent-bar"
				role="button"
				:aria-label="getBarAriaLabel(bar)"
				@pointerdown="handleBarPointerDown(bar, $event)"
			>
				<rect
					:x="x"
					:y="4"
					:width="width"
					:height="32"
					:rx="4"
					:fill="getBarFillAttr(bar)"
					:opacity="bar.meta?.isDone ? 0.5 : 1"
					:stroke="getBarStroke(bar)"
					:stroke-width="getBarStrokeWidth(bar)"
					:stroke-dasharray="bar.meta?.hasDerivedDates ? '4,2' : 'none'"
				/>
				<!-- Left diamond -->
				<polygon
					:points="getDiamondPoints(x)"
					:fill="getParentDiamondFill(bar)"
					:stroke="getBarFillAttr(bar)"
					stroke-width="1"
					:opacity="bar.meta?.isDone ? 0.5 : 1"
				/>
				<!-- Right diamond -->
				<polygon
					:points="getDiamondPoints(x + width)"
					:fill="getParentDiamondFill(bar)"
					:stroke="getBarFillAttr(bar)"
					stroke-width="1"
					:opacity="bar.meta?.isDone ? 0.5 : 1"
				/>
			</g>

			<!-- Left resize handle (hidden for endOnly bars) -->
			<rect
				v-if="bar.meta?.dateType !== 'endOnly'"
				:x="x - RESIZE_HANDLE_OFFSET"
				:y="4"
				:width="6"
				:height="32"
				:rx="3"
				fill="var(--white)"
				stroke="var(--primary)"
				stroke-width="1"
				class="gantt-resize-handle gantt-resize-left"
				role="button"
				:aria-label="$t('project.gantt.resizeStartDate', { task: bar.meta?.label || bar.id })"
				@pointerdown="startResize(bar, 'start', $event)"
			/>

			<!-- Right resize handle (hidden for startOnly bars) -->
			<rect
				v-if="bar.meta?.dateType !== 'startOnly'"
				:x="x + width - RESIZE_HANDLE_OFFSET"
				:y="4"
				:width="6"
				:height="32"
				:rx="3"
				fill="var(--white)"
				stroke="var(--primary)"
				stroke-width="1"
				class="gantt-resize-handle gantt-resize-right"
				role="button"
				:aria-label="$t('project.gantt.resizeEndDate', { task: bar.meta?.label || bar.id })"
				@pointerdown="startResize(bar, 'end', $event)"
			/>

			<!-- Task label with clipping -->
			<defs>
				<clipPath :id="`clip-${bar.id}`">
					<rect
						:x="x + 2"
						:y="4"
						:width="width - 4"
						:height="32"
						:rx="4"
					/>
				</clipPath>
			</defs>
			<text
				:x="getBarTextX(bar)"
				:y="24"
				:text-anchor="bar.meta?.dateType === 'endOnly' ? 'end' : 'start'"
				class="gantt-bar-text"
				:fill="getBarTextColor(bar)"
				:text-decoration="bar.meta?.isDone ? 'line-through' : 'none'"
				:clip-path="`url(#clip-${bar.id})`"
				aria-hidden="true"
			>
				{{ bar.meta?.label || bar.id }}<tspan
					v-if="bar.meta?.projectTitle"
					class="gantt-bar-project"
					dx="6"
				>{{ bar.meta.projectTitle }}</tspan>
			</text>
		</g>

		<!-- Collapse/expand chevron for parent tasks — rendered after bars so it paints on top -->
		<g
			v-if="bar.meta?.isParent"
			class="gantt-collapse-toggle"
			:transform="`translate(${Math.max(0, x - 14)}, 14)`"
			role="button"
			:aria-label="isCollapsed
				? $t('project.gantt.expandGroup', { task: bar.meta?.label || '' })
				: $t('project.gantt.collapseGroup', { task: bar.meta?.label || '' })"
			tabindex="0"
			@pointerdown.stop="emit('toggleCollapse')"
			@keydown.enter.stop="emit('toggleCollapse')"
		>
			<rect
				x="-2"
				y="-2"
				width="14"
				height="14"
				fill="transparent"
			/>
			<polygon
				v-if="isCollapsed"
				points="2,0 10,5 2,10"
				fill="var(--grey-500)"
			/>
			<polygon
				v-else
				points="0,2 10,2 5,10"
				fill="var(--grey-500)"
			/>
		</g>
	</svg>
</template>

<script setup lang="ts">
import {useI18n} from 'vue-i18n'

import {getTextColor, LIGHT} from '@/helpers/color/getTextColor'

export type GanttBarDateType = 'both' | 'startOnly' | 'endOnly'

export interface GanttBarModel {
	id: string
	start: Date
	end: Date
	meta?: {
		label?: string
		projectTitle?: string
		color?: string
		hasActualDates?: boolean
		dateType?: GanttBarDateType
		isDone?: boolean
		isParent?: boolean
		hasDerivedDates?: boolean
		indentLevel?: number
	}
}

const props = defineProps<{
	bar: GanttBarModel
	x: number
	width: number
	totalWidth: number
	dateFromDate: Date
	dateToDate: Date
	rowId: string
	isCollapsed: boolean
}>()

const emit = defineEmits<{
	(e: 'barPointerDown', bar: GanttBarModel, event: PointerEvent): void
	(e: 'startResize', bar: GanttBarModel, edge: 'start' | 'end', event: PointerEvent): void
	(e: 'moveBar', bar: GanttBarModel, days: number, edge?: 'start' | 'end'): void
	(e: 'openTask', bar: GanttBarModel): void
	(e: 'toggleCollapse'): void
}>()

const {t} = useI18n({useScope: 'global'})

const RESIZE_HANDLE_OFFSET = 3
const LABEL_PADDING = 8

let measureCtx: CanvasRenderingContext2D | null | undefined
function measureLabel(text: string): number {
	if (measureCtx === undefined) {
		measureCtx = document.createElement('canvas').getContext('2d')
		if (measureCtx) {
			const rootFontSize = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16
			// Must match .gantt-bar-text font-size
			measureCtx.font = `${rootFontSize * 0.85}px ${getComputedStyle(document.body).fontFamily}`
		}
	}
	return measureCtx ? measureCtx.measureText(text).width : text.length * 8
}

// Tooltip only for bars too narrow to show their full label
function getBarTooltip(bar: GanttBarModel): string | undefined {
	const label = bar.meta?.label || bar.id
	if (measureLabel(label) + LABEL_PADDING * 2 <= props.width) {
		return undefined
	}
	return label
}

function getBarTextX(bar: GanttBarModel) {
	if (bar.meta?.dateType === 'endOnly') {
		return props.x + props.width - 8
	}
	// When the bar starts before the visible range, clamp text to the left edge
	// so the title remains visible within the visible portion of the bar.
	return Math.max(props.x + 8, 8)
}

// Diamond endpoint helpers for parent summary bars
const DIAMOND_SIZE = 5

function getDiamondPoints(x: number): string {
	const cy = 20 // vertical center of the bar
	return `${x - DIAMOND_SIZE},${cy} ${x},${cy - DIAMOND_SIZE} ${x + DIAMOND_SIZE},${cy} ${x},${cy + DIAMOND_SIZE}`
}

function getParentDiamondFill(bar: GanttBarModel): string {
	// Use a darker shade for contrast on the full-height bar
	if (bar.meta?.color) {
		return 'var(--white)'
	}
	return 'var(--white)'
}

function isPartialDate(bar: GanttBarModel) {
	return bar.meta?.dateType === 'startOnly' || bar.meta?.dateType === 'endOnly'
}

function isDateless(bar: GanttBarModel) {
	return !bar.meta?.hasActualDates && !isPartialDate(bar)
}

function getBarFill(bar: GanttBarModel) {
	// Partial dates still have "actual" dates on one side — use the task color
	if (isPartialDate(bar)) {
		if (bar.meta?.color) {
			return bar.meta.color
		}
		return 'var(--primary)'
	}

	if (bar.meta?.hasActualDates) {
		if (bar.meta?.color) {
			return bar.meta.color
		}
		return 'var(--primary)'
	}

	return 'var(--grey-100)'
}

function getBarFillAttr(bar: GanttBarModel): string {
	if (isPartialDate(bar)) {
		return `url(#gradient-${bar.id})`
	}
	return getBarFill(bar)
}

function getBarStroke(bar: GanttBarModel) {
	if (isDateless(bar)) {
		return 'var(--grey-300)' // Gray for dashed border
	}
	return 'none'
}

function getBarStrokeWidth(bar: GanttBarModel) {
	if (isDateless(bar)) {
		return '2'
	}
	return '0'
}

function getBarTextColor(bar: GanttBarModel) {
	if (isDateless(bar)) {
		return 'var(--grey-800)'
	}

	if (bar.meta?.color) {
		return getTextColor(bar.meta.color)
	}

	return LIGHT
}

function getBarAriaLabel(bar: GanttBarModel): string {
	const task = bar.meta?.label || bar.id
	const startDate = bar.start.toLocaleDateString()
	const endDate = bar.end.toLocaleDateString()

	let dateType: string
	if (bar.meta?.dateType === 'startOnly') {
		dateType = t('project.gantt.partialDatesStart')
	} else if (bar.meta?.dateType === 'endOnly') {
		dateType = t('project.gantt.partialDatesEnd')
	} else if (bar.meta?.hasActualDates) {
		dateType = t('project.gantt.scheduledDates')
	} else {
		dateType = t('project.gantt.estimatedDates')
	}

	return t('project.gantt.taskBarLabel', {task, startDate, endDate, dateType})
}

function onKeyDown(event: KeyboardEvent) {
	if (event.code !== 'ArrowLeft' && event.code !== 'ArrowRight') {
		return
	}
	event.preventDefault()

	const direction = event.code === 'ArrowRight' ? 1 : -1
	if (event.shiftKey || event.ctrlKey) {
		// shift grows the bar on the side of the arrow, ctrl shrinks it there
		emit('moveBar', props.bar, event.shiftKey ? direction : -direction, direction === 1 ? 'end' : 'start')
	} else {
		emit('moveBar', props.bar, direction)
	}
}

function handleBarPointerDown(bar: GanttBarModel, event: PointerEvent) {
	emit('barPointerDown', bar, event)
}

function startResize(bar: GanttBarModel, edge: 'start' | 'end', event: PointerEvent) {
	emit('startResize', bar, edge, event)
}
</script>

<style scoped lang="scss">
.gantt-row-bars {
	position: absolute;
	inset-block-start: 0;
	inset-inline-start: 0;
	pointer-events: none;
	z-index: 4;

	.gantt-bar {
		cursor: grab;
		pointer-events: all;

		&:hover {
			opacity: 0.8;
		}

		&:active {
			cursor: grabbing;
		}
	}
}

.gantt-collapse-toggle {
	pointer-events: all;
	cursor: pointer;

	&:hover polygon {
		fill: var(--grey-700);
	}

	&:focus {
		outline: none;

		polygon {
			fill: var(--primary);
		}
	}
}

.gantt-bar-text {
	font-size: .85rem;
	pointer-events: none;
	user-select: none;
}

.gantt-bar-project {
	font-size: .9em;
	opacity: .75;
}

.gantt-parent-bar {
	cursor: grab;
	pointer-events: all;
}

.gantt-resize-handle {
	cursor: col-resize !important;
	opacity: 0;
	transition: opacity 0.2s ease;
	pointer-events: all; // Ensure they receive pointer events
}

// Show resize handles on bar hover
g:hover .gantt-resize-handle {
	opacity: 0.8;

	&:hover {
		opacity: 1;
		cursor: inherit; // Use the specific cursor defined above
	}
}

// Focus styles for task bars
g[role="slider"]:focus {
	outline: none; // Remove default browser outline
	
	.gantt-bar {
		stroke: var(--primary) !important;
		stroke-width: 3 !important;
	}
}
</style>
