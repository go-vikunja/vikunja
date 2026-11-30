import {test, expect} from '../../support/fixtures'
import {serverPageSize} from '../../support/pagination'

test.describe('API Tokens', () => {
	test('Pre-populates title from query parameter', async ({authenticatedPage: page}) => {
		await page.goto('/user/settings/api-tokens?title=My%20Test%20Token')
		await page.waitForLoadState('networkidle')

		// Form should be visible automatically
		const titleInput = page.locator('#apiTokenTitle')
		await expect(titleInput).toBeVisible({timeout: 5000})

		// Title should be pre-populated
		await expect(titleInput).toHaveValue('My Test Token')
	})

	test('Pre-selects scopes from query parameter', async ({authenticatedPage: page}) => {
		// Use actual scope names: tasks:create
		await page.goto('/user/settings/api-tokens?scopes=tasks:create')
		await page.waitForLoadState('networkidle')

		// Form should be visible automatically when scopes are provided
		const permissionsLabel = page.locator('label.label:has-text("Permissions")')
		await expect(permissionsLabel).toBeVisible({timeout: 5000})

		// The title input should be visible (form is shown)
		const titleInput = page.locator('#apiTokenTitle')
		await expect(titleInput).toBeVisible()

		// Find the div containing the "tasks" group by looking for the exact checkbox name
		const tasksGroupDiv = page.locator('.mbe-2').filter({
			has: page.getByRole('checkbox', {name: 'Checkbox tasks', exact: true}),
		})
		await expect(tasksGroupDiv).toBeVisible()

		// Within that group, find the specific "create" permission checkbox and verify it's checked
		const createCheckbox = tasksGroupDiv.getByRole('checkbox', {name: 'Checkbox create', exact: true})
		await expect(createCheckbox).toBeChecked()
	})

	test('Pre-populates both title and scopes from query parameters', async ({authenticatedPage: page}) => {
		await page.goto('/user/settings/api-tokens?title=Integration%20Token&scopes=labels:create')
		await page.waitForLoadState('networkidle')

		// Form should be visible automatically
		const titleInput = page.locator('#apiTokenTitle')
		await expect(titleInput).toBeVisible({timeout: 5000})
		await expect(titleInput).toHaveValue('Integration Token')

		// Permissions section should be visible
		const permissionsLabel = page.locator('label.label:has-text("Permissions")')
		await expect(permissionsLabel).toBeVisible()
	})

	test('Shows create form without query parameters', async ({authenticatedPage: page}) => {
		await page.goto('/user/settings/api-tokens')
		await page.waitForLoadState('networkidle')

		// Form should NOT be visible initially
		const titleInput = page.locator('#apiTokenTitle')
		await expect(titleInput).not.toBeVisible({timeout: 2000})

		// Click the create button to show the form
		const createButton = page.locator('button:has-text("Create a token")')
		await expect(createButton).toBeVisible()
		await createButton.click()

		// Now the form should be visible
		await expect(titleInput).toBeVisible()
	})
})

test('creates and revokes a scoped token with stored state surviving reload', async ({authenticatedPage: page, apiContext}) => {
	await page.goto('/user/settings/api-tokens?title=Stored%20token&scopes=tasks:read_all')
	const tasksGroup = page.locator('.mbe-2').filter({
		has: page.getByRole('checkbox', {name: 'Checkbox tasks', exact: true}),
	})
	await expect(page.locator('#apiTokenTitle')).toHaveValue('Stored token')
	await expect(tasksGroup.getByRole('checkbox', {name: 'Checkbox read all', exact: true})).toBeChecked()
	const created = page.waitForResponse(r => r.url().endsWith('/api/v2/tokens') && r.request().method() === 'POST')
	await page.getByRole('button', {name: 'Create token', exact: true}).click()
	const response = await created
	expect(response.ok()).toBe(true)
	const token = await response.json()
	await expect(page.locator('.message')).toContainText(token.token)
	await expect(page.locator('tbody')).toContainText('Stored token')
	await page.reload()
	await expect(page.locator('tbody')).toContainText('Stored token')
	await expect(page.locator('body')).not.toContainText(token.token)
	const usable = await apiContext.get('/api/v2/tasks', {headers: {Authorization: `Bearer ${token.token}`}})
	expect(usable.ok()).toBe(true)
	await page.getByRole('button', {name: 'Delete', exact: true}).click()
	await page.locator('[data-cy="modalPrimary"]').click()
	await expect(page.locator('tbody tr')).toHaveCount(0)
	await page.reload()
	await expect(page.locator('tbody tr')).toHaveCount(0)
	const revoked = await apiContext.get('/api/v2/tasks', {headers: {Authorization: `Bearer ${token.token}`}})
	expect(revoked.status()).toBe(401)
})

