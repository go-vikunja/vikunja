import type {Page} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {TaskFactory} from '../../factories/task'
import {TaskRelationFactory} from '../../factories/task_relation'
import {UserFactory} from '../../factories/user'
import {workerApiRootUrl} from '../../support/apiUrl'
import {createProjects} from './prepareProjects'

const TITLES = ['Alpha task', 'Bravo task', 'Charlie task', 'Delta task']

async function seedTasks() {
	await createProjects(2)
	await TaskFactory.create(TITLES.length, {
		id: '{increment}',
		project_id: 1,
		title: (i: number) => TITLES[i - 1],
	}, false)
}

const tableRow = (page: Page, title: string) =>
	page.locator('.project-table tbody tr').filter({has: page.getByRole('link', {name: title, exact: true})})

const listRow = (page: Page, title: string) =>
	page.locator('.tasks .single-task').filter({hasText: title})

// Padding in the table, empty space in the list: keeps clear of links and the checkbox.
const edge = {
	x: 2,
	y: 2,
}
const listEdge = {
	x: 500,
	y: 10,
}

const waitForBulk = (page: Page) =>
	page.waitForResponse(r => r.url().includes('tasks/bulk') && r.request().method() === 'PUT')

test.describe('Bulk edit', () => {
	test('Table: ctrl-click selects rows, mark done keeps the selection', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})

		await expect(tableRow(page, TITLES[0])).toHaveAttribute('aria-selected', 'true')
		await expect(tableRow(page, TITLES[2])).toHaveAttribute('aria-selected', 'true')
		await expect(tableRow(page, TITLES[1])).toHaveAttribute('aria-selected', 'false')
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		const bulk = waitForBulk(page)
		await bar.getByRole('button', {name: 'Mark done'}).click()
		expect((await bulk).ok()).toBe(true)

		await expect(tableRow(page, TITLES[0]).locator('.is-done')).toBeVisible()
		await expect(tableRow(page, TITLES[2]).locator('.is-done')).toBeVisible()
		await expect(tableRow(page, TITLES[1]).locator('.is-done')).toHaveCount(0)
		await expect(tableRow(page, TITLES[0])).toHaveAttribute('aria-selected', 'true')
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		await page.reload()
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		await expect(tableRow(page, TITLES[0]).locator('.is-done')).toBeVisible()
		await expect(tableRow(page, TITLES[2]).locator('.is-done')).toBeVisible()
		await expect(tableRow(page, TITLES[1]).locator('.is-done')).toHaveCount(0)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})
		const undoneBulk = waitForBulk(page)
		await bar.getByRole('button', {name: 'Mark not done'}).click()
		expect((await undoneBulk).ok()).toBe(true)

		await page.reload()
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		await expect(tableRow(page, TITLES[0]).locator('.is-done')).toHaveCount(0)
		await expect(tableRow(page, TITLES[2]).locator('.is-done')).toHaveCount(0)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await expect(bar).toBeVisible()
		await bar.getByRole('button', {name: 'Clear selection'}).click()
		await expect(bar).toHaveCount(0)
		await expect(tableRow(page, TITLES[0])).toHaveAttribute('aria-selected', 'false')
	})

	test('Table: shift-click selects the range in between, select all adds the rest', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)

		await tableRow(page, TITLES[0]).getByRole('link', {name: TITLES[0]}).click({modifiers: ['ControlOrMeta']})
		await expect(tableRow(page, TITLES[0])).toHaveAttribute('aria-selected', 'true')
		await tableRow(page, TITLES[2]).getByRole('link', {name: TITLES[2]}).click({modifiers: ['Shift']})

		for (const title of TITLES.slice(0, 3)) {
			await expect(tableRow(page, title)).toHaveAttribute('aria-selected', 'true')
		}
		await expect(tableRow(page, TITLES[3])).toHaveAttribute('aria-selected', 'false')
		await expect(page.getByRole('status').filter({hasText: 'selected'})).toHaveText('3 tasks selected')
		await expect(page).toHaveURL(/\/projects\/1\/3$/)
		expect(page.context().pages()).toHaveLength(1)

		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Select all on this page'}).click()
		await expect(bar.getByRole('status')).toHaveText('4 tasks selected')
		await expect(tableRow(page, TITLES[3])).toHaveAttribute('aria-selected', 'true')
		await expect(bar.getByRole('button', {name: 'Select all on this page'})).toHaveCount(0)
	})

	test('List: ctrl-click on the title link or the checkbox selects, bulk priority applies', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedTasks()
		await page.goto('/projects/1/1')
		await expect(page.locator('.tasks .single-task')).toHaveCount(TITLES.length)

		await listRow(page, TITLES[1]).getByRole('link', {name: TITLES[1]}).click({modifiers: ['ControlOrMeta']})
		await listRow(page, TITLES[3]).locator('.fancy-checkbox').click({modifiers: ['ControlOrMeta']})
		await expect(listRow(page, TITLES[1])).toHaveAttribute('data-selected', 'true')
		await expect(listRow(page, TITLES[3])).toHaveAttribute('data-selected', 'true')
		await expect(listRow(page, TITLES[0])).not.toHaveAttribute('data-selected', 'true')
		await expect(page).toHaveURL(/\/projects\/1\/1$/)
		expect(page.context().pages()).toHaveLength(1)
		const response = await apiContext.get(`${workerApiRootUrl()}/api/v2/tasks/4`, {
			headers: {Authorization: `Bearer ${userToken}`},
		})
		expect(response.ok()).toBe(true)
		expect((await response.json()).done).toBe(false)

		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')
		await bar.getByRole('button', {name: 'Priority'}).click()
		await page.getByLabel('Priority', {exact: true}).last().selectOption({label: 'Urgent'})

		const bulk = waitForBulk(page)
		await page.getByRole('button', {name: 'Set priority'}).click()
		expect((await bulk).ok()).toBe(true)
		await expect(bar.getByRole('button', {name: 'Priority', exact: true})).toBeFocused()

		await expect(listRow(page, TITLES[1]).locator('.priority-label')).toHaveText('Urgent')
		await expect(listRow(page, TITLES[3]).locator('.priority-label')).toHaveText('Urgent')
		await expect(listRow(page, TITLES[0]).locator('.priority-label')).toHaveCount(0)

		await page.reload()
		await expect(page.locator('.tasks .single-task')).toHaveCount(TITLES.length)
		await expect(listRow(page, TITLES[1]).locator('.priority-label')).toHaveText('Urgent')
		await expect(listRow(page, TITLES[3]).locator('.priority-label')).toHaveText('Urgent')
		await expect(listRow(page, TITLES[0]).locator('.priority-label')).toHaveCount(0)
	})

	test('Table: bulk due date sets and clears the date', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedTasks()
		const storedDueDate = async (taskId: number): Promise<string> => {
			const response = await apiContext.get(`${workerApiRootUrl()}/api/v2/tasks/${taskId}`, {
				headers: {Authorization: `Bearer ${userToken}`},
			})
			expect(response.ok()).toBe(true)
			return (await response.json()).due_date
		}
		const localDay = (iso: string) => page.evaluate(value => new Date(value).toDateString(), iso)
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		const popup = page.locator('.popup.is-open')
		const dueDate = (title: string) => tableRow(page, title).locator('time')

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})
		await bar.getByRole('button', {name: /due date/i}).click()
		await popup.getByRole('button', {name: 'Tomorrow'}).click()
		let bulk = waitForBulk(page)
		await popup.getByRole('button', {name: 'Confirm', exact: true}).click()
		expect((await bulk).ok()).toBe(true)

		const tomorrow = await page.evaluate(() => {
			const date = new Date()
			date.setDate(date.getDate() + 1)
			return date.toDateString()
		})
		expect(await localDay(await storedDueDate(1))).toBe(tomorrow)
		expect(await localDay(await storedDueDate(3))).toBe(tomorrow)

		await page.reload()
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		await expect(dueDate(TITLES[0])).not.toHaveText('-')
		await expect(dueDate(TITLES[2])).not.toHaveText('-')
		await expect(dueDate(TITLES[1])).toHaveText('-')

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})
		await bar.getByRole('button', {name: /due date/i}).click()
		await popup.getByRole('button', {name: 'Clear', exact: true}).click()
		bulk = waitForBulk(page)
		await popup.getByRole('button', {name: 'Confirm', exact: true}).click()
		expect((await bulk).ok()).toBe(true)

		expect(await storedDueDate(1)).toBe('0001-01-01T00:00:00Z')
		expect(await storedDueDate(3)).toBe('0001-01-01T00:00:00Z')

		await page.reload()
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		await expect(dueDate(TITLES[0])).toHaveText('-')
		await expect(dueDate(TITLES[2])).toHaveText('-')
	})

	test('Table: replace assignees stores the picked user', async ({authenticatedPage: page, apiContext, userToken, currentUser}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Replace assignees'}).click()
		const popup = page.locator('.popup.is-open')
		await popup.getByRole('combobox').click()
		await popup.getByRole('option', {name: currentUser.username}).click()

		const bulk = waitForBulk(page)
		await popup.getByRole('button', {name: 'Replace assignees'}).click()
		expect((await bulk).ok()).toBe(true)

		const assignees = async (taskId: number) => {
			const response = await apiContext.get(`${workerApiRootUrl()}/api/v2/tasks/${taskId}`, {
				headers: {Authorization: `Bearer ${userToken}`},
			})
			expect(response.ok()).toBe(true)
			return ((await response.json()).assignees ?? []).map((user: {username: string}) => user.username)
		}
		expect(await assignees(1)).toEqual([currentUser.username])
		expect(await assignees(3)).toEqual([currentUser.username])
		expect(await assignees(2)).toEqual([])
	})

	test('Table: moving to another project removes the tasks and clears the selection', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})

		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Move', exact: true}).click()
		await page.getByRole('combobox', {name: /project/i}).pressSequentially('Project 3')

		const bulk = waitForBulk(page)
		await page.getByRole('option', {name: /Project 3/}).click()
		expect((await bulk).ok()).toBe(true)

		await expect(page.locator('.project-table tbody tr')).toHaveCount(2)
		await expect(tableRow(page, TITLES[0])).toHaveCount(0)
		await expect(tableRow(page, TITLES[1])).toHaveCount(0)
		await expect(bar).toHaveCount(0)

		await page.goto('/projects/2/7')
		await expect(tableRow(page, TITLES[0])).toBeVisible()
		await expect(tableRow(page, TITLES[1])).toBeVisible()
	})

	test('Table: a row selected while a move is pending stays selected', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		let release!: () => void
		let received!: () => void
		const responseGate = new Promise<void>(resolve => { release = resolve })
		const requestReceived = new Promise<void>(resolve => { received = resolve })
		await page.route('**/api/v2/tasks/bulk', async route => {
			const response = await route.fetch()
			received()
			await responseGate
			await route.fulfill({response})
		})

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Move', exact: true}).click()
		await page.getByRole('combobox', {name: /project/i}).pressSequentially('Project 3')
		const bulk = waitForBulk(page)
		await page.getByRole('option', {name: /Project 3/}).click()
		await requestReceived

		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})
		await expect(bar.getByRole('status')).toHaveText('3 tasks selected')
		release()
		expect((await bulk).ok()).toBe(true)

		await expect(page.locator('.project-table tbody tr')).toHaveCount(2)
		await expect(tableRow(page, TITLES[0])).toHaveCount(0)
		await expect(tableRow(page, TITLES[1])).toHaveCount(0)
		await expect(bar.getByRole('status')).toHaveText('1 task selected')
		await expect(tableRow(page, TITLES[2])).toHaveAttribute('aria-selected', 'true')
	})

	test('Table: a pending priority returns focus to the trigger only if focus was lost', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		let received!: () => void
		let responseGate!: Promise<void>
		await page.route('**/api/v2/tasks/bulk', async route => {
			const response = await route.fetch()
			const gate = responseGate
			received()
			await gate
			await route.fulfill({response})
		})

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		const trigger = bar.getByRole('button', {name: 'Priority', exact: true})
		const popup = page.locator('.popup.is-open')
		const setPriorityWhile = async (moveFocus: () => Promise<void>) => {
			let release!: () => void
			responseGate = new Promise<void>(resolve => { release = resolve })
			const requestReceived = new Promise<void>(resolve => { received = resolve })
			await trigger.click()
			await popup.getByLabel('Priority', {exact: true}).selectOption({label: 'Urgent'})
			const bulk = waitForBulk(page)
			await popup.getByRole('button', {name: 'Set priority'}).click()
			await requestReceived
			await moveFocus()
			release()
			expect((await bulk).ok()).toBe(true)
			await expect(popup).toHaveCount(0)
		}

		await setPriorityWhile(() => tableRow(page, TITLES[3]).focus())
		await expect(tableRow(page, TITLES[3])).toBeFocused()
		await expect(trigger).not.toBeFocused()

		await setPriorityWhile(() => popup.getByLabel('Priority', {exact: true}).focus())
		await expect(trigger).toBeFocused()
	})

	test('Table: a failed move keeps the tasks and the selection', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		await page.route('**/api/v2/tasks/bulk', route => route.fulfill({
			status: 403,
			contentType: 'application/json',
			body: JSON.stringify({title: 'Forbidden', status: 403, detail: 'Forbidden'}),
		}))

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Move', exact: true}).click()
		await page.getByRole('combobox', {name: /project/i}).pressSequentially('Project 3')
		await page.getByRole('option', {name: /Project 3/}).click()

		await expect(page.locator('.global-notification .vue-notification.error')).toContainText('Forbidden')
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')
		await expect(tableRow(page, TITLES[0])).toBeVisible()
		await expect(tableRow(page, TITLES[1])).toBeVisible()
	})

	test('Table: Esc closes an open popup first, then clears the selection', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		const popup = page.locator('.popup.is-open')
		await bar.getByRole('button', {name: 'Priority'}).click()
		await expect(popup).toBeVisible()

		await page.keyboard.press('Escape')
		await expect(popup).toHaveCount(0)
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		await page.keyboard.press('Escape')
		await expect(bar).toHaveCount(0)
	})

	test('Table: bulk favorite shows the Favorites project in the sidebar', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedTasks()
		const isFavorite = async (taskId: number): Promise<boolean> => {
			const response = await apiContext.get(`${workerApiRootUrl()}/api/v2/tasks/${taskId}`, {
				headers: {Authorization: `Bearer ${userToken}`},
			})
			expect(response.ok()).toBe(true)
			return (await response.json()).is_favorite
		}
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		const favorites = page.locator('.menu-container').getByRole('link', {name: 'Favorites', exact: true})
		await expect(favorites).toHaveCount(0)

		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[2]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		const add = bar.getByRole('button', {name: 'Add to favorites'})
		const remove = bar.getByRole('button', {name: 'Remove from favorites'})
		let bulk = waitForBulk(page)
		await add.click()
		expect((await bulk).ok()).toBe(true)
		await expect(remove).toBeVisible()
		await expect(add).toHaveCount(0)

		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})
		await expect(add).toBeVisible()
		bulk = waitForBulk(page)
		await add.click()
		expect((await bulk).ok()).toBe(true)
		expect([await isFavorite(1), await isFavorite(2), await isFavorite(3)]).toEqual([true, true, true])

		bulk = waitForBulk(page)
		await remove.click()
		expect((await bulk).ok()).toBe(true)
		expect([await isFavorite(1), await isFavorite(2), await isFavorite(3)]).toEqual([false, false, false])
		await expect(add).toBeVisible()

		bulk = waitForBulk(page)
		await add.click()
		expect((await bulk).ok()).toBe(true)
		await favorites.click()
		await expect(page.locator('.tasks .single-task')).toHaveCount(3)
		for (const title of TITLES.slice(0, 3)) {
			await expect(listRow(page, title)).toBeVisible()
		}
	})

	test('Table: x and space toggle the focused row', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})

		await tableRow(page, TITLES[0]).focus()
		await page.keyboard.press('x')
		await expect(tableRow(page, TITLES[0])).toHaveAttribute('aria-selected', 'true')
		await expect(bar.getByRole('status')).toHaveText('1 task selected')

		await tableRow(page, TITLES[1]).focus()
		await page.keyboard.press('Space')
		await expect(tableRow(page, TITLES[1])).toHaveAttribute('aria-selected', 'true')
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		await tableRow(page, TITLES[0]).focus()
		await page.keyboard.press('x')
		await expect(tableRow(page, TITLES[0])).toHaveAttribute('aria-selected', 'false')
		await expect(bar.getByRole('status')).toHaveText('1 task selected')
	})

	test('Table: Esc clears a shift-click selection made while typing a new task', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)

		await page.locator('.project-table .task-add textarea').fill('Unsaved task')
		await tableRow(page, TITLES[0]).click({modifiers: ['Shift'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('status')).toHaveText('1 task selected')

		await page.keyboard.press('Escape')

		await expect(bar).toHaveCount(0)
	})

	test('List: shift-click range includes nested subtasks', async ({authenticatedPage: page}) => {
		const subtaskTitles = ['Alpha task', 'Bravo task', 'Bravo subtask', 'Charlie task']
		await createProjects(1)
		await TaskFactory.create(subtaskTitles.length, {
			id: '{increment}',
			project_id: 1,
			title: (i: number) => subtaskTitles[i - 1],
		}, false)
		await TaskRelationFactory.create(1, {id: 1, task_id: 2, other_task_id: 3, relation_kind: 'subtask'}, false)
		await TaskRelationFactory.create(1, {id: 2, task_id: 3, other_task_id: 2, relation_kind: 'parenttask'}, false)
		await page.goto('/projects/1/1')
		await expect(page.locator('.subtask-nested .task-link').filter({hasText: 'Bravo subtask'})).toBeVisible()

		await listRow(page, 'Alpha task').click({modifiers: ['ControlOrMeta'], position: listEdge})
		await listRow(page, 'Charlie task').click({modifiers: ['Shift'], position: listEdge})

		for (const title of subtaskTitles) {
			await expect(listRow(page, title)).toHaveAttribute('data-selected', 'true')
		}
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('status')).toHaveText('4 tasks selected')
	})

	test('List: ctrl-click in a row\'s due date popup defers instead of selecting', async ({authenticatedPage: page, apiContext, userToken}) => {
		await createProjects(1)
		await TaskFactory.create(1, {
			id: 1,
			project_id: 1,
			title: TITLES[0],
			due_date: new Date(Date.UTC(2025, 5, 10, 12)).toISOString(),
		}, false)
		await page.goto('/projects/1/1')

		await listRow(page, TITLES[0]).locator('.dueDate').click()
		await page.locator('.popup.is-open').getByRole('button', {name: '1 day'}).click({modifiers: ['ControlOrMeta']})

		await expect.poll(async () => {
			const response = await apiContext.get(`${workerApiRootUrl()}/api/v2/tasks/1`, {
				headers: {Authorization: `Bearer ${userToken}`},
			})
			return new Date((await response.json()).due_date).toISOString()
		}).toBe('2025-06-11T12:00:00.000Z')
		await expect(listRow(page, TITLES[0])).not.toHaveAttribute('data-selected', 'true')
		await expect(page.getByRole('region', {name: 'Edit selected tasks'})).toHaveCount(0)
	})

	test('List: Esc clears a selection started with shift-click', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/1')
		await expect(page.locator('.tasks .single-task')).toHaveCount(TITLES.length)

		await listRow(page, TITLES[0]).click({modifiers: ['Shift'], position: listEdge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('status')).toHaveText('1 task selected')

		await page.keyboard.press('Escape')

		await expect(bar).toHaveCount(0)
	})

	test('List: x toggles the highlighted row only while it has focus', async ({authenticatedPage: page}) => {
		await seedTasks()
		await page.goto('/projects/1/1')
		await expect(page.locator('.tasks .single-task')).toHaveCount(TITLES.length)
		const input = page.locator('.task-add textarea')
		await expect(input).toBeFocused()
		await input.blur()

		await page.keyboard.press('j')
		await page.keyboard.press('x')

		const firstRow = page.locator('.tasks .single-task').first()
		await expect(firstRow).toHaveAttribute('data-selected', 'true')
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('status')).toHaveText('1 task selected')

		await bar.getByRole('button', {name: 'Clear selection'}).focus()
		await page.keyboard.press('x')

		await expect(bar.getByRole('status')).toHaveText('1 task selected')
		await expect(firstRow).toHaveAttribute('data-selected', 'true')
	})

	test('List: the bar floats in the bottom banners and the page keeps room for it', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await TaskFactory.create(30, {
			id: '{increment}',
			project_id: 1,
			title: (i: number) => `Task ${i}`,
		}, false)
		await page.goto('/projects/1/1')
		const rows = page.locator('.tasks .single-task')
		await expect(rows).toHaveCount(30)

		await rows.first().click({modifiers: ['ControlOrMeta'], position: listEdge})
		const bar = page.locator('.bottom-banners').getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar).toBeInViewport({ratio: 1})

		await page.mouse.wheel(0, 100000)
		const barTop = (await bar.boundingBox())!.y
		await expect.poll(async () => {
			const row = (await rows.last().boundingBox())!
			return row.y + row.height
		}).toBeLessThanOrEqual(barTop)
	})

	test.describe('on a phone', () => {
		// A long generated username wraps, and the taller suggestion list flips above the input.
		// eslint-disable-next-line no-empty-pattern
		test.use({currentUser: async ({}, use) => {
			const [user] = await UserFactory.create(1, {username: 'sam'})
			await use(user)
		}})

		test('List: the assignee sheet submits while its suggestions are open', async ({authenticatedPage: page}) => {
			await page.setViewportSize({width: 390, height: 844})
			await seedTasks()
			await page.goto('/projects/1/1')
			await expect(page.locator('.tasks .single-task')).toHaveCount(TITLES.length)

			await listRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: {x: 250, y: 10}})
			const bar = page.getByRole('region', {name: 'Edit selected tasks'})
			await bar.getByRole('button', {name: 'Replace assignees'}).click()

			const sheet = page.getByRole('dialog', {name: 'Replace assignees'})
			await expect(sheet.getByRole('combobox')).toBeFocused()
			await expect(sheet.getByRole('option', {name: 'sam'})).toBeVisible()

			const bulk = waitForBulk(page)
			await sheet.getByRole('button', {name: 'Replace assignees'}).click()
			expect((await bulk).ok()).toBe(true)
		})
	})
})
