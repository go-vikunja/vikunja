<template>
	<Loading
		v-if="(isLoading && !ganttBars.length) || dayjsLanguageLoading"
		class="gantt-container"
	/>
	<div
		v-else
		ref="ganttContainer"
		class="gantt-container"
		role="application"
		:aria-label="$t('project.gantt.chartLabel')"
	>
		<div class="gantt-chart-wrapper">
			<GanttTimelineHeader
				:timeline-data="timelineData"
				:day-width-pixels="dayWidthPixels"
			/>

			<GanttVerticalGridLines
				:timeline-data="timelineData"
				:total-width="totalWidth"
				:height="totalHeight"
				:day-width-pixels="dayWidthPixels"
			/>

			<div
				class="gantt-rows-container"
				role="grid"
				tabindex="0"
				:aria-rowcount="ganttBars.length"
				:aria-colcount="timelineData.length"
			>
				<!-- Group background bands for parent-child visual grouping -->
				<div
					v-for="(band, bandIndex) in parentGroupBands"
					:key="`band-${bandIndex}`"
					class="gantt-group-band"
					:style="{
						top: `${band.startIndex * ROW_HEIGHT}px`,
						height: `${(band.endIndex - band.startIndex + 1) * ROW_HEIGHT}px`,
						left: `${band.left}px`,
						width: `${band.width}px`,
					}"
				/>
				<div class="gantt-rows">
					<div
						v-for="(bar, index) in ganttBars"
						:key="bar.id"
						class="gantt-row"
						role="row"
						tabindex="-1"
						@keydown.space.prevent
					>
						<GanttRowBars
							:bar="bar"
							:x="barPositions.get(Number(bar.id))!.x"
							:width="barPositions.get(Number(bar.id))!.width"
							:total-width="totalWidth"
							:date-from-date="dateFromDate"
							:date-to-date="dateToDate"
							:row-id="`row-${index}`"
							:is-collapsed="collapsedTaskIds.has(Number(bar.id))"
							@barPointerDown="handleBarPointerDown"
							@startResize="dragBar"
							@moveBar="moveBar"
							@openTask="openTask"
							@toggleCollapse="toggleCollapse(Number(bar.id))"
						/>
					</div>
				</div>
				<GanttRelationArrows
					v-if="relationArrows.length > 0"
					:arrows="relationArrows"
					:width="totalWidth"
					:height="totalHeight"
					:row-height="ROW_HEIGHT"
				/>
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {computed, ref, watch, toRefs, nextTick, onMounted, onBeforeUnmount, onUnmounted} from 'vue'
import {useRouter} from 'vue-router'
import dayjs from 'dayjs'
import {useDayjsLanguageSync} from '@/i18n/useDayjsLanguageSync'

import {getHexColor} from '@/helpers/task'
import {buildGanttTaskTree, type GanttTaskTreeNode} from '@/helpers/ganttTaskTree'
import {buildRelationArrows, type GanttBarPosition, type GanttArrow} from '@/helpers/ganttRelationArrows'

import type {Task as ITask} from '@/client/generated'
import type {TaskResponse} from '@/client/queries/tasks'
type ITaskPartialWithId = ITask & Required<Pick<ITask, 'id'>>
import type {DateISO} from '@/types/DateISO'
import type {GanttFilters} from '@/views/project/helpers/useGanttFilters'
import {useProjects} from '@/composables/useProjects'

import GanttRowBars, {type GanttBarModel, type GanttBarDateType} from '@/components/gantt/GanttRowBars.vue'
import GanttVerticalGridLines from '@/components/gantt/GanttVerticalGridLines.vue'
import GanttTimelineHeader from '@/components/gantt/GanttTimelineHeader.vue'
import GanttRelationArrows from '@/components/gantt/GanttRelationArrows.vue'
import Loading from '@/components/misc/Loading.vue'

import {getCalendarDayDiff, getNaturalDayCount, roundToNaturalDayBoundary} from '@/helpers/time/roundToNaturalDayBoundary'

const props = withDefaults(defineProps<{
	isLoading: boolean,
	filters: GanttFilters,
	includeSubprojects?: boolean,
	tasks: Map<number, TaskResponse>,
	defaultTaskStartDate: DateISO
	defaultTaskEndDate: DateISO
}>(), {
	includeSubprojects: false,
})

