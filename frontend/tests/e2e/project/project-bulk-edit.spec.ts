import type {APIRequestContext, Page} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {LabelFactory} from '../../factories/labels'
import {BucketFactory} from '../../factories/bucket'
import {LabelTaskFactory} from '../../factories/label_task'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {TaskFactory} from '../../factories/task'
import {TaskBucketFactory} from '../../factories/task_buckets'
import {TaskPositionFactory} from '../../factories/task_positions'
import {TaskRelationFactory} from '../../factories/task_relation'
import {UserFactory} from '../../factories/user'
import {UserProjectFactory} from '../../factories/users_project'
import {workerApiRootUrl} from '../../support/apiUrl'
import {serverPageSize} from '../../support/pagination'
import {createDefaultViews, createProjects} from './prepareProjects'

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

async function fetchTask(apiContext: APIRequestContext, userToken: string, taskId: number) {
	const response = await apiContext.get(`${workerApiRootUrl()}/api/v2/tasks/${taskId}`, {
		headers: {Authorization: `Bearer ${userToken}`},
	})
	expect(response.ok()).toBe(true)
	return response.json()
}

async function bucketTaskIds(apiContext: APIRequestContext, userToken: string, project: number, view: number) {
	const response = await apiContext.get(
		`${workerApiRootUrl()}/api/v2/projects/${project}/views/${view}/buckets/tasks`,
		{headers: {Authorization: `Bearer ${userToken}`}},
	)
	expect(response.ok()).toBe(true)
	const {items} = await response.json()
	return Object.fromEntries(items.map((bucket: {id: number, tasks?: {id: number}[] | null}) =>
		[bucket.id, (bucket.tasks ?? []).map(task => task.id).sort()]))
}

