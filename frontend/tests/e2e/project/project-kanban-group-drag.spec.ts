import type {APIRequestContext, Page} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {BucketFactory} from '../../factories/bucket'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {TaskFactory} from '../../factories/task'
import {TaskBucketFactory} from '../../factories/task_buckets'
import {TaskPositionFactory} from '../../factories/task_positions'
import {workerApiRootUrl} from '../../support/apiUrl'

const BACKLOG = 1
const DOING = 2
const REVIEW = 3
const DONE = 4

// Board order, id order and the order cards are selected in all differ, so no test passes with the wrong one.
const ALPHA = 5
const BRAVO = 2
const CHARLIE = 9
const DELTA = 4
const ECHO = 7
const FOXTROT = 1
const GOLF = 8
const HOTEL = 3
const INDIA = 6

const CARDS = [
	{id: ALPHA, title: 'Alpha', bucket: BACKLOG, position: 100},
	{id: BRAVO, title: 'Bravo', bucket: BACKLOG, position: 250},
	{id: CHARLIE, title: 'Charlie', bucket: BACKLOG, position: 300},
	{id: DELTA, title: 'Delta', bucket: BACKLOG, position: 700},
	{id: ECHO, title: 'Echo', bucket: DOING, position: 120},
	{id: FOXTROT, title: 'Foxtrot', bucket: DOING, position: 250},
	{id: GOLF, title: 'Golf', bucket: REVIEW, position: 100},
	{id: HOTEL, title: 'Hotel', bucket: REVIEW, position: 250},
	{id: INDIA, title: 'India', bucket: REVIEW, position: 300},
]

const WEEK = 7 * 86_400_000

type Layout = Record<number, number[]>

const START: Layout = {
	[BACKLOG]: [ALPHA, BRAVO, CHARLIE, DELTA],
	[DOING]: [ECHO, FOXTROT],
	[REVIEW]: [GOLF, HOTEL, INDIA],
	[DONE]: [],
}

const bucket = (page: Page, id: number) => page.locator(`.kanban .bucket[data-bucket-id="${id}"]`)
const card = (page: Page, id: number) => page.locator(`li.task-item[data-task-id="${id}"]`)

async function seedBoard({limits = {}, positions = {}, hiddenByFilter = [], repeating}: {
	limits?: Record<number, number>
	positions?: Record<number, number>
	hiddenByFilter?: number[]
	repeating?: {id: number, dueDate: Date}
} = {}) {
	await ProjectFactory.create(2, {title: (i: number) => ['Source project', 'Target project'][i - 1]})
	await ProjectViewFactory.create(1, {
		id: 4,
		project_id: 1,
		view_kind: 3,
		bucket_configuration_mode: 1,
		default_bucket_id: BACKLOG,
		done_bucket_id: DONE,
	})
	await ProjectViewFactory.create(1, {id: 5, project_id: 2}, false)
	await BucketFactory.create(4, {
		title: (i: number) => ['Backlog', 'Doing', 'Review', 'Done'][i - 1],
		project_view_id: 4,
		position: (i: number) => i * 100,
		limit: (i: number) => limits[i] ?? 0,
	})
	await TaskFactory.create(CARDS.length, {
		id: (i: number) => CARDS[i - 1].id,
		title: (i: number) => CARDS[i - 1].title,
		priority: (i: number) => hiddenByFilter.includes(CARDS[i - 1].id) ? 1 : 4,
		repeat_after: (i: number) => CARDS[i - 1].id === repeating?.id ? WEEK / 1000 : 0,
		due_date: (i: number) => CARDS[i - 1].id === repeating?.id ? repeating.dueDate.toISOString() : null,
	})
	await TaskBucketFactory.create(CARDS.length, {
		task_id: (i: number) => CARDS[i - 1].id,
		bucket_id: (i: number) => CARDS[i - 1].bucket,
		project_view_id: 4,
	})
	await TaskPositionFactory.create(CARDS.length, {
		task_id: (i: number) => CARDS[i - 1].id,
		project_view_id: 4,
		position: (i: number) => positions[CARDS[i - 1].id] ?? CARDS[i - 1].position,
	})
}

