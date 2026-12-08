import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {createDefaultViews} from '../project/prepareProjects'

test('a reference pushed through the API shows on the task without any attachments', async ({authenticatedPage: page, apiContext, userToken}) => {
	const headers = {Authorization: `Bearer ${userToken}`}
	const [project] = await ProjectFactory.create(1)
	await createDefaultViews(project.id)
	const [task] = await TaskFactory.create(1, {
		id: 1,
		project_id: project.id,
		title: 'Task with a pull request',
	})

	const pushed = await apiContext.put(`/api/v2/tasks/${task.id}/references`, {
		headers,
		data: {
			url: 'https://github.com/go-vikunja/vikunja/pull/1',
			title: 'Add task references',
			provider: 'github',
			kind: 'pull_request',
			status: {label: 'merged', tone: 'success'},
		},
	})
	expect(pushed.status()).toBe(200)

	await page.goto(`/tasks/${task.id}`)

	const reference = page.locator('.task-view .attachments [data-cy="task-reference"]')
	await expect(reference).toHaveCount(1)
	await expect(reference).toBeVisible()
	await expect(reference).toContainText('Add task references')
	await expect(reference).toHaveAttribute('href', 'https://github.com/go-vikunja/vikunja/pull/1')
	await expect(reference).toHaveAttribute('target', '_blank')
	await expect(reference).toHaveAttribute('rel', 'noopener noreferrer')
	await expect(reference.locator('.task-reference-kind')).toHaveText('pull_request')
	const status = reference.locator('.task-reference-status')
	await expect(status).toHaveText('merged')
	await expect(status).toHaveClass(/is-success/)
	await expect(page.locator('.task-view .attachments-count')).toHaveCount(0)
})