const emit = defineEmits<{
  (e: 'update:task', task: ITaskPartialWithId): void
}>()

const DAY_WIDTH_PIXELS_MIN = 30
const dayWidthPixels = ref(0)
let resizeObserver: ResizeObserver | undefined

const {tasks, filters} = toRefs(props)
const projectList = useProjects()

const dayjsLanguageLoading = useDayjsLanguageSync(dayjs)
const ganttContainer = ref<HTMLElement | null>(null)
const router = useRouter()

const dragState = ref<{
	barId: string
	days: number
	edge?: 'start' | 'end'
} | null>(null)

const dateFromDate = computed(() => dayjs(filters.value.dateFrom).startOf('day').toDate())
const dateToDate = computed(() => dayjs(filters.value.dateTo).endOf('day').toDate())

function getTimelineDayCount(): number {
	return getCalendarDayDiff(dateFromDate.value, dateToDate.value) + 1
}

const totalWidth = computed(() => {
	return getTimelineDayCount() * dayWidthPixels.value
})

const timelineData = computed(() => {
	const dates: Date[] = []
	const currentDate = new Date(dateFromDate.value)
	
	while (currentDate <= dateToDate.value) {
		dates.push(new Date(currentDate))
		currentDate.setDate(currentDate.getDate() + 1)
	}
	
	return dates
})

const ganttBars = ref<GanttBarModel[]>([])

// Hierarchy state
const collapsedTaskIds = ref(new Set<number>())
const allNodes = ref<GanttTaskTreeNode[]>([])

const visibleNodes = computed(() => {
	const result: GanttTaskTreeNode[] = []
	const hiddenParents = new Set<number>()

	for (const node of allNodes.value) {
		const parents = node.task.related_tasks.parenttask ?? []
		const isHidden = parents.some(p =>
			collapsedTaskIds.value.has(p.id) || hiddenParents.has(p.id),
		)

		if (isHidden) {
			hiddenParents.add(node.task.id)
			continue
		}

		result.push(node)
	}

	return result
})

// Map hidden tasks to their visible ancestor for arrow re-routing
const hiddenToAncestor = computed(() => {
	const map = new Map<number, number>()
	const hiddenParents = new Set<number>()

	for (const node of allNodes.value) {
		const parents = node.task.related_tasks.parenttask ?? []
		const collapsedParent = parents.find(p =>
			collapsedTaskIds.value.has(p.id),
		)

		if (collapsedParent && tasks.value.has(collapsedParent.id)) {
			map.set(node.task.id, collapsedParent.id)
			hiddenParents.add(node.task.id)
		} else {
			const hiddenAncestor = parents.find(p => hiddenParents.has(p.id))
			if (hiddenAncestor) {
				const ancestorTarget = map.get(hiddenAncestor.id) ?? hiddenAncestor.id
				map.set(node.task.id, ancestorTarget)
				hiddenParents.add(node.task.id)
			}
		}
	}

	return map
})

function toggleCollapse(taskId: number) {
	const newSet = new Set(collapsedTaskIds.value)
	if (newSet.has(taskId)) {
		newSet.delete(taskId)
	} else {
		newSet.add(taskId)
	}
	collapsedTaskIds.value = newSet
}

function getRoundedDate(value: string | Date | undefined, fallback: Date | string, isStart: boolean) {
	return roundToNaturalDayBoundary(value ? new Date(value) : new Date(fallback), isStart)
}

function getTaskProjectTitle(task: ITask): string | undefined {
	if (!props.includeSubprojects) {
		return undefined
	}

	const isProjectContext = filters.value.projectId > 0
	if (isProjectContext && task.project_id === filters.value.projectId) {
		return undefined
	}

	return task.project_id ? projectList.projects[task.project_id]?.title : undefined
}

