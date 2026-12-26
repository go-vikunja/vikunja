import type {
	APIRequestContext,
	Page,
} from '@playwright/test'
import {
	test as base,
	expect,
} from '../../support/fixtures'
import {login} from '../../support/authenticateUser'
import {BucketFactory} from '../../factories/bucket'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {TaskBucketFactory} from '../../factories/task_buckets'
import {TaskCommentFactory} from '../../factories/task_comment'
import {UserFactory} from '../../factories/user'
import {UserProjectFactory} from '../../factories/users_project'
import {createDefaultViews} from '../project/prepareProjects'

const ACTOR_ID = 100
const PROJECT = 1
const LIST_VIEW = 1
const BOARD_VIEW = 4
const TASK = 1
// Refreshes start within 800 ms of what caused them.
const QUIET_MS = 1500

const test = base.extend<{actor: {page: Page, token: string}}>({
	actor: [async ({browser, baseURL, apiContext, currentUser}, use) => {
		const [user] = await UserFactory.create(1, {id: ACTOR_ID}, false)
		await createSharedTask(currentUser.id)
		const context = await browser.newContext({baseURL})
		const page = await context.newPage()
		const {token} = await login(page, apiContext, user)
		await use({
			page,
			token,
		})
		await context.close()
	}, {auto: true}],
})

async function createSharedTask(receiverId: number) {
	await ProjectFactory.create(1, {
		id: PROJECT,
		owner_id: ACTOR_ID,
	})
	await createDefaultViews(PROJECT)
	await BucketFactory.create(1, {
		id: 1,
		project_view_id: BOARD_VIEW,
		created_by_id: ACTOR_ID,
	})
	await UserProjectFactory.create(1, {
		project_id: PROJECT,
		user_id: receiverId,
		permission: 1,
	})
	await TaskFactory.create(1, {
		id: TASK,
		project_id: PROJECT,
		created_by_id: ACTOR_ID,
	})
	await TaskBucketFactory.create(1, {
		task_id: TASK,
		bucket_id: 1,
		project_view_id: BOARD_VIEW,
	})
	await TaskCommentFactory.truncate()
}

function recordReads(page: Page): string[] {
	const reads: string[] = []
	page.on('request', request => {
		const {pathname} = new URL(request.url())
		if (request.method() === 'GET' && pathname.startsWith('/api/')) reads.push(pathname)
	})
	return reads
}

const dataReads = (reads: string[]) => reads.filter(path => /\/(tasks|comments)(\/\d+)?$/.test(path))

async function settle(page: Page, reads: string[]) {
	await expect(async () => {
		const before = reads.length
		await page.waitForTimeout(QUIET_MS)
		expect(reads.length).toBe(before)
	}).toPass({timeout: 20_000})
}

async function openAndSettle(page: Page, path: string): Promise<string[]> {
	const reads = recordReads(page)
	await page.goto(path)
	await settle(page, reads)
	reads.length = 0
	return reads
}

const bearer = (token: string) => ({Authorization: `Bearer ${token}`})

async function postComment(apiContext: APIRequestContext, token: string, comment: string) {
	const response = await apiContext.post(`/api/v2/tasks/${TASK}/comments`, {
		data: {comment},
		headers: bearer(token),
	})
	expect(response.ok()).toBe(true)
}

const rows = (page: Page) => page.locator('.task-view .comments .comment[id^="comment-"]')
const badge = (page: Page) => page.locator('.comment-count-badge')

async function writeComment(page: Page, text: string) {
	await page.locator('.comments .media.comment:not([id]) .tiptap[contenteditable="true"]').fill(text)
	await page.locator('.comments').getByRole('button', {
		name: 'Comment',
		exact: true,
	}).click()
	await expect(rows(page).filter({hasText: text})).toHaveCount(1)
}

