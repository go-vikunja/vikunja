import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {createDefaultViews} from '../project/prepareProjects'

test.describe('Task by project ref and index', () => {
	test.beforeEach(async () => {
		await ProjectFactory.create(1, {id: 1, identifier: 'PROJ'})
		await createDefaultViews(1)
		await TaskFactory.create(1, {id: 3, index: 5, title: 'Indexed task'})
	})

	test('Opens a task by project identifier', async ({authenticatedPage: page}) => {
		await page.goto('/tasks/proj-5')
		await expect(page).toHaveURL(/\/tasks\/3$/)
		await expect(page.locator('.task-view h1.title.input')).toContainText('Indexed task')
	})

	test('Opens a task by project id', async ({authenticatedPage: page}) => {
		await page.goto('/tasks/1-5')
		await expect(page).toHaveURL(/\/tasks\/3$/)
		await expect(page.locator('.task-view h1.title.input')).toContainText('Indexed task')
	})

	test('Shows a 404 for an unknown index', async ({authenticatedPage: page}) => {
		await page.goto('/tasks/PROJ-99')
		await expect(page.locator('body')).toContainText('Not found')
		await expect(page).toHaveURL(/\/tasks\/PROJ-99$/)
	})
})