const shownLayout = (page: Page): Promise<Layout> => page.locator('.kanban .bucket[data-bucket-id]').evaluateAll(
	buckets => Object.fromEntries(buckets.map(el => [
		Number((el as HTMLElement).dataset.bucketId),
		Array.from(el.querySelectorAll<HTMLElement>('li.task-item'), item => Number(item.dataset.taskId)),
	])),
)

const expectShown = (page: Page, layout: Layout) => expect.poll(() => shownLayout(page)).toEqual(layout)

async function getFromApi(apiContext: APIRequestContext, userToken: string, path: string) {
	const response = await apiContext.get(`${workerApiRootUrl()}/api/v2${path}`, {
		headers: {Authorization: `Bearer ${userToken}`},
	})
	expect(response.ok()).toBe(true)
	return response.json()
}

const fetchTask = (apiContext: APIRequestContext, userToken: string, id: number) =>
	getFromApi(apiContext, userToken, `/tasks/${id}`)

async function storedLayout(apiContext: APIRequestContext, userToken: string): Promise<Layout> {
	const {items} = await getFromApi(apiContext, userToken, '/projects/1/views/4/buckets/tasks')
	return Object.fromEntries(items.map((item: {id: number, tasks?: {id: number}[] | null}) =>
		[item.id, (item.tasks ?? []).map(({id}) => id)]))
}

async function openBoard(page: Page) {
	await page.goto('/projects/1/4')
	await expectShown(page, START)
}

async function select(page: Page, ids: number[]) {
	for (const id of ids) {
		await card(page, id).locator('.task-id').click({modifiers: ['ControlOrMeta']})
	}
	await expectSelected(page, ids)
}

async function expectSelected(page: Page, ids: number[]) {
	await expect.poll(() => page.locator('li.task-item.is-selected').evaluateAll(
		items => items.map(item => Number((item as HTMLElement).dataset.taskId)).sort(),
	)).toEqual([...ids].sort())
	await expect(page.getByRole('region', {name: 'Edit selected tasks'}).getByRole('status'))
		.toHaveText(ids.length === 1 ? '1 task selected' : `${ids.length} tasks selected`)
}

type Write = {request: string, body: {
	task_ids?: number[]
	bucket_move?: {bucket_id: number, after_task_id?: number}
	fields?: string[]
	values?: Record<string, unknown>
}}

// Chromium only exposes the body of the client's Request objects to an intercepted request.
async function recordWrites(page: Page) {
	const writes: Write[] = []
	await page.route(/\/api\/v2\/(tasks|projects)\//, route => {
		const request = route.request()
		if (request.method() !== 'GET') {
			const path = new URL(request.url()).pathname.split('/api/v2')[1]
			writes.push({request: `${request.method()} ${path}`, body: request.postDataJSON()})
		}
		return route.continue()
	})
	return writes
}

function expectOneGroupMove(writes: Write[], {taskIds, to, after = 0}: {taskIds: number[], to: number, after?: number}) {
	expect(writes.map(({request}) => request)).toEqual(['PUT /tasks/bulk'])
	const {task_ids, bucket_move, fields} = writes[0].body
	expect(task_ids).toEqual(taskIds)
	expect(bucket_move?.bucket_id).toBe(to)
	expect(bucket_move?.after_task_id ?? 0).toBe(after)
	expect(fields ?? []).toEqual([])
}

const waitForBulk = (page: Page) => page.waitForResponse(response =>
	new URL(response.url()).pathname.endsWith('/tasks/bulk') && response.request().method() === 'PUT')

async function pointOn(page: Page, id: number, half: 'upper' | 'lower' = 'upper') {
	const box = (await card(page, id).boundingBox())!
	return {x: box.x + box.width / 2, y: box.y + box.height * (half === 'upper' ? .25 : .75)}
}

async function pickUp(page: Page, id: number) {
	const {x, y} = await pointOn(page, id)
	await page.mouse.move(x, y)
	await page.mouse.down()
	await page.mouse.move(x + 8, y + 4, {steps: 4})
	await expect(page.locator('.kanban.is-dragging')).toBeVisible()
}