test('pages through more tokens than fit on one page', async ({authenticatedPage: page, apiContext, userToken}) => {
	const pageSize = await serverPageSize(apiContext)
	for (let i = 1; i <= pageSize + 1; i++) {
		const response = await apiContext.post('/api/v2/tokens', {
			headers: {Authorization: `Bearer ${userToken}`},
			data: {
				title: `Paged token ${i}`,
				permissions: {tasks: ['read_all']},
				expires_at: '2099-01-01T00:00:00Z',
			},
		})
		expect(response.ok()).toBe(true)
	}
	await page.goto('/user/settings/api-tokens')
	await expect(page.locator('tbody tr')).toHaveCount(pageSize)
	await page.locator('nav.pagination').getByText('2', {exact: true}).click()
	await expect(page).toHaveURL(/[?&]page=2/)
	await expect(page.locator('tbody tr')).toHaveCount(1)
	await page.reload()
	await expect(page.locator('tbody tr')).toHaveCount(1)
	await page.getByRole('button', {name: 'Delete', exact: true}).click()
	await page.locator('[data-cy="modalPrimary"]').click()
	await expect(page.locator('tbody tr')).toHaveCount(pageSize)
	await expect(page.locator('nav.pagination')).toHaveCount(0)
})

test('rotates a token after confirmation and shows the replacement once', async ({authenticatedPage: page, apiContext, userToken}) => {
	const response = await apiContext.post('/api/v2/tokens', {
		headers: {Authorization: `Bearer ${userToken}`},
		data: {title: 'Home Assistant', permissions: {tasks: ['read_all']}, expires_at: '2099-01-01T00:00:00Z'},
	})
	expect(response.ok()).toBe(true)
	const original = await response.json()
	const tasks = (token: string) => apiContext.get('/api/v2/tasks', {headers: {Authorization: `Bearer ${token}`}})
	await page.goto('/user/settings/api-tokens')
	const row = page.getByRole('row').filter({hasText: 'Home Assistant'})
	await expect(row).toBeVisible()
	const rotate = row.getByRole('button', {name: 'Rotate token'})
	await rotate.click()
	const dialog = page.getByRole('dialog', {name: /Rotate.*Home Assistant/})
	await dialog.getByRole('button', {name: 'Cancel'}).click()
	expect((await tasks(original.token)).ok()).toBe(true)
	await rotate.click()
	await dialog.getByRole('button', {name: 'Rotate token'}).click()
	const result = page.getByRole('dialog', {name: /New token/})
	const replacement = await result.locator('code').innerText()
	expect((await tasks(original.token)).status()).toBe(401)
	expect((await tasks(replacement)).ok()).toBe(true)
	await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
	await result.getByRole('button', {name: 'Copy token'}).click()
	await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(replacement)
	// Plain HTTP uses the selection-based clipboard fallback inside the dialog.
	await page.evaluate(async () => {
		await navigator.clipboard.writeText('')
		Object.defineProperty(navigator, 'clipboard', {configurable: true, value: undefined})
	})
	await result.getByRole('button', {name: 'Copy token'}).click()
	await page.evaluate(() => Reflect.deleteProperty(navigator, 'clipboard'))
	await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe(replacement)
	await result.getByRole('button', {name: 'Done'}).click()
	await expect(page.locator('body')).not.toContainText(replacement)
	await page.reload()
	await expect(row).toBeVisible()
	await expect(page.locator('body')).not.toContainText(replacement)
})
