import {randomBytes, randomInt} from 'node:crypto'
import type {APIRequestContext, Browser, Page, PlaywrightWorkerArgs} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {Factory} from '../../support/factory'
import {UserFactory} from '../../factories/user'
import {ProjectFactory} from '../../factories/project'
import {UserProjectFactory} from '../../factories/users_project'
import {LicenseFactory} from '../../factories/license'
import {TEST_PASSWORD} from '../../support/constants'
import {apiRootUrl} from '../../support/apiUrl'
import {createDefaultViews} from '../project/prepareProjects'

// These tests need Mailpit and the mail-enabled API, see ../README.md.
// The mail API is shared with the registration specs, so nothing here truncates it.
const mailerRoot = apiRootUrl(process.env.MAILER_API_URL || 'http://127.0.0.1:3457')
const mailpitUrl = process.env.MAILPIT_URL || 'http://127.0.0.1:8025'

async function onMailer<T>(playwright: PlaywrightWorkerArgs['playwright'], fn: () => Promise<T>): Promise<T> {
	const mailer = await playwright.request.newContext({baseURL: `${mailerRoot}/api/v1/`})
	const previous = Factory.request
	Factory.setRequestContext(mailer)
	try {
		return await fn()
	} finally {
		Factory.setRequestContext(previous)
		await mailer.dispose()
	}
}

async function seedMailer(playwright: PlaywrightWorkerArgs['playwright']) {
	const suffix = randomBytes(4).toString('hex')
	const base = 100000 + randomInt(800000) * 10
	const ids = {admin: base, project: base, otherProject: base + 1}
	const admin = {username: `admin-${suffix}`, email: `admin-${suffix}@example.com`}
	await onMailer(playwright, async () => {
		await LicenseFactory.enable(['guest_users'])
		await UserFactory.create(1, {id: ids.admin, ...admin, is_admin: true}, false)
		await ProjectFactory.create(1, {id: ids.project, title: `Guest project ${suffix}`, owner_id: ids.admin}, false)
		await ProjectFactory.create(1, {id: ids.otherProject, title: `Unrelated ${suffix}`, owner_id: ids.admin}, false)
		await createDefaultViews(ids.project, ids.project * 4)
		await createDefaultViews(ids.otherProject, ids.project * 4 + 4)
	})
	return {ids, admin, suffix, projectTitle: `Guest project ${suffix}`, otherTitle: `Unrelated ${suffix}`}
}

async function mailerLogin(request: APIRequestContext, username: string, password = TEST_PASSWORD) {
	const response = await request.post(`${mailerRoot}/api/v2/login`, {data: {username, password}})
	expect(response.ok()).toBe(true)
	return (await response.json()).token as string
}

async function newMailerPage(browser: Browser, baseURL: string | undefined, token?: string) {
	const context = await browser.newContext({baseURL: new URL('/', baseURL).href})
	await context.addInitScript(({url, token}) => {
		localStorage.setItem('API_URL', url)
		window.API_URL = url
		if (token) localStorage.setItem('token', token)
	}, {url: mailerRoot, token})
	return {context, page: await context.newPage()}
}