// Sortable inserts a card from another list above or below the target by the half the pointer is on, but swaps
// within a list on either half, so aim until the card is there.
async function dragTo(page: Page, id: number, {to, after}: {to: number, after?: number}) {
	await expect.poll(async () => {
		// Sortable swaps the dragged card with one still sliding under the pointer, and can't pick a sliding card up.
		if (await page.locator('li.task-item[style*="transition"]').count() > 0) return false
		const order = (await shownLayout(page))[to]
		const slot = after === undefined ? 0 : order.filter(item => item !== id).indexOf(after) + 1
		const current = order.indexOf(id)
		if (current === slot) return true

		const over = order[slot] ?? order[order.length - 1]
		const list = (await bucket(page, to).locator('.tasks').boundingBox())!
		const {x, y} = over === undefined
			? {x: list.x + list.width / 2, y: list.y + 10}
			: await pointOn(page, over, order[slot] === undefined || (current !== -1 && current < slot) ? 'lower' : 'upper')
		await page.mouse.move(x, y, {steps: 10})
		await page.mouse.move(x + 1, y + 1)
		return false
	}, {
		message: `card ${id} reaches its slot in bucket ${to}`,
		intervals: [50],
	}).toBe(true)
}

async function drop(page: Page) {
	await page.mouse.up()
	await expect(page.locator('.kanban.is-dragging')).toHaveCount(0)
}

const cardOpacity = (page: Page, id: number) => card(page, id).locator('.kanban-card')
	.evaluate(el => Number(getComputedStyle(el).opacity) * Number(getComputedStyle(el.closest('li')!).opacity))

