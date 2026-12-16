import {test, expect} from '../../support/fixtures'
import {UserFactory} from '../../factories/user'
import {ProjectFactory} from '../../factories/project'
import {UserProjectFactory} from '../../factories/users_project'
import {TeamFactory} from '../../factories/team'
import {TeamMemberFactory} from '../../factories/team_member'
import {LicenseFactory} from '../../factories/license'
import {login} from '../../support/authenticateUser'
import {createDefaultViews} from '../project/prepareProjects'

const ADMIN_ID = 1
const GUEST_ID = 2
const MEMBER_ID = 3
const BOUND_PROJECT = 1
const CHILD_PROJECT = 2
const OTHER_PROJECT = 3

async function seed({pending = false}: {pending?: boolean} = {}) {
	const [admin] = await UserFactory.create(1, {id: ADMIN_ID, username: 'instance-admin', is_admin: true})
	const [guest] = await UserFactory.create(1, {
		id: GUEST_ID,
		username: 'guest-user',
		email: 'guest-user@example.com',
		is_guest: true,
		default_project_id: BOUND_PROJECT,
		status: pending ? 1 : 0,
	}, false)
	const [member] = await UserFactory.create(1, {id: MEMBER_ID, username: 'regular-member'}, false)
	await ProjectFactory.create(1, {id: BOUND_PROJECT, title: 'Guest project', owner_id: ADMIN_ID})
	await ProjectFactory.create(1, {
		id: CHILD_PROJECT,
		title: 'Guest child project',
		owner_id: ADMIN_ID,
		parent_project_id: BOUND_PROJECT,
	}, false)
	await ProjectFactory.create(1, {id: OTHER_PROJECT, title: 'Unrelated project', owner_id: ADMIN_ID}, false)
	for (const id of [BOUND_PROJECT, CHILD_PROJECT, OTHER_PROJECT]) {
		await createDefaultViews(id, id * 4 - 3)
	}
	await UserProjectFactory.create(1, {project_id: BOUND_PROJECT, user_id: GUEST_ID, permission: 1})
	return {admin, guest, member}
}

test.beforeEach(async () => { await LicenseFactory.enable(['guest_users', 'admin_panel']) })
test.afterEach(async () => { await LicenseFactory.disable() })

test('without a mailer the share dialog has no invite form', async ({page, apiContext}) => {
	const {admin} = await seed()
	const info = await (await apiContext.get('/api/v2/info')).json()
	// admin_panel proves the license is active, so the missing guest_users comes from the mailer.
	expect(info.enabled_pro_features).toContain('admin_panel')
	expect(info.enabled_pro_features).not.toContain('guest_users')

	await login(page, apiContext, admin)
	await page.goto(`/projects/${BOUND_PROJECT}/settings/share`)
	const section = page.getByRole('heading', {name: 'Shared with these users', exact: true}).locator('..')
	await expect(section.getByRole('combobox', {name: 'Search for a user to share this project with'})).toBeVisible()
	await expect(page.getByTestId('guest-invite-form')).toHaveCount(0)
})

test('guests only see their project tree and no hidden entries', async ({page, apiContext}) => {
	const {guest} = await seed()
	await login(page, apiContext, guest)
	await page.goto(`/projects/${BOUND_PROJECT}`)

	const nav = page.getByRole('navigation', {name: 'Projects'})
	await expect(nav.getByRole('link', {name: 'Guest project'})).toBeVisible()
	await expect(nav.getByRole('link', {name: 'Guest child project'})).toBeVisible()
	await expect(nav.getByRole('link', {name: 'Unrelated project'})).toHaveCount(0)

	const menu = nav.locator(`[data-project-id="${BOUND_PROJECT}"] > .navigation-item`).locator('.dropdown-menu')
	await nav.getByRole('button', {name: 'Open project settings menu'}).first().click()
	await expect(menu.getByText('Subscribe', {exact: true})).toBeVisible()
	await expect(menu.getByRole('link', {name: 'Edit', exact: true})).toHaveCount(0)
	await expect(menu.getByRole('link', {name: 'Share', exact: true})).toHaveCount(0)

	const main = page.getByRole('navigation', {name: 'Main navigation'})
	await expect(main.getByRole('link', {name: 'Labels'})).toBeVisible()
	await expect(main.getByRole('link', {name: 'Teams'})).toHaveCount(0)
	await expect(main.getByRole('link', {name: 'Trash'})).toHaveCount(0)

	await page.goto('/projects')
	await expect(page.getByTestId('show-archived-check')).toBeVisible()
	await expect(page.getByTestId('new-project')).toHaveCount(0)

	for (const path of [
		'/teams',
		'/projects/new',
		`/projects/${BOUND_PROJECT}/settings/share`,
		'/trash',
		'/user/settings/deletion',
	]) {
		await page.goto(path)
		await expect(page).toHaveURL(new RegExp(`/projects/${BOUND_PROJECT}(/|$)`))
		await expect(page).not.toHaveURL(/settings|teams|new|trash/)
	}
})

