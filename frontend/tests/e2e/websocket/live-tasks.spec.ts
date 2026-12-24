import type {
	APIRequestContext,
	Page,
	WebSocketRoute,
} from '@playwright/test'
import {
	test as base,
	expect,
} from '../../support/fixtures'
import {login} from '../../support/authenticateUser'
import {clickTaskAction} from '../../support/taskDetail'
import {BucketFactory} from '../../factories/bucket'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {TaskBucketFactory} from '../../factories/task_buckets'
import {TaskPositionFactory} from '../../factories/task_positions'
import {UserFactory} from '../../factories/user'
import {UserProjectFactory} from '../../factories/users_project'
import {createDefaultViews} from '../project/prepareProjects'

const ACTOR_ID = 100
const SHARED = 1
const OTHER_SHARED = 2
const PRIVATE = 3
const LIST_VIEW = 1
const BOARD_VIEW = 4
const TASK = 1

// Refreshes start within 800 ms of what caused them.
const QUIET_MS = 1500
const MIN_REFRESH_INTERVAL_MS = 3000

type User = {
	id: number
	username: string
}

type Fixtures = {
	actor: {
		page: Page
		token: string
	}
	openPageAs: (user: User) => Promise<Page>
}

const test = base.extend<Fixtures>({
	openPageAs: async ({browser, baseURL, apiContext}, use) => {
		const pages: Page[] = []
		await use(async user => {
			const context = await browser.newContext({baseURL})
			const page = await context.newPage()
			pages.push(page)
			await login(page, apiContext, user)
			return page
		})
		for (const page of pages) await page.context().close()
	},

	actor: [async ({apiContext, currentUser, openPageAs}, use) => {
		const [user] = await UserFactory.create(1, {id: ACTOR_ID}, false)
		await createProjects(currentUser.id)
		const {token} = await login(null, apiContext, user)
		await use({
			page: await openPageAs(user),
			token,
		})
	}, {auto: true}],
})

async function createProjects(receiverId: number) {
	for (const [index, title] of ['Shared project', 'Other shared project', 'Private project'].entries()) {
		const id = index + 1
		await ProjectFactory.create(1, {
			id,
			title,
			owner_id: ACTOR_ID,
		}, false)
		const views = await createDefaultViews(id, index * 4 + 1)
		await BucketFactory.create(1, {
			id,
			project_view_id: views[3].id,
			created_by_id: ACTOR_ID,
		}, false)
		if (id === PRIVATE) continue
		await UserProjectFactory.create(1, {
			id,
			project_id: id,
			user_id: receiverId,
		}, false)
	}
	await TaskFactory.create(1, {
		id: TASK,
		title: 'Before',
		project_id: SHARED,
		created_by_id: ACTOR_ID,
	}, false)
	await TaskBucketFactory.create(1, {
		task_id: TASK,
		bucket_id: SHARED,
		project_view_id: BOARD_VIEW,
	}, false)
	for (const project_view_id of [LIST_VIEW, BOARD_VIEW]) {
		await TaskPositionFactory.create(1, {
			task_id: TASK,
			project_view_id,
			position: 100,
		}, false)
	}
}

function recordReads(page: Page): URL[] {
	const reads: URL[] = []
	page.on('request', request => {
		const url = new URL(request.url())
		if (request.method() === 'GET' && url.pathname.startsWith('/api/')) reads.push(url)
	})
	return reads
}

const pathsOf = (reads: URL[]) => reads.map(url => url.pathname)
const listReads = (reads: URL[], project: number) =>
	pathsOf(reads).filter(path => new RegExp(`^/api/v2/projects/${project}/views/\\d+/tasks$`).test(path))

async function settle(page: Page, reads: URL[]) {
	await expect(async () => {
		const before = reads.length
		await page.waitForTimeout(QUIET_MS)
		expect(reads.length).toBe(before)
	}).toPass({timeout: 20_000})
}