test.describe('Dragging selected cards on the kanban board', () => {
	// Wide enough to show every bucket, so the board never scrolls during a drag.
	test.use({viewport: {width: 2100, height: 900}})

	test('Cards from two buckets land between two cards of a third in board order', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [FOXTROT, CHARLIE, ALPHA])
		const writes = await recordWrites(page)

		await pickUp(page, CHARLIE)
		await dragTo(page, CHARLIE, {to: REVIEW, after: GOLF})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const moved = {
			...START,
			[BACKLOG]: [BRAVO, DELTA],
			[DOING]: [ECHO],
			[REVIEW]: [GOLF, ALPHA, CHARLIE, FOXTROT, HOTEL, INDIA],
		}
		await expectShown(page, moved)
		await expectSelected(page, [ALPHA, CHARLIE, FOXTROT])
		expect(await storedLayout(apiContext, userToken)).toEqual(moved)

		await page.reload()
		await expectShown(page, moved)
		expectOneGroupMove(writes, {taskIds: [ALPHA, CHARLIE, FOXTROT], to: REVIEW, after: GOLF})
	})

	test('A group can be dropped at the top of a bucket', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [ECHO, BRAVO])
		const writes = await recordWrites(page)

		await pickUp(page, ECHO)
		await dragTo(page, ECHO, {to: REVIEW})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const moved = {
			...START,
			[BACKLOG]: [ALPHA, CHARLIE, DELTA],
			[DOING]: [FOXTROT],
			[REVIEW]: [BRAVO, ECHO, GOLF, HOTEL, INDIA],
		}
		await expectShown(page, moved)
		await expectSelected(page, [BRAVO, ECHO])
		expect(await storedLayout(apiContext, userToken)).toEqual(moved)

		await page.reload()
		await expectShown(page, moved)
		expectOneGroupMove(writes, {taskIds: [BRAVO, ECHO], to: REVIEW})
	})

	test('A group reorders within its bucket, below another selected card', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [CHARLIE, ALPHA])
		const writes = await recordWrites(page)

		await pickUp(page, ALPHA)
		await dragTo(page, ALPHA, {to: BACKLOG, after: CHARLIE})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const reordered = {...START, [BACKLOG]: [BRAVO, ALPHA, CHARLIE, DELTA]}
		await expectShown(page, reordered)
		await expectSelected(page, [ALPHA, CHARLIE])
		expect(await storedLayout(apiContext, userToken)).toEqual(reordered)

		await page.reload()
		await expectShown(page, reordered)
		expectOneGroupMove(writes, {taskIds: [ALPHA, CHARLIE], to: BACKLOG, after: BRAVO})
	})

	test('A group that exactly fills a bucket up to its limit is accepted', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard({limits: {[REVIEW]: 5}})
		await openBoard(page)
		await select(page, [ALPHA, ECHO])

		await pickUp(page, ECHO)
		await dragTo(page, ECHO, {to: REVIEW, after: HOTEL})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const moved = {
			...START,
			[BACKLOG]: [BRAVO, CHARLIE, DELTA],
			[DOING]: [FOXTROT],
			[REVIEW]: [GOLF, HOTEL, ALPHA, ECHO, INDIA],
		}
		await expectShown(page, moved)
		await expect(bucket(page, REVIEW).locator('.bucket-header .limit')).toContainText('5/5')
		expect(await storedLayout(apiContext, userToken)).toEqual(moved)
	})

	test('A bucket with room for only a part of the group refuses all of it', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard({limits: {[REVIEW]: 4}})
		await openBoard(page)
		await select(page, [ALPHA, ECHO])
		const writes = await recordWrites(page)

		// Echo is next to the first card of Review: the pointer crosses no other bucket.
		await pickUp(page, ECHO)
		for (const id of START[REVIEW]) {
			const {x, y} = await pointOn(page, id)
			await page.mouse.move(x, y, {steps: 10})
			expect(await shownLayout(page)).toEqual(START)
		}
		await drop(page)

		await expectShown(page, START)
		await expectSelected(page, [ALPHA, ECHO])
		expect(await storedLayout(apiContext, userToken)).toEqual(START)
		await page.reload()
		await expectShown(page, START)
		expect(writes).toEqual([])
	})

	test('A bucket without room refuses a group dropped back into it after visiting another bucket', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard({limits: {[DOING]: 3}})
		await openBoard(page)
		await select(page, [CHARLIE, ECHO, ALPHA])
		const writes = await recordWrites(page)

		await pickUp(page, ECHO)
		await dragTo(page, ECHO, {to: REVIEW, after: GOLF})
		await dragTo(page, ECHO, {to: DOING, after: FOXTROT})
		await drop(page)

		await expectShown(page, START)
		await expectSelected(page, [ALPHA, CHARLIE, ECHO])
		expect(await storedLayout(apiContext, userToken)).toEqual(START)
		await page.reload()
		await expectShown(page, START)
		expect(writes).toEqual([])
	})

	test('On a filtered board a group lands directly after the card above it', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard({hiddenByFilter: [BRAVO, HOTEL, ECHO]})
		await page.goto('/projects/1/4?filter=priority%20>=%204')
		const visible = {
			...START,
			[BACKLOG]: [ALPHA, CHARLIE, DELTA],
			[DOING]: [FOXTROT],
			[REVIEW]: [GOLF, INDIA],
		}
		await expectShown(page, visible)
		await select(page, [FOXTROT, ALPHA])
		const writes = await recordWrites(page)

		await pickUp(page, FOXTROT)
		await dragTo(page, FOXTROT, {to: REVIEW, after: GOLF})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const moved = {...visible, [BACKLOG]: [CHARLIE, DELTA], [DOING]: [], [REVIEW]: [GOLF, ALPHA, FOXTROT, INDIA]}
		await expectShown(page, moved)
		await expectSelected(page, [ALPHA, FOXTROT])
		await page.reload()
		await expectShown(page, moved)

		const unfiltered = {
			...START,
			[BACKLOG]: [BRAVO, CHARLIE, DELTA],
			[DOING]: [ECHO],
			[REVIEW]: [GOLF, ALPHA, FOXTROT, HOTEL, INDIA],
		}
		await page.goto('/projects/1/4')
		await expectShown(page, unfiltered)
		expect(await storedLayout(apiContext, userToken)).toEqual(unfiltered)
		expectOneGroupMove(writes, {taskIds: [ALPHA, FOXTROT], to: REVIEW, after: GOLF})
	})

	test('A failed move puts every card back', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [ALPHA, CHARLIE, FOXTROT])
		let fail!: () => void
		const failure = new Promise<void>(resolve => { fail = resolve })
		await page.route('**/api/v2/tasks/bulk', async route => {
			await failure
			await route.fulfill({
				status: 500,
				contentType: 'application/json',
				body: JSON.stringify({title: 'Internal Server Error', status: 500}),
			})
		})

		await pickUp(page, FOXTROT)
		await dragTo(page, FOXTROT, {to: REVIEW, after: HOTEL})
		await drop(page)
		await expectShown(page, {
			...START,
			[BACKLOG]: [BRAVO, DELTA],
			[DOING]: [ECHO],
			[REVIEW]: [GOLF, HOTEL, ALPHA, CHARLIE, FOXTROT, INDIA],
		})

		fail()
		await expect(page.locator('.global-notification .vue-notification.error')).toBeVisible()
		await expectShown(page, START)
		await expectSelected(page, [ALPHA, CHARLIE, FOXTROT])
		expect(await storedLayout(apiContext, userToken)).toEqual(START)
	})

	test('A group dropped on a sidebar project moves there', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [FOXTROT, CHARLIE, ALPHA])
		const writes = await recordWrites(page)

		await pickUp(page, FOXTROT)
		const target = (await page.locator('li[data-project-id="2"] .list-menu-link').boundingBox())!
		await page.mouse.move(target.x + target.width / 2, target.y + target.height / 2, {steps: 20})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const remaining = {...START, [BACKLOG]: [BRAVO, DELTA], [DOING]: [ECHO]}
		await expectShown(page, remaining)
		expect(await storedLayout(apiContext, userToken)).toEqual(remaining)
		for (const {id} of CARDS) {
			const {project_id} = await fetchTask(apiContext, userToken, id)
			expect(project_id, `project of task ${id}`).toBe([ALPHA, CHARLIE, FOXTROT].includes(id) ? 2 : 1)
		}

		await page.reload()
		await expectShown(page, remaining)
		expect(writes.map(({request}) => request)).toEqual(['PUT /tasks/bulk'])
		expect([...writes[0].body.task_ids!].sort()).toEqual([FOXTROT, ALPHA, CHARLIE])
		expect(writes[0].body.fields).toEqual(['project_id'])
		expect(writes[0].body.values?.project_id).toBe(2)
	})

	test('Dragging an unselected card moves only that one', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [ALPHA, FOXTROT])
		const writes = await recordWrites(page)

		await pickUp(page, CHARLIE)
		await dragTo(page, CHARLIE, {to: REVIEW, after: GOLF})
		await expect(page.locator('li.task-item.is-drag-mate')).toHaveCount(0)
		await expect(card(page, CHARLIE)).not.toHaveAttribute('data-drag-count')
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const moved = {
			...START,
			[BACKLOG]: [ALPHA, BRAVO, DELTA],
			[REVIEW]: [GOLF, CHARLIE, HOTEL, INDIA],
		}
		await expectShown(page, moved)
		await expectSelected(page, [ALPHA, FOXTROT])
		expect(await storedLayout(apiContext, userToken)).toEqual(moved)

		await page.reload()
		await expectShown(page, moved)
		expectOneGroupMove(writes, {taskIds: [CHARLIE], to: REVIEW, after: GOLF})
	})

	test('A card lands where it is dropped after the server renumbered the positions', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		// No room above Golf: a card dropped there makes the server renumber the whole view.
		await seedBoard({positions: {[GOLF]: 0.012}})
		await openBoard(page)

		await pickUp(page, CHARLIE)
		await dragTo(page, CHARLIE, {to: REVIEW})
		await drop(page)
		await expect.poll(async () => {
			const {items} = await getFromApi(apiContext, userToken, '/projects/1/views/4/buckets/tasks')
			return items[2].tasks.find(({id}: {id: number}) => id === GOLF).position
		}).toBeGreaterThan(1000)
		await expectShown(page, {
			...START,
			[BACKLOG]: [ALPHA, BRAVO, DELTA],
			[REVIEW]: [CHARLIE, GOLF, HOTEL, INDIA],
		})

		await pickUp(page, BRAVO)
		await dragTo(page, BRAVO, {to: REVIEW, after: INDIA})
		await drop(page)
		const moved = {
			...START,
			[BACKLOG]: [ALPHA, DELTA],
			[REVIEW]: [CHARLIE, GOLF, HOTEL, INDIA, BRAVO],
		}
		await expect.poll(() => storedLayout(apiContext, userToken)).toEqual(moved)
		await expectShown(page, moved)
	})

	test('An unselected card can be reordered within a full bucket', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard({limits: {[DOING]: 2}})
		await openBoard(page)

		await pickUp(page, ECHO)
		await dragTo(page, ECHO, {to: DOING, after: FOXTROT})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const reordered = {...START, [DOING]: [FOXTROT, ECHO]}
		await expectShown(page, reordered)
		expect(await storedLayout(apiContext, userToken)).toEqual(reordered)
	})

	test('A group dropped in the done bucket is done, a repeating task returns to the default bucket', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const dueDate = new Date(Date.now() + 86_400_000)
		dueDate.setMilliseconds(0)
		await seedBoard({repeating: {id: ECHO, dueDate}})
		await openBoard(page)
		await select(page, [GOLF, ECHO, BRAVO])
		const writes = await recordWrites(page)

		await pickUp(page, GOLF)
		await dragTo(page, GOLF, {to: DONE})
		const bulk = waitForBulk(page)
		await drop(page)
		expect((await bulk).ok()).toBe(true)

		const moved = {
			...START,
			[BACKLOG]: [ALPHA, ECHO, CHARLIE, DELTA],
			[DOING]: [FOXTROT],
			[REVIEW]: [HOTEL, INDIA],
			[DONE]: [BRAVO, GOLF],
		}
		await expectShown(page, moved)
		await expectSelected(page, [BRAVO, ECHO, GOLF])
		expect(await storedLayout(apiContext, userToken)).toEqual(moved)
		for (const {id} of CARDS) {
			const {done} = await fetchTask(apiContext, userToken, id)
			expect(done, `done state of task ${id}`).toBe([BRAVO, GOLF].includes(id))
		}
		const repeated = await fetchTask(apiContext, userToken, ECHO)
		expect(new Date(repeated.due_date).getTime()).toBe(dueDate.getTime() + WEEK)

		await page.reload()
		await expectShown(page, moved)
		expectOneGroupMove(writes, {taskIds: [BRAVO, ECHO, GOLF], to: DONE})
	})

	test('The other selected cards are dimmed and counted while dragging', async ({authenticatedPage: page}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [FOXTROT, ALPHA, CHARLIE])
		// The browser takes the drag image right after dragstart.
		const dragImage = await page.evaluateHandle(() => ({
			value: new Promise<{count?: string, isCountShown: boolean}>(resolve => window.addEventListener('dragstart', event => {
				const item = (event.target as HTMLElement).closest<HTMLElement>('li.task-item')!
				resolve({
					count: item.dataset.dragCount,
					isCountShown: ['::before', '::after'].some(pseudo =>
						!['none', 'normal', '""'].includes(getComputedStyle(item, pseudo).content)),
				})
			}, {once: true})),
		}))

		await pickUp(page, CHARLIE)
		await dragTo(page, CHARLIE, {to: REVIEW, after: GOLF})
		expect(await dragImage.evaluate(({value}) => value)).toEqual({count: '3', isCountShown: true})
		for (const {id} of CARDS) {
			if ([ALPHA, FOXTROT].includes(id)) {
				await expect(card(page, id)).toHaveClass(/(^|\s)is-drag-mate(\s|$)/)
				await expect.poll(() => cardOpacity(page, id)).toBeLessThan(1)
			} else {
				await expect(card(page, id)).not.toHaveClass(/(^|\s)is-drag-mate(\s|$)/)
			}
		}
		expect(await cardOpacity(page, BRAVO)).toBe(1)

		await dragTo(page, CHARLIE, {to: BACKLOG, after: BRAVO})
		await drop(page)
		await expect(page.locator('li.task-item.is-drag-mate')).toHaveCount(0)
		await expect.poll(() => cardOpacity(page, ALPHA)).toBe(1)
	})

	test('Dropping a group where it was picked up changes nothing', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard()
		await openBoard(page)
		await select(page, [FOXTROT, BRAVO])
		const writes = await recordWrites(page)

		await pickUp(page, BRAVO)
		await dragTo(page, BRAVO, {to: REVIEW, after: GOLF})
		await dragTo(page, BRAVO, {to: BACKLOG, after: ALPHA})
		await drop(page)

		await expectShown(page, START)
		await expectSelected(page, [BRAVO, FOXTROT])
		expect(await storedLayout(apiContext, userToken)).toEqual(START)
		await page.reload()
		await expectShown(page, START)
		expect(writes).toEqual([])
	})
})