async function inviteLinks(request: APIRequestContext, email: string, count: number) {
	let links: string[] = []
	await expect.poll(async () => {
		const search = await request.get(new URL('/api/v1/search', mailpitUrl).href, {params: {query: `to:${email}`}})
		const result: {messages: {ID: string}[]} = await search.json()
		// Mailpit lists newest first.
		links = []
		for (const message of result.messages.slice().reverse()) {
			const mailRes = await request.get(new URL(`/api/v1/message/${message.ID}`, mailpitUrl).href)
			const mail: {Text: string} = await mailRes.json()
			const link = mail.Text.match(/https?:\/\/[^\s<>]+#guestInvite=[^\s<>]+/)?.[0]
			if (link) links.push(link)
		}
		return links.length
	}, {timeout: 20000, message: 'Invite mail arrives in Mailpit'}).toBe(count)
	return links
}

async function openInvite(page: Page, link: string) {
	await page.goto(new URL('/', link).pathname + new URL(link).hash)
}

test('an instance admin invites a guest who accepts from the mail and sees only that project', async ({browser, baseURL, request, playwright}) => {
	const {ids, admin, suffix, projectTitle, otherTitle} = await seedMailer(playwright)
	const token = await mailerLogin(request, admin.username)
	const guestEmail = `guest-${suffix}@example.com`
	const adminCtx = await newMailerPage(browser, baseURL, token)
	const guestCtx = await newMailerPage(browser, baseURL)
	try {
		const page = adminCtx.page
		await page.goto(`/projects/${ids.project}/settings/share`)
		const form = page.getByTestId('guest-invite-form')
		await form.getByTestId('guest-invite-email').fill(guestEmail)
		await form.getByTestId('guest-invite-permission').selectOption('1')
		const invited = page.waitForResponse(r => (
			r.url().endsWith(`/projects/${ids.project}/guests`) &&
			r.request().method() === 'POST'
		))
		await form.getByTestId('guest-invite-submit').click()
		expect((await invited).status()).toBe(201)

		const row = page.getByRole('row').filter({hasText: guestEmail})
		await expect(row.getByTestId('guest-pending-badge')).toBeVisible()
		await page.reload()
		await expect(row.getByTestId('guest-pending-badge')).toBeVisible()

		const [link] = await inviteLinks(request, guestEmail, 1)
		const guest = guestCtx.page
		await openInvite(guest, link)
		await expect(guest).toHaveURL(/\/guest-invite/)
		await guest.locator('#name').fill('Guest Person')
		await guest.locator('#password').fill('a-long-guest-password')
		await guest.getByRole('button', {name: 'Create my account'}).click()
		await expect(guest).toHaveURL(new RegExp(`/projects/${ids.project}(/|$)`))
		const nav = guest.getByRole('navigation', {name: 'Projects'})
		await expect(nav.getByRole('link', {name: projectTitle})).toBeVisible()
		await expect(nav.getByRole('link', {name: otherTitle})).toHaveCount(0)
		await expect(
			guest.getByRole('navigation', {name: 'Main navigation'}).getByRole('link', {name: 'Teams'}),
		).toHaveCount(0)

		await page.reload()
		await expect(row.getByTestId('guest-badge')).toBeVisible()
		await expect(row.getByTestId('guest-pending-badge')).toHaveCount(0)
		const stored = await request.get(`${mailerRoot}/api/v2/projects/${ids.project}/users`, {
			headers: {Authorization: `Bearer ${token}`},
		})
		expect((await stored.json()).items).toContainEqual(expect.objectContaining({
			email: guestEmail,
			is_guest: true,
			pending: false,
			permission: 1,
		}))
	} finally {
		await adminCtx.context.close()
		await guestCtx.context.close()
	}
})

test('a project admin who is no instance admin gets no invite form', async ({browser, baseURL, request, playwright}) => {
	const {ids, suffix} = await seedMailer(playwright)
	const projectAdmin = {
		id: ids.admin + 1,
		username: `project-admin-${suffix}`,
	}
	await onMailer(playwright, async () => {
		await UserFactory.create(1, projectAdmin, false)
		await UserProjectFactory.create(1, {
			id: ids.project,
			project_id: ids.project,
			user_id: projectAdmin.id,
			permission: 2,
		}, false)
	})
	const token = await mailerLogin(request, projectAdmin.username)
	const ctx = await newMailerPage(browser, baseURL, token)
	try {
		const page = ctx.page
		await page.goto(`/projects/${ids.project}/settings/share`)
		const section = page.getByRole('heading', {name: 'Shared with these users', exact: true}).locator('..')
		await expect(section.getByRole('combobox', {name: 'Search for a user to share this project with'})).toBeVisible()
		await expect(page.getByTestId('guest-invite-form')).toHaveCount(0)
	} finally {
		await ctx.context.close()
	}
})

test('resending an invite replaces the old link', async ({browser, baseURL, request, playwright}) => {
	const {ids, admin, suffix} = await seedMailer(playwright)
	const token = await mailerLogin(request, admin.username)
	const headers = {Authorization: `Bearer ${token}`}
	const guestEmail = `resend-${suffix}@example.com`
	const invited = await request.post(`${mailerRoot}/api/v2/projects/${ids.project}/guests`, {
		headers,
		data: {email: guestEmail, permission: 0},
	})
	expect(invited.status()).toBe(201)
	const username = (await invited.json()).username as string
	const [oldLink] = await inviteLinks(request, guestEmail, 1)

	const adminCtx = await newMailerPage(browser, baseURL, token)
	const guestCtx = await newMailerPage(browser, baseURL)
	try {
		const page = adminCtx.page
		await page.goto(`/projects/${ids.project}/settings/share`)
		const row = page.getByRole('row').filter({hasText: guestEmail})
		const resent = page.waitForResponse(r => (
			r.url().endsWith(`/guests/${username}/invite`) &&
			r.request().method() === 'POST'
		))
		await row.getByTestId('guest-resend').click()
		expect((await resent).ok()).toBe(true)

		const links = await inviteLinks(request, guestEmail, 2)
		expect(links[1]).not.toBe(oldLink)

		const guest = guestCtx.page
		await openInvite(guest, oldLink)
		await guest.locator('#name').fill('Late Guest')
		await guest.locator('#password').fill('a-long-guest-password')
		await guest.getByRole('button', {name: 'Create my account'}).click()
		await expect(guest.getByTestId('guest-invite-accept-error')).toBeVisible()
		await expect(guest).toHaveURL(/\/guest-invite/)

		await openInvite(guest, links[1])
		await guest.locator('#name').fill('Late Guest')
		await guest.locator('#password').fill('a-long-guest-password')
		await guest.getByRole('button', {name: 'Create my account'}).click()
		await expect(guest).toHaveURL(new RegExp(`/projects/${ids.project}(/|$)`))
	} finally {
		await adminCtx.context.close()
		await guestCtx.context.close()
	}
})