test.describe('Bulk edit', () => {
	for (const mobile of [false, true]) {
		test(`Label checklist in ${mobile ? 'mobile List' : 'desktop Table'}`, async ({authenticatedPage: page, apiContext, userToken, currentUser}) => {
			await seedTasks()
			await LabelFactory.create(4, {title: (i: number) => ['Backend', 'Urgent', 'Review', 'Design'][i - 1], created_by_id: currentUser.id})
			await LabelTaskFactory.create(5, {
				task_id: (i: number) => [1, 2, 1, 2, 3][i - 1],
				label_id: (i: number) => [1, 1, 2, 4, 1][i - 1],
			})
			if (mobile) await page.setViewportSize({width: 390, height: 844})
			await page.goto(mobile ? '/projects/1/1' : '/projects/1/3')
			for (const title of TITLES.slice(0, 2)) {
				const row = mobile ? listRow(page, title) : tableRow(page, title)
				await row.click({modifiers: ['ControlOrMeta'], position: mobile ? {x: 250, y: 10} : edge})
			}
			const bar = page.getByRole('region', {name: 'Edit selected tasks'})
			const trigger = bar.getByRole('button', {name: 'Labels', exact: true})
			await trigger.click()
			const picker = mobile ? page.getByRole('dialog', {name: 'Labels for 2 tasks'}) : page.locator('.popup.is-open')
			const urgent = picker.getByRole('checkbox', {name: /Urgent/})
			const urgentRow = picker.locator('label').filter({hasText: 'Urgent'})
			const dash = urgentRow.locator('.fancy-checkbox__dash')
			const apply = picker.getByRole('button', {name: 'Apply'})
			await expect(urgent).toBeChecked({indeterminate: true})
			if (!mobile) {
				const button = (await trigger.boundingBox())!
				const popup = (await picker.boundingBox())!
				expect(popup.y + popup.height).toBeLessThanOrEqual(button.y)
				expect(popup.x + popup.width / 2).toBeCloseTo(button.x + button.width / 2, 0)
			}
			await expect(apply).toBeDisabled()
			await expect(dash).toHaveCSS('display', 'inline')
			await urgent.press('Space')
			await expect(urgent).toBeChecked()
			await expect(dash).toBeHidden()
			await urgentRow.click()
			await expect(urgent).not.toBeChecked()
			await urgent.press('Space')
			await expect(urgent).toBeChecked({indeterminate: true})
			await expect(apply).toBeDisabled()
			await urgentRow.click()
			await page.keyboard.press('Escape')
			await expect(picker).not.toBeVisible()
			await trigger.click()
			await expect(urgent).toBeChecked({indeterminate: true})
			await urgentRow.click()
			await picker.getByText('Backend', {exact: true}).click()
			const search = picker.getByRole('searchbox')
			await search.fill('rev')
			await expect(urgent).toHaveCount(0)
			await picker.getByText('Review', {exact: true}).click()
			await page.route('**/api/v2/tasks/bulk', route => route.fulfill({status: 403, contentType: 'application/json', body: JSON.stringify({status: 403, detail: 'Forbidden'})}), {times: 1})
			const rejected = waitForBulk(page)
			await apply.click()
			expect((await rejected).status()).toBe(403)
			await expect(picker.getByRole('checkbox', {name: /Review/})).toBeChecked()
			await expect(apply).toBeEnabled()
			const bulk = waitForBulk(page)
			await apply.click()
			const response = await bulk
			expect(response.ok()).toBe(true)
			expect((await response.json()).tasks).toHaveLength(2)
			await expect(picker).not.toBeVisible()
			await expect(bar.getByRole('status')).toHaveText('2 tasks selected')
			await trigger.click()
			await expect(urgent).toBeChecked()
			await expect(picker.getByRole('checkbox', {name: /Review/})).toBeChecked()
			await expect(picker.getByRole('checkbox', {name: /Backend/})).not.toBeChecked()
			await expect(picker.getByRole('checkbox', {name: /Design/})).toBeChecked({indeterminate: true})
			await page.reload()
			for (const [id, expected] of [[1, [2, 3]], [2, [2, 3, 4]], [3, [1]]] as const) {
				const task = await fetchTask(apiContext, userToken, id)
				expect(task.labels.map((label: {id: number}) => label.id).sort()).toEqual(expected)
			}
		})
	}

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

	test('Table: shift-click selects and shrinks the range, select all adds the rest', async ({authenticatedPage: page}) => {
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

		await tableRow(page, TITLES[1]).click({modifiers: ['Shift'], position: edge})
		await expect(tableRow(page, TITLES[2])).toHaveAttribute('aria-selected', 'false')
		await expect(page.getByRole('status').filter({hasText: 'selected'})).toHaveText('2 tasks selected')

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
		expect((await fetchTask(apiContext, userToken, 4)).done).toBe(false)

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
		expect(await localDay((await fetchTask(apiContext, userToken, 1)).due_date)).toBe(tomorrow)
		expect(await localDay((await fetchTask(apiContext, userToken, 3)).due_date)).toBe(tomorrow)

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

		expect((await fetchTask(apiContext, userToken, 1)).due_date).toBe('0001-01-01T00:00:00Z')
		expect((await fetchTask(apiContext, userToken, 3)).due_date).toBe('0001-01-01T00:00:00Z')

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

		const assignees = async (taskId: number) => ((await fetchTask(apiContext, userToken, taskId)).assignees ?? [])
			.map((user: {username: string}) => user.username)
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

		await page.getByRole('option', {name: /Project 3/}).click()
		const bulk = waitForBulk(page)
		await page.locator('.popup.is-open').getByRole('button', {name: 'Move', exact: true}).click()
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
		await page.getByRole('option', {name: /Project 3/}).click()
		const bulk = waitForBulk(page)
		await page.locator('.popup.is-open').getByRole('button', {name: 'Move', exact: true}).click()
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
		await page.locator('.popup.is-open').getByRole('button', {name: 'Move', exact: true}).click()

		await expect(page.locator('.global-notification .vue-notification.error')).toContainText('Forbidden')
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')
		await expect(tableRow(page, TITLES[0])).toBeVisible()
		await expect(tableRow(page, TITLES[1])).toBeVisible()
	})

	// Project 2 has two manual kanban views, project 3 only a list and a kanban view without manual buckets.
	async function seedMoveTargets() {
		await ProjectFactory.create(3, {title: (i: number) => ['Source', 'Board', 'Plain'][i - 1]})
		await createDefaultViews(1, 1)
		await TaskFactory.create(TITLES.length, {
			id: '{increment}',
			project_id: 1,
			title: (i: number) => TITLES[i - 1],
		}, false)
		await BucketFactory.create(3, {
			id: (i: number) => i,
			title: (i: number) => ['Backlog', 'Review', 'Sprint todo'][i - 1],
			project_view_id: (i: number) => [5, 5, 6][i - 1],
		}, false)
		await ProjectViewFactory.create(2, {
			id: (i: number) => 4 + i,
			project_id: 2,
			title: (i: number) => ['Board', 'Sprint'][i - 1],
			view_kind: 3,
			bucket_configuration_mode: 1,
			default_bucket_id: (i: number) => [1, 0][i - 1],
		}, false)
		await ProjectViewFactory.create(2, {
			id: (i: number) => 6 + i,
			project_id: 3,
			title: (i: number) => ['List', 'Kanban'][i - 1],
			view_kind: (i: number) => [0, 3][i - 1],
			bucket_configuration_mode: 0,
		}, false)
	}

	async function openMovePicker(page: Page, target: string) {
		await page.goto('/projects/1/3')
		await expect(page.locator('.project-table tbody tr')).toHaveCount(TITLES.length)
		await tableRow(page, TITLES[0]).click({modifiers: ['ControlOrMeta'], position: edge})
		await tableRow(page, TITLES[1]).click({modifiers: ['ControlOrMeta'], position: edge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Move', exact: true}).click()
		await page.getByRole('combobox', {name: /project/i}).pressSequentially(target)
		await page.getByRole('option', {name: new RegExp(target)}).click()
		return {bar, popup: page.locator('.popup.is-open')}
	}

	test('Table: moving into a chosen bucket stores the bucket', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedMoveTargets()
		const {bar, popup} = await openMovePicker(page, 'Board')

		const select = popup.getByLabel('Bucket')
		await select.selectOption({label: 'Review'})
		await popup.getByRole('button', {name: 'Choose another project'}).click()
		const search = popup.getByRole('combobox', {name: /project/i})
		await expect(search).toBeFocused()
		await search.pressSequentially('Board')
		await popup.getByRole('option', {name: /Board/}).click()
		await expect(select).toBeFocused()
		await expect(select).toHaveValue('1')
		await expect(select.locator('optgroup')).toHaveCount(2)
		await expect(select.locator('optgroup[label="Board"] option')).toHaveText(['Backlog (default bucket)', 'Review'])
		await expect(select.locator('optgroup[label="Sprint"] option')).toHaveText(['Sprint todo (default bucket)'])
		await select.selectOption({label: 'Review'})

		const bulk = waitForBulk(page)
		await popup.getByRole('button', {name: 'Move', exact: true}).click()
		expect((await bulk).ok()).toBe(true)
		await expect(bar).toHaveCount(0)

		expect((await fetchTask(apiContext, userToken, 1)).project_id).toBe(2)
		expect(await bucketTaskIds(apiContext, userToken, 2, 5)).toMatchObject({1: [], 2: [1, 2]})
		expect(await bucketTaskIds(apiContext, userToken, 2, 6)).toMatchObject({3: [1, 2]})
	})

	test('Table: a rejected bucket move keeps the picker open', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedMoveTargets()
		const {popup} = await openMovePicker(page, 'Board')
		await page.route('**/api/v2/tasks/bulk', route => route.fulfill({
			status: 412,
			contentType: 'application/json',
			body: JSON.stringify({title: 'Precondition Failed', status: 412, detail: 'Bucket limit exceeded'}),
		}), {times: 1})

		await popup.getByLabel('Bucket').selectOption({label: 'Review'})
		await popup.getByRole('button', {name: 'Move', exact: true}).click()
		await expect(page.locator('.global-notification .vue-notification.error')).toContainText('Bucket limit exceeded')
		await expect(popup.getByLabel('Bucket')).toHaveValue('2')

		const bulk = waitForBulk(page)
		await popup.getByRole('button', {name: 'Move', exact: true}).click()
		expect((await bulk).ok()).toBe(true)
		expect(await bucketTaskIds(apiContext, userToken, 2, 5)).toMatchObject({2: [1, 2]})
	})

	test('Table: leaving the pre-selected default bucket stores the default buckets', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedMoveTargets()
		const {popup} = await openMovePicker(page, 'Board')
		await expect(popup.getByLabel('Bucket').locator('option:checked')).toHaveText('Backlog (default bucket)')

		const bulk = waitForBulk(page)
		await popup.getByRole('button', {name: 'Move', exact: true}).click()
		expect((await bulk).ok()).toBe(true)

		expect(await bucketTaskIds(apiContext, userToken, 2, 5)).toMatchObject({1: [1, 2], 2: []})
		expect(await bucketTaskIds(apiContext, userToken, 2, 6)).toMatchObject({3: [1, 2]})
	})

	test('Table: a target without manual buckets moves at once', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedMoveTargets()
		const bulk = waitForBulk(page)
		const {bar, popup} = await openMovePicker(page, 'Plain')
		expect((await bulk).ok()).toBe(true)

		await expect(popup).toHaveCount(0)
		await expect(bar).toHaveCount(0)
		expect((await fetchTask(apiContext, userToken, 1)).project_id).toBe(3)
		expect((await fetchTask(apiContext, userToken, 3)).project_id).toBe(1)
	})

	test('Mobile: the bucket step works in the sheet', async ({authenticatedPage: page, apiContext, userToken}) => {
		await seedMoveTargets()
		await page.setViewportSize({width: 390, height: 844})
		await page.goto('/projects/1/1')
		for (const title of TITLES.slice(0, 2)) {
			await listRow(page, title).click({modifiers: ['ControlOrMeta'], position: {x: 250, y: 10}})
		}
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Move', exact: true}).click()
		const sheet = page.getByRole('dialog', {name: 'Move'})
		await sheet.getByRole('combobox', {name: /project/i}).pressSequentially('Board')
		await sheet.getByRole('option', {name: /Board/}).click()
		await sheet.getByLabel('Bucket').selectOption({label: 'Review'})
		await sheet.getByRole('button', {name: 'Move', exact: true}).click()
		await expect(bar).toHaveCount(0)
		expect(await bucketTaskIds(apiContext, userToken, 2, 5)).toMatchObject({2: [1, 2]})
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
		expect([
			(await fetchTask(apiContext, userToken, 1)).is_favorite,
			(await fetchTask(apiContext, userToken, 2)).is_favorite,
			(await fetchTask(apiContext, userToken, 3)).is_favorite,
		]).toEqual([true, true, true])

		bulk = waitForBulk(page)
		await remove.click()
		expect((await bulk).ok()).toBe(true)
		expect([
			(await fetchTask(apiContext, userToken, 1)).is_favorite,
			(await fetchTask(apiContext, userToken, 2)).is_favorite,
			(await fetchTask(apiContext, userToken, 3)).is_favorite,
		]).toEqual([false, false, false])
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

		await expect.poll(async () => new Date((await fetchTask(apiContext, userToken, 1)).due_date).toISOString())
			.toBe('2025-06-11T12:00:00.000Z')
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

test.describe('Bulk edit across pages', () => {
	const MEMOS = 5

	// Invoices fill more than one page; the memos never match the search.
	async function seedInvoicesAndMemos(apiContext: APIRequestContext) {
		const pageSize = await serverPageSize(apiContext)
		const invoices = pageSize + 5
		await createProjects(2)
		await TaskFactory.create(invoices + MEMOS, {
			id: '{increment}',
			project_id: 1,
			title: (i: number) => i <= invoices ? `Invoice ${i}` : `Memo ${i}`,
		}, false)
		// A parent and child on the list make its own total one lower than the tasks it selects.
		await TaskRelationFactory.create(1, {id: 1, task_id: 1, other_task_id: 2, relation_kind: 'subtask'}, false)
		await TaskRelationFactory.create(1, {id: 2, task_id: 2, other_task_id: 1, relation_kind: 'parenttask'}, false)
		return {pageSize, invoices}
	}

	async function selectEveryInvoice(page: Page, invoices: number) {
		await page.goto('/projects/1/1?s=Invoice')
		await expect(page.locator('.tasks .single-task').first()).toBeVisible()
		await page.locator('.tasks .single-task').first().click({modifiers: ['ControlOrMeta'], position: listEdge})
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await bar.getByRole('button', {name: 'Select all on this page'}).click()
		await bar.getByRole('button', {name: `Select all ${invoices} tasks`}).click()
		await expect(bar.getByRole('status')).toHaveText(`All ${invoices} tasks selected`)
		return bar
	}

	test('List: select all matching marks tasks beyond the page and leaves the rest alone', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const {invoices} = await seedInvoicesAndMemos(apiContext)
		const bar = await selectEveryInvoice(page, invoices)

		await bar.getByRole('button', {name: 'Mark done'}).click()
		const dialog = page.getByRole('dialog', {name: `Update ${invoices} tasks?`})
		await expect(dialog).toBeVisible()
		await dialog.getByRole('button', {name: 'Cancel'}).click()
		await expect(dialog).toHaveCount(0)
		await expect(bar.getByRole('status')).toHaveText(`All ${invoices} tasks selected`)
		expect((await fetchTask(apiContext, userToken, invoices)).done).toBe(false)

		const confirmedBulk = waitForBulk(page)
		await bar.getByRole('button', {name: 'Mark done'}).click()
		await page.getByRole('dialog', {name: `Update ${invoices} tasks?`}).getByRole('button', {name: 'Do it!'}).click()
		const response = await confirmedBulk
		expect(response.ok()).toBe(true)
		// A page of ids could not update more than the page holds.
		expect((await response.json()).tasks).toHaveLength(invoices)
		await expect(bar).toHaveCount(0)

		await page.reload()
		// First, last and a task the list shows only through its parent are all stored as done.
		for (const id of [1, 2, invoices]) {
			expect((await fetchTask(apiContext, userToken, id)).done).toBe(true)
		}
		for (const id of [invoices + 1, invoices + MEMOS]) {
			expect((await fetchTask(apiContext, userToken, id)).done).toBe(false)
		}
	})

	test('List: a priority for all matching keeps its popup open until confirmed', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const {invoices} = await seedInvoicesAndMemos(apiContext)
		const bar = await selectEveryInvoice(page, invoices)
		const popup = page.locator('.popup.is-open')
		const select = popup.getByRole('combobox', {name: 'Priority'})
		const setPriority = popup.getByRole('button', {name: 'Set priority'})
		const dialog = page.getByRole('dialog', {name: `Update ${invoices} tasks?`})

		await bar.getByRole('button', {name: 'Priority', exact: true}).click()
		await select.selectOption({label: 'Urgent'})

		await setPriority.click()
		await dialog.getByRole('button', {name: 'Cancel'}).click()
		await expect(dialog).toHaveCount(0)
		await expect(select).toHaveValue('4')
		await expect(setPriority).toBeFocused()

		await setPriority.click()
		await expect(dialog).toBeVisible()
		await page.keyboard.press('Escape')
		await expect(dialog).toHaveCount(0)
		await expect(setPriority).toBeFocused()

		const bulk = waitForBulk(page)
		await setPriority.click()
		await dialog.getByRole('button', {name: 'Do it!'}).click()
		expect((await bulk).ok()).toBe(true)
		await expect(bar).toHaveCount(0)
		await expect(page.locator('#main-content')).toBeFocused()

		for (const id of [1, invoices]) {
			expect((await fetchTask(apiContext, userToken, id)).priority).toBe(4)
		}
		expect((await fetchTask(apiContext, userToken, invoices + 1)).priority).toBe(0)
	})

	test('List: toggling a row leaves select all matching', async ({authenticatedPage: page, apiContext}) => {
		const {invoices} = await seedInvoicesAndMemos(apiContext)
		const bar = await selectEveryInvoice(page, invoices)

		await page.locator('.tasks .single-task').nth(1).click({modifiers: ['ControlOrMeta'], position: listEdge})
		await expect(bar.getByRole('status')).toHaveText(/^\d+ tasks selected$/)
		await expect(bar.getByRole('status')).not.toHaveText(`All ${invoices} tasks selected`)
		await expect(bar.getByRole('button', {name: `Select all ${invoices} tasks`})).toHaveCount(0)
	})
})

