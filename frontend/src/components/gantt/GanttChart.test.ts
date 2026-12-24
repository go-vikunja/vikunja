import {describe, it, expect, vi, beforeEach, afterEach} from 'vitest'
import {enableAutoUnmount, mount, type VueWrapper} from '@vue/test-utils'
import {nextTick} from 'vue'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {createPinia} from 'pinia'
import dayjs from 'dayjs'

import GanttChart from './GanttChart.vue'
import GanttTimelineHeader from './GanttTimelineHeader.vue'
import en from '@/i18n/lang/en.json'
import {i18n as globalI18n} from '@/i18n'
import type {Task} from '@/client/generated'
import {normalizeTask, type TaskResponse} from '@/client/queries/tasks'
import type {GanttFilters} from '@/views/project/helpers/useGanttFilters'

enableAutoUnmount(afterEach)

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

// the dayjs locale sync reads the app-wide i18n instance, not the one installed on the wrapper
globalI18n.global.locale.value = 'en'
const router = createRouter({history: createMemoryHistory(), routes: [{path: '/', component: {template: '<div/>'}}]})

const FILTERS: GanttFilters = {
	projectId: 1,
	viewId: 1,
	dateFrom: '2026-08-01T00:00:00.000Z',
	dateTo: '2026-10-01T00:00:00.000Z',
	showTasksWithoutDates: false,
}

function mountChart(isLoading: boolean) {
	return mount(GanttChart, {
		shallow: true,
		props: {
			isLoading,
			filters: FILTERS,
			tasks: new Map<number, TaskResponse>(),
			defaultTaskStartDate: FILTERS.dateFrom,
			defaultTaskEndDate: FILTERS.dateTo,
		},
		global: {
			plugins: [i18n, router, createPinia()],
		},
	})
}

describe('GanttChart.vue', () => {
	it('measures the day width once the chart replaces the loading state', async () => {
		const wrapper = mountChart(true)
		expect(wrapper.findComponent(GanttTimelineHeader).exists()).toBe(false)

		await wrapper.setProps({isLoading: false})

		expect(wrapper.findComponent(GanttTimelineHeader).props('dayWidthPixels')).toBeGreaterThan(0)
	})
})