function transformTaskToGanttBar(node: GanttTaskTreeNode): GanttBarModel {
	const t = node.task
	const DEFAULT_SPAN_DAYS = 7

	// Use derived dates for dateless parents
	const effectiveEndDate = parseDateOrNull(t.end_date)
		|| parseDateOrNull(t.due_date)
		|| (node.hasDerivedDates ? node.derivedEndDate : null)
	const effectiveStartDate = parseDateOrNull(t.start_date) || (node.hasDerivedDates ? node.derivedStartDate : null)

	let startDate: Date
	let endDate: Date
	let dateType: GanttBarDateType

	if (effectiveStartDate && effectiveEndDate) {
		startDate = getRoundedDate(effectiveStartDate, effectiveStartDate, true)
		endDate = getRoundedDate(effectiveEndDate, effectiveEndDate, false)
		dateType = 'both'
	} else if (effectiveStartDate && !effectiveEndDate) {
		startDate = getRoundedDate(effectiveStartDate, effectiveStartDate, true)
		const defaultEnd = new Date(startDate)
		defaultEnd.setDate(defaultEnd.getDate() + DEFAULT_SPAN_DAYS)
		endDate = getRoundedDate(defaultEnd, defaultEnd, false)
		dateType = 'startOnly'
	} else if (!effectiveStartDate && effectiveEndDate) {
		endDate = getRoundedDate(effectiveEndDate, effectiveEndDate, false)
		const defaultStart = new Date(endDate)
		defaultStart.setDate(defaultStart.getDate() - DEFAULT_SPAN_DAYS)
		startDate = getRoundedDate(defaultStart, defaultStart, true)
		dateType = 'endOnly'
	} else {
		startDate = getRoundedDate(undefined, props.defaultTaskStartDate, true)
		endDate = getRoundedDate(undefined, props.defaultTaskEndDate, false)
		dateType = 'both'
	}

	const taskColor = getHexColor(t.hex_color)

	return {
		id: String(t.id),
		start: startDate,
		end: endDate,
		meta: {
			label: t.title,
			projectTitle: getTaskProjectTitle(t),
			color: taskColor,
			hasActualDates: Boolean(
				parseDateOrNull(t.start_date)
				&& (parseDateOrNull(t.end_date) || parseDateOrNull(t.due_date)),
			),
			dateType,
			isDone: t.done,
			isParent: node.isParent,
			hasDerivedDates: node.hasDerivedDates,
			indentLevel: node.indentLevel,
		},
	}
}

function updateDayWidthPixels() {
	const node = ganttContainer.value
	if (!node) return

	const rect = node.getBoundingClientRect()
	const styles = window.getComputedStyle(node)

	const marginLeft = parseFloat(styles.marginLeft) || 0
	const marginRight = parseFloat(styles.marginRight) || 0

	// max width without overflow
	const maxWidth = rect.width - marginLeft - marginRight

	const dayCount = getTimelineDayCount()

	dayWidthPixels.value = Math.max(
		maxWidth / dayCount,
		DAY_WIDTH_PIXELS_MIN,
	)
}

// The container only exists once loading finished, so measure and observe when the element appears
// instead of on mount - otherwise the day width stays 0 until the next window resize.
watch(ganttContainer, el => {
	resizeObserver?.disconnect()
	resizeObserver = undefined

	if (!el) {
		return
	}

	updateDayWidthPixels()
	resizeObserver = new ResizeObserver(updateDayWidthPixels)
	resizeObserver.observe(el)
}, {flush: 'post', immediate: true})

onMounted(() => window.addEventListener('resize', updateDayWidthPixels))

onBeforeUnmount(() => {
	resizeObserver?.disconnect()
	window.removeEventListener('resize', updateDayWidthPixels)
})

watch(
	[dateFromDate, dateToDate],
	async () => {
		await nextTick()
		updateDayWidthPixels()
	},
	{flush: 'post'},
)

// Build the task tree when tasks change
watch(
	[tasks, filters],
	() => {
		allNodes.value = buildGanttTaskTree(tasks.value)
	},
	{deep: true, immediate: true},
)

// Derive bars from visible nodes
watch(
	[visibleNodes, filters],
	() => {
		const bars: GanttBarModel[] = []

		visibleNodes.value.forEach(node => {
			const bar = transformTaskToGanttBar(node)

			// Check if task is visible in the current date range
			const hasAnyDate = Boolean(
				parseDateOrNull(node.task.start_date)
				|| parseDateOrNull(node.task.end_date)
				|| parseDateOrNull(node.task.due_date)
				|| node.hasDerivedDates,
			)
			if (!filters.value.showTasksWithoutDates && !hasAnyDate) {
				return
			}
			if (bar.start > dateToDate.value || bar.end < dateFromDate.value) {
				return
			}

			bars.push(bar)
		})

		ganttBars.value = bars
	},
	{deep: true, immediate: true},
)

const ROW_HEIGHT = 40

