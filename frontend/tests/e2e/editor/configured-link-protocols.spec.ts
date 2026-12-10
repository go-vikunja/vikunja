import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'

test('saves a configured protocol in a task description', async ({authenticatedPage: page, apiContext, userToken}) => {
	// The E2E harness serves the frontend separately from the API. Supply the
	// setting that the server embeds when it serves the frontend itself.
	await page.addInitScript(() => {
		window.ADDITIONAL_LINK_PROTOCOLS = ['codex']
	})
	const [project] = await ProjectFactory.create(1)
	const [task] = await TaskFactory.create(1, {project_id: project.id, description: '<p>Open thread</p>'})
	const href = 'codex://threads/01234567-89ab-4cde-8fab-0123456789ab'

	await page.goto(`/tasks/${task.id}`)
	const description = page.locator('.task-view .details.content.description')
	await description.getByRole('button', {name: 'Edit', exact: true}).click()
	const editor = description.locator('.ProseMirror')
	await editor.click()
	await editor.press('ControlOrMeta+a')
	await description.locator('.editor-toolbar__button').filter({hasText: 'Link'}).click()
	const input = page.getByPlaceholder('URL', {exact: true})
	await input.fill(href)
	await input.press('Enter')
	await expect(editor.getByRole('link', {name: 'Open thread'})).toHaveAttribute('href', href)

	await description.getByRole('button', {name: 'Save', exact: true}).click()
	await expect(editor).toHaveAttribute('contenteditable', 'false')
	await page.reload()
	await expect(editor.getByRole('link', {name: 'Open thread'})).toHaveAttribute('href', href)

	const response = await apiContext.get(`tasks/${task.id}`, {headers: {Authorization: `Bearer ${userToken}`}})
	expect(response.ok()).toBeTruthy()
	expect((await response.json()).description).toContain(`href="${href}"`)
})