function recordScopeFrames(page: Page): string[] {
	const frames: string[] = []
	page.on('websocket', socket => socket.on('framesent', ({payload}) => {
		const {action, event} = JSON.parse(payload.toString())
		if (action === 'subscribe') frames.push(`+${event}`)
		if (action === 'unsubscribe') frames.push(`-${event}`)
	}))
	return frames
}

async function patchTask(apiContext: APIRequestContext, token: string, data: object) {
	const response = await apiContext.patch(`/api/v2/tasks/${TASK}`, {
		data,
		headers: {
			Authorization: `Bearer ${token}`,
			'Content-Type': 'application/merge-patch+json',
		},
	})
	expect(response.ok()).toBe(true)
}

async function moveOpenTask(page: Page, projectTitle: string) {
	await clickTaskAction(page, 'Move')
	const field = page.locator('.task-view .content.details .field .multiselect.control')
	await field.locator('.input-wrapper input').click()
	await field.locator('.input-wrapper input').pressSequentially(projectTitle, {delay: 20})
	const result = field.locator('.search-results').locator('> *').first()
	await expect(result).toContainText(projectTitle)
	await result.click()
	await expect(page.locator('.task-view nav.subtitle')).toContainText(projectTitle)
}

const listRows = (page: Page) => page.locator('.tasks .task')
const listPath = (project: number) => `/projects/${project}/${(project - 1) * 4 + 1}`
// The accessible name continues with "Shared with others".
const sidebarLink = (page: Page, name: string) => page.locator('.menu-container')
	.getByRole('link', {name: new RegExp(`^${name}`)})

