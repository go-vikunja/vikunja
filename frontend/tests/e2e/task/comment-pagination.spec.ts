import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {TaskCommentFactory} from '../../factories/task_comment'
import {createDefaultViews} from '../project/prepareProjects'

test.describe('Task comment pagination', () => {
	test.beforeEach(async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1)
		await createDefaultViews(1)
		await TaskFactory.create(1, {id: 1})
	})

	test('shows pagination when more comments than configured page size', async ({authenticatedPage: page, apiContext}) => {
		const response = await apiContext.get('info')
		const body = await response.json()
		const pageSize = body.max_items_per_page
		await TaskCommentFactory.create(pageSize + 10)
		await page.goto('/tasks/1')
		await expect(page.locator('.task-view .comments nav.pagination')).toBeVisible()
	})

	test('hides pagination when comments equal or fewer than configured page size', async ({authenticatedPage: page, apiContext}) => {
		const response = await apiContext.get('info')
		const body = await response.json()
		const pageSize = body.max_items_per_page
		await TaskCommentFactory.create(Math.max(1, pageSize - 10))
		await page.goto('/tasks/1')
		await expect(page.locator('.task-view .comments nav.pagination')).not.toBeVisible()
	})

	test('returns to the previous page when the last comment of a page is deleted', async ({authenticatedPage: page, apiContext}) => {
		const response = await apiContext.get('info')
		const {max_items_per_page: pageSize} = await response.json()
		await TaskCommentFactory.create(pageSize + 1)
		await page.goto('/tasks/1')
		const comments = page.locator('.task-view .comments .comment[id^="comment-"]')
		const pagination = page.locator('.task-view .comments nav.pagination')
		await expect(comments).toHaveCount(pageSize)
		await pagination.getByText('2', {exact: true}).click()
		await expect(comments).toHaveCount(1)

		await comments.getByRole('button', {name: 'Delete', exact: true}).click()
		await page.getByRole('dialog').getByRole('button', {name: 'Do it!'}).click()
		await expect(pagination).toHaveCount(0)
		await expect(comments).toHaveCount(pageSize)
	})
})
