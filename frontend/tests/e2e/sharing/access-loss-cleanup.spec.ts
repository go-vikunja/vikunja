import type {APIRequestContext} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {UserFactory} from '../../factories/user'
import {TeamFactory} from '../../factories/team'
import {TeamMemberFactory} from '../../factories/team_member'
import {TeamProjectFactory} from '../../factories/team_project'
import {UserProjectFactory} from '../../factories/users_project'
import {LinkShareFactory} from '../../factories/link_sharing'
import {WebhookFactory} from '../../factories/webhook'
import {createProjects} from '../project/prepareProjects'

const DELETE_WEBHOOKS = 'Delete webhooks they own'
const REVOKE_LINK_SHARES = 'Revoke link shares they created'

async function createMemberData(projectId: number, memberId: number) {
	await LinkShareFactory.create(1, {
		id: 1,
		name: 'Member link',
		project_id: projectId,
		shared_by_id: memberId,
	})
	await LinkShareFactory.create(1, {
		id: 2,
		name: 'Owner link',
		project_id: projectId,
		shared_by_id: 1,
	}, false)
	await WebhookFactory.create(1, {
		id: 1,
		project_id: projectId,
		target_url: 'https://example.com/member',
		created_by_id: memberId,
		owner_id: memberId,
	})
}

async function apiGet(apiContext: APIRequestContext, token: string, path: string) {
	const response = await apiContext.get(`/api/v2${path}`, {headers: {Authorization: `Bearer ${token}`}})
	expect(response.ok()).toBe(true)
	return response.json()
}

async function linkShareNames(apiContext: APIRequestContext, token: string, projectId: number) {
	const {items} = await apiGet(apiContext, token, `/projects/${projectId}/shares`)
	return items.map((share: {name: string}) => share.name).sort()
}

async function webhookUsers(apiContext: APIRequestContext, token: string, projectId: number) {
	const {items} = await apiGet(apiContext, token, `/projects/${projectId}/webhooks`)
	return items.map((webhook: {created_by: {id: number}, owner: {id: number}}) => ({
		createdBy: webhook.created_by.id,
		owner: webhook.owner.id,
	}))
}

test.describe('Removing project access', () => {
	test('defaults delete webhooks and keep link shares', async ({authenticatedPage: page, apiContext, userToken}) => {
		const [, member] = await UserFactory.create(2)
		await createProjects(1)
		await UserProjectFactory.create(1, {
			project_id: 1,
			user_id: member.id,
			permission: 2,
		})
		await createMemberData(1, member.id)
		await page.goto('/projects/1/settings/share')
		const row = page
			.getByRole('heading', {
				name: 'Shared with these users',
				exact: true,
			})
			.locator('..')
			.getByRole('row')
			.filter({hasText: member.username})
		await row.getByRole('button', {name: 'Remove this user'}).click()
		const dialog = page.getByRole('dialog', {name: 'Remove a user from the project'})
		await expect(dialog.getByRole('checkbox', {name: DELETE_WEBHOOKS})).toBeChecked()
		await expect(dialog.getByRole('checkbox', {name: REVOKE_LINK_SHARES})).not.toBeChecked()
		await dialog.getByRole('button', {name: 'Do it!'}).click()
		await expect(row).toHaveCount(0)
		await expect.poll(() => webhookUsers(apiContext, userToken, 1)).toEqual([])
		await expect.poll(() => linkShareNames(apiContext, userToken, 1)).toEqual(['Member link', 'Owner link'])
	})

	test('transfers kept webhooks to you and revokes link shares', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const [, member] = await UserFactory.create(2)
		await createProjects(1)
		await UserProjectFactory.create(1, {
			project_id: 1,
			user_id: member.id,
			permission: 2,
		})
		await createMemberData(1, member.id)
		await page.goto('/projects/1/settings/share')
		const row = page
			.getByRole('heading', {
				name: 'Shared with these users',
				exact: true,
			})
			.locator('..')
			.getByRole('row')
			.filter({hasText: member.username})
		await row.getByRole('button', {name: 'Remove this user'}).click()
		const dialog = page.getByRole('dialog', {name: 'Remove a user from the project'})
		await dialog.getByRole('checkbox', {name: DELETE_WEBHOOKS}).uncheck()
		await dialog.getByRole('checkbox', {name: REVOKE_LINK_SHARES}).check()
		await dialog.getByRole('button', {name: 'Do it!'}).click()
		await expect(row).toHaveCount(0)
		await expect.poll(() => webhookUsers(apiContext, userToken, 1)).toEqual([{
			createdBy: member.id,
			owner: 1,
		}])
		await expect.poll(() => linkShareNames(apiContext, userToken, 1)).toEqual(['Owner link'])
	})

	test('removes a team member and revokes their link shares', async ({
		authenticatedPage: page,
		apiContext,
		userToken,
	}) => {
		const [, member] = await UserFactory.create(2)
		await createProjects(1)
		await TeamFactory.create(1, {
			id: 1,
			name: 'Sharing Team',
		})
		await TeamMemberFactory.create(1, {
			team_id: 1,
			user_id: 1,
			admin: true,
		})
		await TeamMemberFactory.create(1, {
			team_id: 1,
			user_id: member.id,
		}, false)
		await TeamProjectFactory.create(1, {
			team_id: 1,
			project_id: 1,
			permission: 2,
		})
		await createMemberData(1, member.id)
		await page.goto('/teams/1/edit')
		const row = page.getByRole('row').filter({hasText: member.username})
		await row.getByRole('button', {name: 'Remove a user from the team'}).click()
		const dialog = page.getByRole('dialog', {name: 'Remove a user from the team'})
		await dialog.getByRole('checkbox', {name: REVOKE_LINK_SHARES}).check()
		await dialog.getByRole('button', {name: 'Do it!'}).click()
		await expect(row).toHaveCount(0)
		await expect.poll(() => linkShareNames(apiContext, userToken, 1)).toEqual(['Owner link'])
		await expect.poll(() => webhookUsers(apiContext, userToken, 1)).toEqual([])
	})
})