test.describe('Live comments', () => {
	test('a comment without a mention, its edit and its deletion show without reading anything', async ({
		authenticatedPage: page,
		actor,
	}) => {
		const reads = await openAndSettle(page, `/tasks/${TASK}`)
		await actor.page.goto(`/tasks/${TASK}`)

		await writeComment(actor.page, 'Original')
		await expect(rows(page)).toHaveText([/Original/])

		const own = rows(actor.page)
		await own.getByRole('button', {
			name: 'Edit',
			exact: true,
		}).click()
		await own.locator('.tiptap[contenteditable="true"]').fill('Edited')
		await own.getByRole('button', {
			name: 'Save',
			exact: true,
		}).click()
		await expect(rows(page)).toHaveText([/Edited/])
		await settle(page, reads)
		expect(dataReads(reads)).toEqual([])
		await page.reload()
		await expect(rows(page)).toHaveText([/Edited/])
		await settle(page, reads)
		reads.length = 0

		await own.getByRole('button', {
			name: 'Delete',
			exact: true,
		}).click()
		await actor.page.getByRole('dialog').getByRole('button', {name: 'Do it!'}).click()
		await expect(rows(page)).toHaveCount(0)
		await settle(page, reads)
		expect(dataReads(reads)).toEqual([])
	})

	test('two tabs of one account and the board and list agree on the count', async ({
		authenticatedPage: board,
		apiContext,
		userToken,
		actor,
	}) => {
		const list = await board.context().newPage()
		await openAndSettle(board, `/projects/${PROJECT}/${BOARD_VIEW}`)
		await board.locator('.kanban .bucket .tasks .task').click()
		await expect(board.locator('.task-view h1.title.input')).toBeVisible()
		const listReads = await openAndSettle(list, `/projects/${PROJECT}/${LIST_VIEW}`)
		await expect(list.locator('.tasks .task')).toHaveCount(1)
		await expect(badge(list)).toHaveCount(0)

		await writeComment(board, 'Mine')
		await expect(badge(list)).toHaveText('1')
		await postComment(apiContext, actor.token, 'Theirs')
		await expect(rows(board)).toHaveText([/Mine/, /Theirs/])
		await expect(badge(list)).toHaveText('2')
		await expect(badge(board)).toHaveText('2')
		await settle(list, listReads)
		expect(dataReads(listReads)).toEqual([])
		await expect(badge(list)).toHaveText('2')
		await expect(badge(board)).toHaveText('2')

		const stored = await apiContext.get(`/api/v2/tasks/${TASK}/comments`, {headers: bearer(userToken)})
		expect((await stored.json()).total).toBe(2)
	})

	test('a mention shows one comment and one inbox entry', async ({
		authenticatedPage: page,
		apiContext,
		currentUser,
		actor,
	}) => {
		const reads = await openAndSettle(page, `/tasks/${TASK}`)
		const mention = `<mention-user data-id="${currentUser.username}">@${currentUser.username}</mention-user>`
		await postComment(apiContext, actor.token, `<p>Look at this ${mention}</p>`)

		await expect(page.locator('.notifications .unread-indicator')).toBeVisible()
		await expect(rows(page)).toHaveText([/Look at this/])
		await settle(page, reads)
		await expect(rows(page)).toHaveCount(1)
		expect(dataReads(reads)).toEqual([])
		await page.locator('.notifications .trigger-button').click()
		await expect(page.locator('.notifications .single-notification')).toHaveCount(1)
	})

	test('a page someone else emptied gives way to the previous one', async ({
		authenticatedPage: page,
		apiContext,
		actor,
	}) => {
		const {max_items_per_page: pageSize} = await (await apiContext.get('info')).json()
		await TaskCommentFactory.create(pageSize + 1, {author_id: ACTOR_ID})
		const reads = await openAndSettle(page, `/tasks/${TASK}`)
		const pagination = page.locator('.task-view .comments nav.pagination')
		await pagination.getByText('2', {exact: true}).click()
		await expect(rows(page)).toHaveCount(1)
		await settle(page, reads)

		const last = (await rows(page).getAttribute('id'))!.replace('comment-', '')
		const response = await apiContext.delete(`/api/v2/tasks/${TASK}/comments/${last}`, {headers: bearer(actor.token)})
		expect(response.ok()).toBe(true)

		await expect(rows(page)).toHaveCount(pageSize)
		await expect(pagination).toHaveCount(0)
	})
})