describe('GanttChart.vue bars', () => {
	// happy-dom has no layout, so every day gets the minimum width.
	const DAY = 30
	const START_X = 500

	const august = (day: number, hour = 9) => new Date(2026, 7, day, hour).toISOString()
	const startOf = (day: number) => dayjs(august(day)).startOf('day').toISOString()
	const endOf = (day: number) => dayjs(august(day)).endOf('day').toISOString()

	const undated = (id: number, fields: Partial<Task> = {}) => normalizeTask({
		id,
		title: `Task ${id}`,
		project_id: 1,
		...fields,
	})
	const task = (id: number, fields: Partial<Task> = {}) => undated(id, {
		start_date: august(10),
		end_date: august(15, 17),
		...fields,
	})

	let chart: VueWrapper

	async function mountTasks(...tasks: TaskResponse[]) {
		chart = mount(GanttChart, {
			attachTo: document.body,
			props: {
				isLoading: false,
				filters: {
					...FILTERS,
					dateFrom: august(1),
					dateTo: august(31),
					showTasksWithoutDates: true,
				},
				tasks: new Map(tasks.map(item => [item.id, item])),
				defaultTaskStartDate: august(20),
				defaultTaskEndDate: august(27, 23),
			},
			global: {
				plugins: [i18n, router, createPinia()],
				directives: {tooltip: () => {}},
			},
		})
		await nextTick()
	}

	const row = (index = 0) => chart.findAll('.gantt-row-bars')[index]
	const bar = (index = 0) => row(index).get('.gantt-bar')
	const handle = (side: string, index = 0) => row(index).get(`.gantt-resize-${side}`)
	const slider = (index = 0) => row(index).get('[role="slider"]')

	// Days between the start of the timeline and the bar, and days the bar is wide.
	const position = (index = 0) => ['x', 'width'].map(name => Number(bar(index).attributes(name)) / DAY)

	function arrow() {
		const points = chart.get('.gantt-arrow').attributes('d')!.match(/-?[\d.]+/g)!.map(Number)
		return [...points.slice(0, 2), ...points.slice(-2)]
	}

	const saved = () => (chart.emitted<[Task]>('update:task') ?? []).map(([update]) => update)

	const update = (start: number, end: number) => ({
		id: 1,
		start_date: startOf(start),
		end_date: endOf(end),
	})

	async function pointer(target: EventTarget, type: string, clientX = START_X) {
		target.dispatchEvent(new PointerEvent(type, {
			clientX,
			bubbles: true,
			cancelable: true,
		}))
		await nextTick()
	}

	async function pull({element}: {element: Element}, days: number) {
		await pointer(element, 'pointerdown')
		await pointer(document, 'pointermove', START_X + Math.sign(days) * 10)
		await pointer(document, 'pointermove', START_X + days * DAY)
	}

	const release = () => pointer(document, 'pointerup')

	const press = (code: string, modifiers: KeyboardEventInit = {}, index = 0) => slider(index).trigger('keydown', {
		key: code,
		code,
		...modifiers,
	})

	const push = vi.spyOn(router, 'push').mockResolvedValue(undefined)

	beforeEach(() => push.mockClear())
	afterEach(() => vi.useRealTimers())

	describe('dragging', () => {
		it('moves the bar with the pointer and saves both dates on release', async () => {
			await mountTasks(task(1))
			expect(position()).toEqual([9, 6])

			await pull(bar(), 3)

			expect(position()).toEqual([12, 6])
			expect(document.body.style.cursor).toBe('grabbing')
			expect(saved()).toEqual([])

			await release()

			expect(saved()).toEqual([update(13, 18)])
			expect(position()).toEqual([12, 6])
			expect(document.body.style.cursor).toBe('')
			expect(push).not.toHaveBeenCalled()
		})

		it('works on a parent task', async () => {
			const child = task(2, {related_tasks: {parenttask: [task(1)]}})
			await mountTasks(task(1, {related_tasks: {subtask: [child]}}), child)

			await pull(row().get('.gantt-bar rect'), -2)
			await release()

			expect(saved()).toEqual([update(8, 13)])
		})

		it('starts after more than five pixels', async () => {
			await mountTasks(task(1))

			await pointer(bar().element, 'pointerdown')
			await pointer(document, 'pointermove', START_X + 5)
			expect(document.body.style.cursor).toBe('')

			await pointer(document, 'pointermove', START_X + 6)
			expect(document.body.style.cursor).toBe('grabbing')
		})

		it('saves nothing when the bar is dropped where it was', async () => {
			await mountTasks(task(1))

			await pull(bar(), 3)
			await pointer(document, 'pointermove')
			await release()

			expect(saved()).toEqual([])
		})

		it('does not follow the pointer after a click', async () => {
			await mountTasks(task(1))

			await pointer(bar().element, 'pointerdown')
			await release()
			await pointer(document, 'pointermove', START_X + 10)
			await pointer(document, 'pointermove', START_X + 3 * DAY)
			await release()

			expect(saved()).toEqual([])
		})

		it.each([
			['press', () => pointer(bar().element, 'pointerdown')],
			['drag', () => pull(bar(), 3)],
		])('ends a %s when the chart goes away', async (_, start) => {
			await mountTasks(task(1))
			await start()

			chart.unmount()
			await pointer(document, 'pointermove', START_X + 10)

			expect(document.body.style.cursor).toBe('')
		})
	})

	describe('resizing', () => {
		it.each([
			['right', 2, [9, 8], update(10, 17)],
			['right', -2, [9, 4], update(10, 13)],
			['left', -2, [7, 8], update(8, 15)],
			['left', 2, [11, 4], update(12, 15)],
		])('draws and saves the dates after the %s edge moved by %i days', async (side, days, drawn, dates) => {
			await mountTasks(task(1))

			await pull(handle(side), days)
			expect(position()).toEqual(drawn)
			expect(document.body.style.cursor).toBe('col-resize')
			await release()

			expect(saved()).toEqual([dates])
			expect(document.body.style.cursor).toBe('')
		})

		it('draws the saved length of a task that starts and ends on the same morning', async () => {
			await mountTasks(task(1, {end_date: august(10, 11)}))

			await pull(handle('right'), 1)
			const preview = position()
			await release()
			await chart.setProps({tasks: new Map([[1, task(1, saved()[0])]])})

			expect(position()).toEqual(preview)
		})

		it.each([
			['right', -5, update(10, 10)],
			['left', 5, update(15, 15)],
		])('leaves one day when the %s edge is pulled past the other one', async (side, days, dates) => {
			await mountTasks(task(1))

			await pull(handle(side), days)
			await pointer(document, 'pointermove', START_X + 2 * days * DAY)
			await release()

			expect(saved()).toEqual([dates])
		})
	})

	it.each([
		['a start date', {start_date: august(10)}, ['left'], {start_date: startOf(12)}],
		['an end date', {end_date: august(15, 17)}, ['right'], {end_date: endOf(17)}],
		['a due date', {due_date: august(15, 17)}, ['right'], {due_date: endOf(17)}],
		['a start and a due date', {
			start_date: august(10),
			due_date: august(15, 17),
		}, ['left', 'right'], {
			start_date: startOf(12),
			due_date: endOf(17),
		}],
		['no dates', {}, ['left', 'right'], {
			start_date: startOf(22),
			end_date: endOf(29),
		}],
	])('saves only the matching dates of a task with %s', async (_, dates, sides, savedDates) => {
		await mountTasks(undated(1, dates))
		expect(row().findAll('.gantt-resize-handle').map(item => item.classes()))
			.toEqual(sides.map(side => ['gantt-resize-handle', `gantt-resize-${side}`]))

		await pull(bar(), 2)
		await release()

		expect(saved()).toEqual([{id: 1, ...savedDates}])
	})

	describe('clicking', () => {
		it('focuses the bar and opens nothing', async () => {
			await mountTasks(task(1), task(2))

			await pointer(bar(1).element, 'pointerdown')
			await release()

			await vi.waitFor(() => expect(document.activeElement).toBe(slider(1).element))
			expect(push).not.toHaveBeenCalled()
			expect(saved()).toEqual([])
		})

		it.each([
			[499, [{
				name: 'task.detail',
				params: {id: '2'},
				state: {backdropView: '/'},
			}]],
			[500, []],
		])('opens the task on a second click within half a second (%i ms)', async (delay, opened) => {
			vi.useFakeTimers({toFake: ['Date']})
			await mountTasks(task(1), task(2))

			await pointer(bar(1).element, 'pointerdown')
			await release()
			vi.setSystemTime(Date.now() + delay)
			await pointer(bar(1).element, 'pointerdown')
			await release()

			expect(push.mock.calls.flat()).toEqual(opened)
		})
	})

	describe('arrow keys', () => {
		it.each([
			['ArrowRight', {}, update(11, 16)],
			['ArrowLeft', {}, update(9, 14)],
			['ArrowRight', {shiftKey: true}, update(10, 16)],
			['ArrowLeft', {shiftKey: true}, update(9, 15)],
			['ArrowRight', {ctrlKey: true}, update(10, 14)],
			['ArrowLeft', {ctrlKey: true}, update(11, 15)],
		])('%s with %o', async (code, modifiers, dates) => {
			await mountTasks(task(1))

			await press(code, modifiers)

			expect(saved()).toEqual([dates])
		})

		it.each(['ArrowLeft', 'ArrowRight'])('ctrl and %s leave a bar of one day alone', async code => {
			await mountTasks(task(1, {end_date: august(10, 17)}))

			await press(code, {ctrlKey: true})

			expect(saved()).toEqual([])
		})

		it('add up while the first change is still being saved', async () => {
			await mountTasks(task(1))

			await press('ArrowRight')
			await press('ArrowRight')
			await press('ArrowRight', {shiftKey: true})

			expect(saved().at(-1)).toEqual(update(12, 18))
			expect(position()).toEqual([11, 7])
		})

		it('continue from the dates of a drag', async () => {
			await mountTasks(task(1))
			await pull(bar(), 3)
			await release()
			await chart.setProps({tasks: new Map([[1, task(1, saved()[0])]])})

			await press('ArrowRight')

			expect(saved().at(-1)).toEqual(update(14, 19))
		})
	})

	it.each(['ArrowLeft', 'ArrowRight', ' '])('does not scroll when %o is pressed on a bar', async key => {
		await mountTasks(task(1))
		const event = new KeyboardEvent('keydown', {
			key,
			code: key,
			bubbles: true,
			cancelable: true,
		})

		slider().element.dispatchEvent(event)

		expect(event.defaultPrevented).toBe(true)
	})

	it.each(['Tab', 'click'])('opens the task that got the focus by %s with enter', async cause => {
		await mountTasks(task(1), task(2))
		if (cause === 'click') {
			await pointer(bar(1).element, 'pointerdown')
			await release()
			await bar(1).trigger('click')
		}

		await press('Enter', {}, 1)

		expect(push.mock.calls.flat()).toEqual([expect.objectContaining({params: {id: '2'}})])
	})

	it('draws a band around a parent and its subtasks', async () => {
		const child = task(2, {
			end_date: august(20, 17),
			related_tasks: {parenttask: [task(1)]},
		})
		await mountTasks(task(1, {related_tasks: {subtask: [child]}}), child, task(3))

		expect(chart.findAll('.gantt-group-band').map(band => band.attributes('style')))
			.toEqual([`top: 0px; height: 80px; left: ${9 * DAY - 12}px; width: ${11 * DAY + 24}px;`])
	})

	describe('relation arrows', () => {
		it('follow the bars while they are dragged and resized', async () => {
			await mountTasks(
				task(1, {related_tasks: {blocking: [task(2)]}}),
				task(2, {
					start_date: august(20),
					end_date: august(22, 17),
				}),
			)
			expect(arrow()).toEqual([15 * DAY, 20, 19 * DAY, 60])

			await pull(bar(0), 2)
			expect(arrow()).toEqual([17 * DAY, 20, 19 * DAY, 60])
			await release()

			await pull(handle('right', 0), -1)
			expect(arrow()).toEqual([16 * DAY, 20, 19 * DAY, 60])
			await release()

			await pull(handle('left', 1), -1)
			expect(arrow()).toEqual([16 * DAY, 20, 18 * DAY, 60])
		})

		it('end at the parent while its subtasks are collapsed', async () => {
			const child = task(3, {
				start_date: august(20),
				end_date: august(22, 17),
				related_tasks: {parenttask: [task(2)]},
			})
			await mountTasks(
				task(1, {related_tasks: {blocking: [child]}}),
				task(2, {
					start_date: august(18),
					end_date: august(22, 17),
					related_tasks: {subtask: [child]},
				}),
				child,
			)
			expect(arrow()).toEqual([15 * DAY, 20, 19 * DAY, 100])

			const toggle = chart.get('.gantt-collapse-toggle')
			await toggle.trigger('pointerdown')
			expect(chart.findAll('.gantt-row-bars')).toHaveLength(2)
			expect(arrow()).toEqual([15 * DAY, 20, 17 * DAY, 60])

			await toggle.trigger('keydown', {key: 'Enter'})
			expect(chart.findAll('.gantt-row-bars')).toHaveLength(3)
			expect(push).not.toHaveBeenCalled()
		})
	})
})