const barPositions = computed(() => {
	const positions = new Map<number, GanttBarPosition>()
	const ds = dragState.value
	const dragPixelOffset = ds ? ds.days * dayWidthPixels.value : 0

	ganttBars.value.forEach((bar, rowIndex) => {
		const taskId = Number(bar.id)
		let x = computeBarX(bar.start)
		let width = computeBarWidth(bar)
		const y = rowIndex * ROW_HEIGHT + ROW_HEIGHT / 2

		// Apply drag/resize offset for the active bar
		if (ds && bar.id === ds.barId && dragPixelOffset !== 0) {
			if (ds.edge === 'end') {
				width += dragPixelOffset
			} else {
				x += dragPixelOffset
			}
			if (ds.edge === 'start') {
				width -= dragPixelOffset
			}
		}

		positions.set(taskId, {x, y, width, rowIndex})
	})

	return positions
})

function computeBarX(date: Date): number {
	return getCalendarDayDiff(dateFromDate.value, date) * dayWidthPixels.value
}

function computeBarWidth(bar: GanttBarModel): number {
	return getNaturalDayCount(bar.start, bar.end) * dayWidthPixels.value
}

// Compute relation arrows
const relationArrows = computed<GanttArrow[]>(() => {
	return buildRelationArrows(tasks.value, barPositions.value, hiddenToAncestor.value)
})

const totalHeight = computed(() => ganttBars.value.length * ROW_HEIGHT)

// Compute parent-child group bands for visual grouping background
const GROUP_BAND_PADDING = 12

const parentGroupBands = computed(() => {
	const bands: Array<{ startIndex: number; endIndex: number; left: number; width: number }> = []
	const bars = ganttBars.value
	const positions = barPositions.value

	for (let i = 0; i < bars.length; i++) {
		const bar = bars[i]
		if (!bar.meta?.isParent) continue

		const parentLevel = bar.meta.indentLevel ?? 0
		let endIndex = i

		// Find last consecutive child with deeper indent
		for (let j = i + 1; j < bars.length; j++) {
			const childLevel = bars[j].meta?.indentLevel ?? 0
			if (childLevel <= parentLevel) break
			endIndex = j
		}

		// Only create a band if there are actual children visible
		if (endIndex > i) {
			// Compute horizontal extent from bar positions
			let minX = Infinity
			let maxX = -Infinity

			for (let k = i; k <= endIndex; k++) {
				const {x, width} = positions.get(Number(bars[k].id))!
				minX = Math.min(minX, x)
				maxX = Math.max(maxX, x + width)
			}

			bands.push({
				startIndex: i,
				endIndex,
				left: minX - GROUP_BAND_PADDING,
				width: maxX - minX + GROUP_BAND_PADDING * 2,
			})
		}
	}

	return bands
})

function shiftDates(bar: GanttBarModel, days: number, edge?: 'start' | 'end') {
	const start = new Date(bar.start)
	const end = new Date(bar.end)
	if (edge !== 'end') {
		start.setDate(start.getDate() + days)
	}
	if (edge !== 'start') {
		end.setDate(end.getDate() + days)
	}
	return {start, end}
}

function moveBar(bar: GanttBarModel, days: number, edge?: 'start' | 'end') {
	const {start, end} = shiftDates(bar, days, edge)
	if (edge && start >= end) {
		return
	}

	// The next key press has to continue from here, even while this one is being saved.
	bar.start = start
	bar.end = end
	updateGanttTask(bar.id, start, end)
}

function updateGanttTask(id: string, newStart: Date, newEnd: Date) {
	const task = tasks.value.get(Number(id))
	if (!task) return

	const update: ITaskPartialWithId = {
		id: Number(id),
	}

	const hasStartDate = Boolean(parseDateOrNull(task.start_date))
	const hasEndDate = Boolean(parseDateOrNull(task.end_date))
	const hasDueDate = Boolean(parseDateOrNull(task.due_date))

	if (hasStartDate && hasEndDate) {
		// Both dates exist — update both
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
		update.end_date = roundToNaturalDayBoundary(newEnd).toISOString()
	} else if (hasStartDate && !hasEndDate && hasDueDate) {
		// startDate + dueDate (no endDate) — treat as fully dated
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
		update.due_date = roundToNaturalDayBoundary(newEnd).toISOString()
	} else if (hasStartDate && !hasEndDate) {
		// startOnly — only update startDate, don't persist the synthetic end
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
	} else if (!hasStartDate && (hasEndDate || hasDueDate)) {
		// endOnly / dueOnly — only update the end side
		if (hasEndDate) {
			update.end_date = roundToNaturalDayBoundary(newEnd).toISOString()
		}
		if (hasDueDate) {
			update.due_date = roundToNaturalDayBoundary(newEnd).toISOString()
		}
	} else {
		// No dates at all — update both (existing behavior for dateless tasks)
		update.start_date = roundToNaturalDayBoundary(newStart, true).toISOString()
		update.end_date = roundToNaturalDayBoundary(newEnd).toISOString()
	}

	emit('update:task', update)
}

