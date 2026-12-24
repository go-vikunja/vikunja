import {test, expect} from '../../support/fixtures'
import type {Page} from '@playwright/test'
import dayjs from 'dayjs'
import {TaskFactory} from '../../factories/task'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {updateUserSettings} from '../../support/updateUserSettings'

test.describe('Project View Gantt', () => {
	test.describe('Include subprojects', () => {
		async function createParentWithSubproject() {
			await ProjectFactory.create(1, {id: 1, title: 'Parent Project'})
			await ProjectFactory.create(1, {id: 2, title: 'Subproject', parent_project_id: 1}, false)
			await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
			await ProjectViewFactory.create(1, {id: 3, project_id: 2, view_kind: 1}, false)
		}

		function includeSubprojectsCheckbox(page: Page) {
			return page.locator('label.base-checkbox__label').filter({hasText: 'Include subprojects'})
		}

		test('Stays checked after toggling it', async ({authenticatedPage: page}) => {
			await createParentWithSubproject()

			await page.goto('/projects/1/2')

			const checkbox = includeSubprojectsCheckbox(page)
			await expect(checkbox).toBeVisible()
			await checkbox.click()

			await expect(checkbox.locator('input[type="checkbox"]')).toBeChecked()
			await expect(page).toHaveURL(/include_subprojects=true/)

			// The gantt filters rebuild the url, and the flag has to survive that.
			await page.waitForLoadState('networkidle')
			await expect(checkbox.locator('input[type="checkbox"]')).toBeChecked()
		})

		test('Survives a change to the other gantt filters', async ({authenticatedPage: page}) => {
			await createParentWithSubproject()

			await page.goto('/projects/1/2')

			const checkbox = includeSubprojectsCheckbox(page)
			await checkbox.click()
			await expect(checkbox.locator('input[type="checkbox"]')).toBeChecked()

			await page.locator('label.base-checkbox__label').filter({hasText: 'Show tasks without date'}).click()

			await expect(page).toHaveURL(/include_subprojects=true/)
			await expect(checkbox.locator('input[type="checkbox"]')).toBeChecked()
		})
	})

	test('Shows the correct start of the week in the date picker', async ({authenticatedPage: page, apiContext, userToken}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})

		// Set the week start to Monday (1)
		await updateUserSettings(apiContext, userToken, {week_start: 1})

		await page.goto('/projects/1/2')
		// Reload to ensure settings are loaded fresh from the API
		await page.reload()
		await page.waitForLoadState('networkidle')

		// Open the date range picker
		const dateInput = page.locator('.project-gantt .gantt-options .date-range-input__trigger')
		await expect(dateInput).toBeVisible()
		await dateInput.click()

		// Wait for the calendar to be visible and open
		const calendar = page.locator('.project-gantt .date-range-input .popup.is-open')
		await expect(calendar).toBeVisible({timeout: 10000})

		// Verify the first weekday in the calendar is Monday
		const firstWeekday = calendar.locator('.calendar-month__weekday').first()
		await expect(firstWeekday).toHaveText(/^Mo/i)
	})

	test('Hides tasks with no dates', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const tasks = await TaskFactory.create(1)
		await page.goto('/projects/1/2')

		await expect(page.locator('.gantt-rows')).not.toContainText(tasks[0].title)
	})

	test('Shows tasks from the current and next month', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const now = Date.UTC(2022, 8, 25)
		await page.clock.install({time: new Date(now)})

		const nextMonth = new Date(now)
		nextMonth.setDate(1)
		nextMonth.setMonth(9)

		await page.goto('/projects/1/2')

		await expect(page.locator('.gantt-timeline-months')).toContainText(dayjs(now).format('MMMM YYYY'))
		await expect(page.locator('.gantt-timeline-months')).toContainText(dayjs(nextMonth).format('MMMM YYYY'))
	})

	test('Shows tasks with dates', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const now = new Date()
		const tasks = await TaskFactory.create(1, {
			start_date: now.toISOString(),
			end_date: new Date(new Date(now).setDate(now.getDate() + 4)).toISOString(),
		})
		await page.goto('/projects/1/2')

		await expect(page.locator('.gantt-rows')).not.toBeEmpty()
		await expect(page.locator('.gantt-rows')).toContainText(tasks[0].title)
	})

	test('Shows tasks with no dates after enabling them', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const tasks = await TaskFactory.create(1, {
			start_date: null,
			end_date: null,
		})
		await page.goto('/projects/1/2')

		await page.locator('.gantt-options .fancy-checkbox').filter({hasText: 'Show tasks without date'}).click()

		await expect(page.locator('.gantt-rows')).not.toBeEmpty()
		await expect(page.locator('.gantt-rows')).toContainText(tasks[0].title)
	})

	test('Drags a task around', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const taskUpdatePromise = page.waitForResponse(response =>
			response.url().includes('/tasks/') && response.request().method() === 'PATCH',
		)

		const now = new Date()
		await TaskFactory.create(1, {
			start_date: now.toISOString(),
			end_date: new Date(new Date(now).setDate(now.getDate() + 4)).toISOString(),
		})
		await page.goto('/projects/1/2')

		const bar = page.locator('.gantt-rows .gantt-row-bars .gantt-bar').first()
		const barBox = await bar.boundingBox()

		if (barBox) {
			const startX = barBox.x + barBox.width / 2
			const startY = barBox.y + barBox.height / 2

			// Trigger pointer events
			await bar.dispatchEvent('pointerdown', {clientX: startX, clientY: startY, pointerId: 1, which: 1})
			await page.waitForTimeout(100)
			await bar.dispatchEvent('pointermove', {clientX: startX + 10, clientY: startY, pointerId: 1})
			await bar.dispatchEvent('pointermove', {clientX: startX + 150, clientY: startY, pointerId: 1})
			await bar.dispatchEvent('pointerup', {clientX: startX + 150, clientY: startY, pointerId: 1})
		}

		await taskUpdatePromise
	})

	test('Should change the query parameters when selecting a date range', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const now = Date.UTC(2022, 10, 9)
		await page.clock.install({time: new Date(now)})

		await page.goto('/projects/1/2')

		await page.locator('.project-gantt .gantt-options .date-range-input__trigger').click()
		await page.locator('.project-gantt .date-range-input .calendar-month__day').first().click()
		await page.locator('.project-gantt .date-range-input .calendar-month__day').last().click()

		await expect(page).toHaveURL(/dateFrom=2022-09-25/)
		await expect(page).toHaveURL(/dateTo=2022-11-05/)
	})

	test('Should change the date range based on date query parameters', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		await page.goto('/projects/1/2?dateFrom=2022-09-25&dateTo=2022-11-05')

		await expect(page.locator('.gantt-timeline-months')).toContainText('September 2022')
		await expect(page.locator('.gantt-timeline-months')).toContainText('October 2022')
		await expect(page.locator('.gantt-timeline-months')).toContainText('November 2022')
		await expect(page.locator('.project-gantt .gantt-options .date-range-input__trigger')).toHaveText('Sep 25, 2022 – Nov 5, 2022')
	})

	test('Should open a task when double clicked on it', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const now = new Date()
		const tasks = await TaskFactory.create(1, {
			start_date: dayjs(now).toISOString(),
			end_date: dayjs(now.setDate(now.getDate() + 4)).toISOString(),
		})
		await page.goto('/projects/1/2')

		await page.locator('.gantt-container .gantt-row-bars .gantt-bar').dblclick()

		await expect(page).toHaveURL(new RegExp(`/tasks/${tasks[0].id}`))
	})

	test('Should preserve date range query parameters after opening and closing a task modal', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		await TaskFactory.create(1, {
			start_date: new Date(2022, 9, 1).toISOString(),
			end_date: new Date(2022, 9, 5).toISOString(),
		})
		await page.goto('/projects/1/2?dateFrom=2022-09-25&dateTo=2022-11-05')

		// Verify the date range is shown
		await expect(page).toHaveURL(/dateFrom=2022-09-25/)
		await expect(page).toHaveURL(/dateTo=2022-11-05/)

		// Double-click the task to open the modal
		await page.locator('.gantt-container .gantt-row-bars .gantt-bar').dblclick()
		await expect(page).toHaveURL(/\/tasks\//)

		// Close the modal
		await page.locator('dialog[open] .modal-container > .close').click()

		// Verify the date range query parameters are preserved
		await expect(page).toHaveURL(/dateFrom=2022-09-25/)
		await expect(page).toHaveURL(/dateTo=2022-11-05/)
	})

	test('Moves and opens a dragged task with the keyboard', async ({authenticatedPage: page, apiContext, userToken}) => {
		await ProjectFactory.create(1)
		await ProjectViewFactory.create(1, {id: 2, project_id: 1, view_kind: 1})
		const today = dayjs().startOf('day')
		const [, task] = await TaskFactory.create(2, {
			start_date: (i: number) => today.add(i, 'day').hour(9).toISOString(),
			end_date: (i: number) => today.add(i + 4, 'day').hour(17).toISOString(),
		})
		await page.goto('/projects/1/2')

		const waitForSave = () => page.waitForResponse(response =>
			response.url().includes('/tasks/') && response.request().method() === 'PATCH',
		)
		const bar = page.locator('.gantt-row-bars').filter({hasText: task.title}).locator('.gantt-bar')
		await bar.hover()
		const {x, y, width, height} = (await bar.boundingBox())!
		const startX = x + width / 2
		const startY = y + height / 2

		await page.mouse.down()
		await page.mouse.move(startX + 10, startY)
		await page.mouse.move(startX + 3 * width / 5, startY)
		const dragSaved = waitForSave()
		await page.mouse.up()
		await dragSaved

		const keySaved = waitForSave()
		await page.keyboard.press('ArrowRight')
		await keySaved

		const stored = await (await apiContext.get(`tasks/${task.id}`, {
			headers: {Authorization: `Bearer ${userToken}`},
		})).json()
		expect(dayjs(stored.start_date).diff(today, 'day')).toBe(6)
		expect(dayjs(stored.end_date).diff(today, 'day')).toBe(10)

		await page.keyboard.press('Enter')
		await expect(page).toHaveURL(new RegExp(`/tasks/${task.id}$`))
	})
})