test.describe('Live task updates', () => {
	test('a rename shows in the open task and its board without reading anything', async ({
		authenticatedPage: page,
		actor,
	}) => {
		const reads = recordReads(page)
		await page.goto(`/projects/${SHARED}/${BOARD_VIEW}`)
		const card = page.locator('.kanban .bucket .tasks .task')
		await expect(card).toContainText('Before')
		await card.click()
		const title = page.locator('.task-view h1.title.input')
		await expect(title).toHaveText('Before')
		await settle(page, reads)
		reads.length = 0

		await actor.page.goto(`/tasks/${TASK}`)
		const actorTitle = actor.page.locator('.task-view h1[contenteditable]')
		await expect(actorTitle).toHaveText('Before')
		await actorTitle.fill('After')
		await actorTitle.press('Enter')

		await expect(title).toHaveText('After')
		await expect(card).toContainText('After')
		await settle(page, reads)
		expect(pathsOf(reads)).toEqual([])

		await page.reload()
		await expect(title).toHaveText('After')
	})

	test('a move takes the task from one open project to the other', async ({
		authenticatedPage: source,
		openPageAs,
		currentUser,
		actor,
	}) => {
		const target = await openPageAs(currentUser)
		await source.goto(listPath(SHARED))
		await expect(listRows(source)).toHaveText([/Before/])
		const targetReads = recordReads(target)
		await target.goto(listPath(OTHER_SHARED))
		await expect(sidebarLink(target, 'Other shared project')).toBeVisible()
		await settle(target, targetReads)
		await expect(listRows(target)).toHaveCount(0)

		await actor.page.goto(`/tasks/${TASK}`)
		await moveOpenTask(actor.page, 'Other shared project')

		await expect(listRows(source)).toHaveCount(0)
		await expect(listRows(target)).toHaveText([/Before/])
		await source.reload()
		await expect(sidebarLink(source, 'Shared project')).toBeVisible()
		await expect(listRows(source)).toHaveCount(0)
		await target.reload()
		await expect(listRows(target)).toHaveText([/Before/])
	})

	test('a move to a project the viewer cannot read closes the open task', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
		actor,
	}) => {
		const reads = recordReads(page)
		await page.goto(`/tasks/${TASK}`)
		await expect(page.locator('.task-view h1.title.input')).toHaveText('Before')
		await settle(page, reads)

		await actor.page.goto(`/tasks/${TASK}`)
		await moveOpenTask(actor.page, 'Private project')

		await expect(page.getByRole('heading', {name: 'Not found'})).toBeVisible()
		await expect(page.locator('body')).not.toContainText('Private project')
		const stored = await apiContext.get(`/api/v2/tasks/${TASK}`, {headers: {Authorization: `Bearer ${userToken}`}})
		expect(stored.status()).toBe(403)
	})

	test('a revoked share removes the project and its tasks', async ({
		authenticatedPage: page,
		apiContext,
		currentUser,
		userToken,
		actor,
	}) => {
		const reads = recordReads(page)
		await page.goto(listPath(SHARED))
		await expect(listRows(page)).toHaveText([/Before/])
		await expect(sidebarLink(page, 'Shared project')).toBeVisible()
		await settle(page, reads)

		await actor.page.goto(`/projects/${SHARED}/settings/share`)
		const row = actor.page
			.getByRole('heading', {
				name: 'Shared with these users',
				exact: true,
			})
			.locator('..')
			.getByRole('row')
			.filter({hasText: currentUser.username})
		await row.getByRole('button', {name: 'Remove this user'}).click()
		await actor.page.getByRole('dialog', {name: 'Remove a user from the project'})
			.getByRole('button', {name: 'Do it!'}).click()
		await expect(row).toHaveCount(0)

		await expect(sidebarLink(page, 'Shared project')).toHaveCount(0)
		await expect(sidebarLink(page, 'Other shared project')).toBeVisible()
		await expect(listRows(page)).toHaveCount(0)
		const stored = await apiContext.get(`/api/v2/projects/${SHARED}`, {
			headers: {Authorization: `Bearer ${userToken}`},
		})
		expect(stored.status()).toBe(403)
	})

	test('a reconnect catches up on missed changes with one read', async ({
		authenticatedPage: page,
		apiContext,
		actor,
	}) => {
		let isReachable = true
		let connection: WebSocketRoute | undefined
		await page.routeWebSocket('**/api/v2/ws', socket => {
			if (!isReachable) {
				void socket.close()
				return
			}
			connection = socket
			socket.connectToServer()
		})
		const reads = recordReads(page)
		await page.goto(listPath(SHARED))
		await expect(listRows(page)).toHaveText([/Before/])
		await settle(page, reads)

		isReachable = false
		await connection!.close()
		reads.length = 0
		await patchTask(apiContext, actor.token, {title: 'After'})
		await settle(page, reads)
		await expect(listRows(page)).toHaveText([/Before/])
		expect(listReads(reads, SHARED)).toHaveLength(0)

		isReachable = true
		await expect(listRows(page)).toHaveText([/After/], {timeout: 30_000})
		await settle(page, reads)
		expect(listReads(reads, SHARED)).toHaveLength(1)
	})

	test('a change during the first fetch is not lost', async ({
		authenticatedPage: page,
		apiContext,
		actor,
	}) => {
		let answer = () => {}
		const mayAnswer = new Promise<void>(resolve => answer = resolve)
		let markRead = () => {}
		const wasRead = new Promise<void>(resolve => markRead = resolve)
		await page.route(`**/api/v2/projects/${SHARED}/views/${LIST_VIEW}/tasks*`, async route => {
			const response = await route.fetch()
			markRead()
			await mayAnswer
			await route.fulfill({response})
		}, {times: 1})
		const changed = page.waitForEvent('websocket').then(socket => socket.waitForEvent('framereceived', {
			predicate: ({payload}) => JSON.parse(payload.toString()).event === 'record.updated',
		}))
		const subscribed = page.waitForEvent('websocket').then(socket => socket.waitForEvent('framereceived', {
			predicate: ({payload}) => {
				const {action, event} = JSON.parse(payload.toString())
				return action === 'subscribed' && event === `project:${SHARED}`
			},
		}))
		await page.goto(listPath(SHARED))
		await Promise.all([wasRead, subscribed])

		await patchTask(apiContext, actor.token, {title: 'After'})
		await changed
		answer()
		await expect(listRows(page)).toHaveText([/After/])
	})

	test('ordinary navigation reads each list once and follows only what is open', async ({
		authenticatedPage: page,
	}) => {
		const reads = recordReads(page)
		const frames = recordScopeFrames(page)
		await page.goto('/')
		await expect(sidebarLink(page, 'Shared project')).toBeVisible()
		await settle(page, reads)
		reads.length = 0

		await sidebarLink(page, 'Shared project').click()
		await expect(listRows(page)).toHaveText([/Before/])
		await settle(page, reads)
		expect(listReads(reads, SHARED)).toHaveLength(1)

		await sidebarLink(page, 'Other shared project').click()
		await expect(listRows(page)).toHaveCount(0)
		await settle(page, reads)
		expect(listReads(reads, SHARED)).toHaveLength(1)
		expect(listReads(reads, OTHER_SHARED)).toHaveLength(1)
		// The first project's list closes while the second project loads, so either may come first.
		expect(frames.filter(frame => frame.includes('project:')).sort()).toEqual([
			`+project:${SHARED}`,
			`+project:${OTHER_SHARED}`,
			`-project:${SHARED}`,
		])

		await sidebarLink(page, 'Overview').click()
		await expect.poll(() => frames).toContain(`-project:${OTHER_SHARED}`)
		await settle(page, reads)
		expect(listReads(reads, OTHER_SHARED)).toHaveLength(1)
	})

	test('returning to a project reads what changed while it was closed, once', async ({
		authenticatedPage: page,
		apiContext,
		actor,
	}) => {
		const reads = recordReads(page)
		const frames = recordScopeFrames(page)
		await page.goto(listPath(SHARED))
		await expect(listRows(page)).toHaveText([/Before/])
		await sidebarLink(page, 'Other shared project').click()
		await expect.poll(() => frames).toContain(`-project:${SHARED}`)
		await settle(page, reads)
		reads.length = 0
		await patchTask(apiContext, actor.token, {title: 'After'})
		await settle(page, reads)
		expect(listReads(reads, SHARED)).toHaveLength(0)

		await sidebarLink(page, 'Shared project').click()
		await expect(listRows(page)).toHaveText([/After/])
		await settle(page, reads)
		expect(listReads(reads, SHARED)).toHaveLength(1)
	})

	test('an import refreshes each open overview a bounded number of times', async ({
		authenticatedPage: watcher,
		openPageAs,
		currentUser,
	}) => {
		const TASKS = 150
		const watchers = [watcher, await openPageAs(currentUser)]
		const readsOf = new Map(watchers.map(page => [page, recordReads(page)]))
		for (const [page, reads] of readsOf) {
			await page.goto('/')
			await expect(listRows(page)).toHaveText([/Before/])
			await settle(page, reads)
			reads.length = 0
		}

		const importer = await openPageAs(currentUser)
		await importer.goto('/migrate/csv')
		const rows = Array.from({length: TASKS}, (_, index) => `Imported ${index + 1},Imported project`)
		await importer.locator('input[type=file]').setInputFiles({
			name: 'tasks.csv',
			mimeType: 'text/csv',
			buffer: Buffer.from(['title,project', ...rows, ''].join('\n')),
		})
		await expect(importer.locator('.preview-tasks')).toContainText('Imported 1')
		const startedAt = Date.now()
		await importer.getByRole('button', {
			name: 'Import Tasks',
			exact: true,
		}).click()
		await expect(importer.locator('.success-step [role=status]'))
			.toContainText('The import from CSV has finished', {timeout: 60_000})

		for (const [page, reads] of readsOf) {
			await expect(listRows(page).filter({hasText: /Imported \d+/}).first()).toBeVisible()
			await settle(page, reads)
			const mostReads = Math.ceil((Date.now() - startedAt) / MIN_REFRESH_INTERVAL_MS) + 1
			// The overview runs a second query to decide whether to suggest an import.
			const readsByQuery = Map.groupBy(
				reads.filter(({pathname}) => pathname === '/api/v2/tasks'),
				({search}) => search,
			)
			expect(readsByQuery.size).toBeGreaterThan(0)
			for (const [query, {length}] of readsByQuery) expect(length, query).toBeLessThanOrEqual(mostReads)
		}
	})
})
