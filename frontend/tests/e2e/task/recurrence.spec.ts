import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {BucketFactory} from '../../factories/bucket'
import {TaskBucketFactory} from '../../factories/task_buckets'
import {TaskRelationFactory} from '../../factories/task_relation'
import {TaskReminderFactory} from '../../factories/task_reminders'
import {createDefaultViews} from '../project/prepareProjects'

test.describe('Task recurrence', () => {
	test.beforeEach(async () => {
		await ProjectFactory.create(1, {id: 1})
	})

	test('sets repeat-every-day via preset button', async ({authenticatedPage: page, apiContext, userToken}) => {
		const [task] = await TaskFactory.create(1, {
			id: 1,
			project_id: 1,
			due_date: new Date(Date.now() + 86_400_000).toISOString(),
		}, false)
		await page.goto(`/tasks/${task.id}`)

		await page.locator('.task-view .property-repeat .property-value-button').click()

		const save = page.waitForResponse(r =>
			new URL(r.url()).pathname.endsWith(`/tasks/${task.id}`) && r.request().method() === 'PATCH',
		)
		await page.getByRole('button', {name: 'Every Day'}).click()
		expect((await save).ok()).toBeTruthy()
		const response = await apiContext.get(`/api/v2/tasks/${task.id}`, {headers: {Authorization: `Bearer ${userToken}`}})
		expect((await response.json()).repeat_after).toBe(86400)
	})

	for (const view of ['task detail', 'project list', 'Kanban board', 'related tasks']) {
		test(`completing and undoing a recurring task from the ${view}`, async ({
			authenticatedPage: page,
			apiContext,
			userToken,
		}) => {
			await createDefaultViews(1)
			const day = 86_400_000
			const due = Math.floor(Date.now() / 1000) * 1000 + 2 * day
			const [task] = await TaskFactory.create(1, {
				id: 1,
				project_id: 1,
				start_date: new Date(due - day).toISOString(),
				due_date: new Date(due).toISOString(),
				end_date: new Date(due + day).toISOString(),
				repeat_after: 86400,
			})
			await TaskReminderFactory.create(1, {
				task_id: task.id,
				reminder: new Date(due - 3_600_000).toISOString(),
			})

			async function expectSchedule(expectedDue: number) {
				const response = await apiContext.get(`/api/v2/tasks/${task.id}`, {
					headers: {Authorization: `Bearer ${userToken}`},
				})
				expect(response.ok()).toBe(true)
				const saved = await response.json()
				expect(saved.done).toBe(false)
				expect(Date.parse(saved.start_date)).toBe(expectedDue - day)
				expect(Date.parse(saved.due_date)).toBe(expectedDue)
				expect(Date.parse(saved.end_date)).toBe(expectedDue + day)
				expect(Date.parse(saved.reminders[0].reminder)).toBe(expectedDue - 3_600_000)
			}

			if (view === 'task detail') {
				await page.goto(`/tasks/${task.id}`)
				await page.getByRole('button', {name: 'Mark task done!'}).click()
			} else if (view === 'project list') {
				await page.goto('/projects/1/1')
				await page.locator(`[data-task-id="${task.id}"] .fancy-checkbox`).click()
			} else if (view === 'Kanban board') {
				const [bucket] = await BucketFactory.create(1, {project_view_id: 4})
				await TaskBucketFactory.create(1, {
					project_view_id: 4,
					bucket_id: bucket.id,
					task_id: task.id,
				})
				await page.goto('/projects/1/4')
				await page.locator('.kanban-card').getByRole('link', {name: task.title}).click({
					modifiers: ['ControlOrMeta'],
				})
			} else {
				const [parent] = await TaskFactory.create(1, {id: 2}, false)
				await TaskRelationFactory.create(1, {
					task_id: parent.id,
					other_task_id: task.id,
				})
				await page.goto(`/tasks/${parent.id}`)
				await page.locator('.related-tasks .task-done-checkbox').click()
			}

			const undo = page.locator('.global-notification').getByRole('button', {name: 'Undo', exact: true})
			await expect(undo).toBeVisible()
			await expectSchedule(due + day)

			const undone = page.waitForResponse(r =>
				new URL(r.url()).pathname.endsWith(`/tasks/${task.id}`) && r.request().method() === 'PATCH',
			)
			await undo.click()
			expect((await undone).ok()).toBe(true)
			await expectSchedule(due)
		})
	}

	test('monthly repeat mode hides the amount field', async ({authenticatedPage: page}) => {
		const [task] = await TaskFactory.create(1, {id: 1, project_id: 1}, false)
		await page.goto(`/tasks/${task.id}`)

		await page.locator('.task-view .property-repeat .property-value-button').click()

		await expect(page.locator('#repeatMode')).toBeVisible()
		// Amount input is visible in the default repeat mode
		await expect(page.locator('input[placeholder*="amount" i]')).toHaveCount(1)

		await page.locator('#repeatMode').selectOption({label: 'Monthly'})

		await expect(page.locator('input[placeholder*="amount" i]')).toHaveCount(0)
	})
})