test.describe('Bulk edit on the kanban board', () => {
	const BACKLOG = 1
	const DOING = 2
	const DONE = 3

	const card = (page: Page, title: string) =>
		page.locator('li.task-item').filter({has: page.getByRole('link', {name: title, exact: true})})

	const bucket = (page: Page, id: number) => page.locator(`.kanban .bucket[data-bucket-id="${id}"]`)

	const ctrlClick = (page: Page, title: string) =>
		card(page, title).locator('.task-id').click({modifiers: ['ControlOrMeta']})

	async function seedBoard(titles = TITLES, project = {}, task = {}) {
		const inBacklog = titles.length / 2
		await ProjectFactory.create(1, project)
		await ProjectViewFactory.create(1, {
			id: 4,
			project_id: 1,
			view_kind: 3,
			bucket_configuration_mode: 1,
			default_bucket_id: BACKLOG,
			done_bucket_id: DONE,
		})
		await BucketFactory.create(3, {
			title: (i: number) => ['Backlog', 'Doing', 'Done'][i - 1],
			project_view_id: 4,
			position: (i: number) => i * 100,
		})
		await TaskFactory.create(titles.length, {
			project_id: 1,
			title: (i: number) => titles[i - 1],
			...task,
		})
		await TaskBucketFactory.create(titles.length, {
			bucket_id: (i: number) => i <= inBacklog ? BACKLOG : DOING,
			project_view_id: 4,
		})
		await TaskPositionFactory.create(titles.length, {
			project_view_id: 4,
			position: (i: number) => i * 100,
		})
	}

	async function openBoard(page: Page) {
		await page.goto('/projects/1/4')
		await expect(page.locator('li.task-item')).toHaveCount(TITLES.length)
		return page.getByRole('region', {name: 'Edit selected tasks'})
	}

	async function expectSelected(page: Page, titles: string[]) {
		for (const title of TITLES) {
			const selected = expect(card(page, title))
			await (titles.includes(title) ? selected : selected.not).toHaveClass(/(^|\s)is-selected(\s|$)/)
		}
	}

	test('Kanban: marking cards from two buckets done moves them to the done bucket', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard()
		const bar = await openBoard(page)

		await ctrlClick(page, TITLES[0])
		await ctrlClick(page, TITLES[2])
		await expectSelected(page, [TITLES[0], TITLES[2]])
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		const expectMoved = async () => {
			await expect(bucket(page, DONE).locator('li.task-item')).toHaveCount(2)
			await expect(bucket(page, DONE)).toContainText(TITLES[0])
			await expect(bucket(page, DONE)).toContainText(TITLES[2])
			await expect(bucket(page, BACKLOG).locator('li.task-item')).toHaveCount(1)
			await expect(bucket(page, DOING).locator('li.task-item')).toHaveCount(1)
		}

		const bulk = waitForBulk(page)
		await bar.getByRole('button', {name: 'Mark done'}).click()
		expect((await bulk).ok()).toBe(true)
		await expectMoved()
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		await page.reload()
		await expectMoved()
		expect(await bucketTaskIds(apiContext, userToken, 1, 4)).toMatchObject({
			[BACKLOG]: [2],
			[DOING]: [4],
			[DONE]: [1, 3],
		})
		for (const [id, done] of [[1, true], [2, false], [3, true], [4, false]] as const) {
			expect((await fetchTask(apiContext, userToken, id)).done).toBe(done)
		}
	})

	test('Kanban: marking a repeating card done moves it to the default bucket', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard(TITLES, {}, {repeat_after: 86400})
		const bar = await openBoard(page)

		await ctrlClick(page, TITLES[2])
		const bulk = waitForBulk(page)
		await bar.getByRole('button', {name: 'Mark done'}).click()
		expect((await bulk).ok()).toBe(true)

		await expect(bucket(page, BACKLOG)).toContainText(TITLES[2])
		await expect(bucket(page, DOING)).not.toContainText(TITLES[2])
		expect(await bucketTaskIds(apiContext, userToken, 1, 4)).toMatchObject({
			[BACKLOG]: [1, 2, 3],
			[DOING]: [4],
			[DONE]: [],
		})
		expect((await fetchTask(apiContext, userToken, 3)).done).toBe(false)
	})

	test('Kanban: ctrl-click on the title link selects without a new tab', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		await seedBoard()
		const bar = await openBoard(page)

		const link = card(page, TITLES[1]).getByRole('link', {name: TITLES[1]})
		await link.click({modifiers: ['ControlOrMeta']})
		await expectSelected(page, [TITLES[1]])
		await expect(bar.getByRole('status')).toHaveText('1 task selected')

		await link.click({modifiers: ['ControlOrMeta']})
		await expectSelected(page, [])
		await expect(bar).toHaveCount(0)

		await expect(page).toHaveURL(/\/projects\/1\/4$/)
		expect(page.context().pages()).toHaveLength(1)
		expect((await fetchTask(apiContext, userToken, 2)).done).toBe(false)
	})

	test('Kanban: shift-click selects and shrinks a range across buckets', async ({authenticatedPage: page}) => {
		await seedBoard()
		const bar = await openBoard(page)

		await ctrlClick(page, TITLES[0])
		await card(page, TITLES[2]).getByRole('link', {name: TITLES[2]}).click({modifiers: ['Shift']})
		await expectSelected(page, TITLES.slice(0, 3))
		await expect(bar.getByRole('status')).toHaveText('3 tasks selected')

		await card(page, TITLES[1]).locator('.task-id').click({modifiers: ['Shift']})
		await expectSelected(page, TITLES.slice(0, 2))
		await expect(page).toHaveURL(/\/projects\/1\/4$/)
		expect(page.context().pages()).toHaveLength(1)
	})

	test('Kanban: x toggles the focused card', async ({authenticatedPage: page}) => {
		await seedBoard()
		const bar = await openBoard(page)

		await card(page, TITLES[0]).focus()
		await expect(card(page, TITLES[0])).toBeFocused()
		await page.keyboard.press('x')
		await expectSelected(page, [TITLES[0]])

		await card(page, TITLES[3]).focus()
		await page.keyboard.press('x')
		await expectSelected(page, [TITLES[0], TITLES[3]])
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		await page.keyboard.press('x')
		await expectSelected(page, [TITLES[0]])

		// The title link is the card's tab stop.
		await card(page, TITLES[1]).getByRole('link', {name: TITLES[1]}).focus()
		await page.keyboard.press('x')
		await expectSelected(page, TITLES.slice(0, 2))
	})

	test('Kanban: Esc clears the selection', async ({authenticatedPage: page}) => {
		await seedBoard()
		const bar = await openBoard(page)

		await ctrlClick(page, TITLES[0])
		await ctrlClick(page, TITLES[3])
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')

		await page.keyboard.press('Escape')
		await expect(bar).toHaveCount(0)
		await expectSelected(page, [])
	})

	test('Kanban: cards of a collapsed bucket are never selected', async ({authenticatedPage: page}) => {
		await seedBoard()
		const bar = await openBoard(page)
		const doing = bucket(page, DOING)
		const collapse = async () => {
			await doing.locator('.bucket-header .dropdown.options .dropdown-trigger').click()
			await doing.locator('.bucket-header .dropdown-item').filter({hasText: 'Collapse'}).click()
			await expect(doing).toHaveClass(/is-collapsed/)
		}
		const selectAll = bar.getByRole('button', {name: /^Select all/})

		await collapse()
		await ctrlClick(page, TITLES[0])
		await selectAll.click()
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')
		await expect(selectAll).toHaveCount(0)

		await doing.locator('.bucket-header').click()
		await expect(doing).not.toHaveClass(/is-collapsed/)
		await expectSelected(page, TITLES.slice(0, 2))

		await selectAll.click()
		await expect(bar.getByRole('status')).toHaveText('4 tasks selected')
		await collapse()
		await expect(bar.getByRole('status')).toHaveText('2 tasks selected')
	})

	test('Kanban: a plain click opens the task while others are selected', async ({authenticatedPage: page}) => {
		await seedBoard()
		const bar = await openBoard(page)
		await ctrlClick(page, TITLES[0])
		await expect(bar.getByRole('status')).toHaveText('1 task selected')

		await card(page, TITLES[1]).locator('.task-id').click()
		await expect(page).toHaveURL(/\/tasks\/2$/)
		await expect(page.getByRole('heading', {name: TITLES[1]})).toBeVisible()
	})

	for (const {name, project} of [
		{name: 'a project shared read only', project: {owner_id: 2}},
		{name: 'an archived project', project: {is_archived: true}},
	]) {
		test(`Kanban: ${name} offers no selection`, async ({authenticatedPage: page, currentUser}) => {
			await UserFactory.create(1, {id: 2}, false)
			await seedBoard(TITLES, project)
			await UserProjectFactory.create(1, {project_id: 1, user_id: currentUser.id, permission: 0})
			const bar = await openBoard(page)

			await ctrlClick(page, TITLES[0])
			await card(page, TITLES[2]).locator('.task-id').click({modifiers: ['Shift']})
			await card(page, TITLES[3]).focus()
			await page.keyboard.press('x')

			await expectSelected(page, [])
			await expect(bar).toHaveCount(0)
			await expect(page).toHaveURL(/\/projects\/1\/4$/)
		})
	}

	test('Kanban: select all takes the loaded cards and never offers all matching', async ({
		authenticatedPage: page,
		apiContext,
	}) => {
		const perBucket = await serverPageSize(apiContext) + 5
		await seedBoard(Array.from({length: perBucket * 2}, (_, i) => `Card ${i + 1}`))
		await page.goto('/projects/1/4')
		const cards = page.locator('li.task-item')
		await expect(card(page, `Card ${perBucket + 1}`)).toBeVisible()
		const loaded = await cards.count()
		expect(loaded).toBeLessThan(perBucket * 2)

		await ctrlClick(page, 'Card 1')
		const bar = page.getByRole('region', {name: 'Edit selected tasks'})
		await expect(bar.getByRole('button', {name: 'Select all on this page'})).toHaveCount(0)
		await bar.getByRole('button', {name: /^Select all/}).click()
		await expect(bar.getByRole('status')).toHaveText(`${loaded} tasks selected`)
		await expect(page.locator('li.task-item.is-selected')).toHaveCount(loaded)
		await expect(bar.getByRole('button', {name: /^Select all/})).toHaveCount(0)
	})
})