test('a regular user keeps the entries guests lose', async ({page, apiContext}) => {
	const {member} = await seed()
	await login(page, apiContext, member)
	await page.goto('/teams')
	await expect(page).toHaveURL(/\/teams$/)
	await expect(page.getByRole('navigation', {name: 'Main navigation'}).getByRole('link', {name: 'Teams'})).toBeVisible()
	await page.goto('/projects')
	await expect(page.getByTestId('new-project')).toBeVisible()
})

test('pending guests are listed with a badge and can be removed', async ({page, apiContext}) => {
	const {admin} = await seed({pending: true})
	const {token} = await login(page, apiContext, admin)
	const headers = {Authorization: `Bearer ${token}`}
	await page.goto(`/projects/${BOUND_PROJECT}/settings/share`)

	const row = page.getByRole('row').filter({hasText: 'guest-user'})
	await expect(row.getByTestId('guest-badge')).toBeVisible()
	await expect(row.getByTestId('guest-pending-badge')).toBeVisible()
	await expect(row.getByTestId('guest-email')).toHaveText('guest-user@example.com')

	const members = async () => (await (await apiContext.get(`/api/v2/projects/${BOUND_PROJECT}/users`, {headers})).json())
	const listed = (await members()).items
	expect(listed).toContainEqual(expect.objectContaining({username: 'guest-user', is_guest: true, pending: true}))

	await row.getByRole('button', {name: 'Remove this user'}).click()
	await page.locator('dialog[open]').getByRole('button', {name: 'Do it!'}).click()
	await expect(row).toHaveCount(0)
	await page.reload()
	await expect(page.getByRole('heading', {name: 'Shared with these users', exact: true})).toBeVisible()
	await expect(page.getByRole('row').filter({hasText: 'guest-user'})).toHaveCount(0)
	const after = await members()
	expect(JSON.stringify(after)).not.toContain('guest-user')
})

test('the team member search does not offer a guest', async ({page, apiContext}) => {
	const {admin} = await seed()
	await TeamFactory.create(1, {id: 1, name: 'Picker team'})
	await TeamMemberFactory.create(1, {team_id: 1, user_id: ADMIN_ID, admin: true})
	await login(page, apiContext, admin)
	await page.goto('/teams/1/edit')

	const multiselect = page.locator('.card').filter({hasText: 'Team Members'}).locator('.card-content .multiselect')
	const input = multiselect.locator('.input-wrapper input')
	const results = multiselect.locator('.search-results')

	await input.click()
	await input.pressSequentially('regular-member', {delay: 10})
	await expect(results).toContainText('regular-member')

	await input.press('ControlOrMeta+a')
	await input.press('Backspace')
	const searched = page.waitForResponse(r => r.url().includes('/users') && r.url().includes('guest-user'))
	await input.pressSequentially('guest-user', {delay: 10})
	expect((await searched).ok()).toBe(true)
	await expect(results.getByText('guest-user')).toHaveCount(0)
})

test('promoting a guest gives the user the full UI after a new login', async ({page, apiContext, browser, baseURL}) => {
	const {admin, guest} = await seed()
	const {token} = await login(page, apiContext, admin)
	await page.goto('/admin/users')
	await page.getByTestId('admin-guests-filter').check()
	const row = page.getByRole('row', {name: /guest-user/})
	await expect(row).toBeVisible()
	await expect(row.getByTestId('guest-badge')).toBeVisible()
	await row.getByRole('button', {name: 'Details', exact: true}).click()
	const promoted = page.waitForResponse(r => (
		r.url().endsWith(`/admin/users/${GUEST_ID}/promote`) &&
		r.request().method() === 'POST'
	))
	await page.getByTestId('admin-promote-guest').click()
	expect((await promoted).ok()).toBe(true)

	await page.reload()
	await page.getByTestId('admin-guests-filter').check()
	await expect(page.getByRole('row', {name: /guest-user/})).toHaveCount(0)
	const stored = await apiContext.get('/api/v2/admin/users?s=guest-user', {headers: {Authorization: `Bearer ${token}`}})
	const entry = (await stored.json()).items.find((u: {username: string}) => u.username === 'guest-user')
	expect(entry.is_guest).toBeFalsy()

	const context = await browser.newContext({baseURL})
	try {
		const guestPage = await context.newPage()
		await login(guestPage, apiContext, guest)
		await guestPage.goto('/projects')
		await expect(guestPage.getByTestId('new-project')).toBeVisible()
		await guestPage.goto('/teams')
		await expect(guestPage).toHaveURL(/\/teams$/)
	} finally {
		await context.close()
	}
})