function openTask(bar: GanttBarModel) {
	router.push({
		name: 'task.detail',
		params: {id: bar.id},
		state: {backdropView: router.currentRoute.value.fullPath},
	})
}

let stopTracking = () => {}

function trackPointer(onMove: (event: PointerEvent) => void, onEnd = () => {}) {
	function stop() {
		document.removeEventListener('pointermove', onMove)
		document.removeEventListener('pointerup', end)
	}
	function end() {
		stop()
		onEnd()
	}

	document.addEventListener('pointermove', onMove)
	document.addEventListener('pointerup', end)
	stopTracking = stop
	return stop
}

const DOUBLE_CLICK_THRESHOLD_MS = 500
const DRAG_THRESHOLD_PIXELS = 5

let lastClickTime = 0

function handleBarPointerDown(bar: GanttBarModel, event: PointerEvent) {
	const slider = (event.target as Element).closest<SVGElement>('[role="slider"]')
	setTimeout(() => slider?.focus({preventScroll: true}))

	const currentTime = Date.now()
	if (currentTime - lastClickTime < DOUBLE_CLICK_THRESHOLD_MS) {
		openTask(bar)
		lastClickTime = 0
		return
	}
	lastClickTime = currentTime

	const stop = trackPointer(({clientX, clientY}) => {
		const distance = Math.max(Math.abs(clientX - event.clientX), Math.abs(clientY - event.clientY))
		if (distance > DRAG_THRESHOLD_PIXELS) {
			stop()
			dragBar(bar, event)
		}
	})
}

function dragBar(bar: GanttBarModel, event: PointerEvent, edge?: 'start' | 'end') {
	const barElement = (event.target as Element).closest('[role="slider"]')!.querySelector<SVGElement>('.gantt-bar')!
	const styles = [document.body.style, barElement.style]
	styles.forEach(style => style.setProperty('cursor', edge ? 'col-resize' : 'grabbing', 'important'))

	dragState.value = {
		barId: bar.id,
		days: 0,
		edge,
	}
	const state = dragState.value

	trackPointer(({clientX}) => {
		const days = Math.round((clientX - event.clientX) / dayWidthPixels.value)
		const {start, end} = shiftDates(bar, days, edge)
		if (!edge || start < end) {
			state.days = days
		}
	}, () => {
		styles.forEach(style => style.removeProperty('cursor'))
		dragState.value = null
		if (state.days !== 0) {
			const {start, end} = shiftDates(bar, state.days, edge)
			updateGanttTask(bar.id, start, end)
		}
	})
}

onUnmounted(() => {
	stopTracking()
	document.body.style.removeProperty('cursor')
})
</script>

<style scoped lang="scss">
.gantt-container {
	overflow-x: auto;
	min-inline-size: 100%;
}

.gantt-chart-wrapper {
	inline-size: max-content;
	min-inline-size: 100%;
	position: relative;
}

.gantt-rows-container {
	position: relative;
}

.gantt-group-band {
	position: absolute;
	background: hsla(var(--primary-h), var(--primary-s), var(--primary-l), 0.06);
	border: 1px solid hsla(var(--primary-h), var(--primary-s), var(--primary-l), 0.12);
	border-radius: 6px;
	pointer-events: none;
	z-index: 1;
}

.gantt-rows {
	position: relative;
	z-index: 2;
}

.gantt-row {
	position: relative;
	min-block-size: 40px;
	background: hsla(var(--white-h), var(--white-s), var(--white-l), .15);

	&:nth-child(even) {
		background: hsla(var(--grey-100-hsl), .5);
	}
}
</style>
