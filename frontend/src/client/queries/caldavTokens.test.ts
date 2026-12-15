import {it, expect, vi} from 'vitest'
import {defineComponent, h} from 'vue'
import {mount} from '@vue/test-utils'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {
	caldavTokenKeys,
	caldavTokensQuery,
	caldavApiToken,
	deleteCaldavApiTokenMutationOptions,
	deleteCaldavTokenMutationOptions,
	isCaldavOnlyToken,
} from './caldavTokens'
import {apiTokenKeys, useCreateApiTokenMutation} from './apiTokens'
import {MILLISECONDS_A_DAY} from '@/constants/date'
import {success} from '@/message'
const sdk = vi.hoisted(() => ({
	caldavTokensList: vi.fn(),
	caldavTokensDelete: vi.fn(),
	tokensCreate: vi.fn(),
	tokensDelete: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({success: vi.fn(), error: vi.fn()}))

function tokenPage(page: number, ids: number[], total: number) {
	return {
		items: ids.map(id => ({id})),
		page,
		per_page: 2,
		total,
		total_pages: Math.ceil(total / 2),
	}
}

it('limits new tokens to CalDAV access for 90 days', () => {
	const before = Date.now()
	const body = caldavApiToken()
	expect(body.title).toBe('CalDAV')
	expect(body.permissions).toEqual({caldav: ['access']})
	const expiry = new Date(body.expires_at!).getTime()
	expect(expiry).toBeGreaterThanOrEqual(before + 90 * MILLISECONDS_A_DAY)
	expect(expiry).toBeLessThanOrEqual(Date.now() + 90 * MILLISECONDS_A_DAY)
})

it('does not keep the one-time secret in the mutation cache', async () => {
	const client = new QueryClient()
	sdk.tokensCreate.mockResolvedValue({data: {id: 2, token: 'one-time-secret'}})
	let mutation!: ReturnType<typeof useCreateApiTokenMutation>
	const wrapper = mount(defineComponent({
		setup() {
			mutation = useCreateApiTokenMutation()
			return () => h('div')
		},
	}), {
		global: {
			plugins: [[VueQueryPlugin, {queryClient: client}]],
		},
	})

	expect((await mutation.mutateAsync(caldavApiToken())).token).toBe('one-time-secret')
	await new Promise(resolve => setTimeout(resolve))

	expect(client.getMutationCache().getAll()).toEqual([])
	wrapper.unmount()
})

it('requests only the asked-for page', async () => {
	const client = new QueryClient()
	sdk.caldavTokensList.mockResolvedValue({data: tokenPage(2, [3], 3)})
	expect(await client.fetchQuery(caldavTokensQuery(2))).toEqual(tokenPage(2, [3], 3))
	expect(sdk.caldavTokensList).toHaveBeenCalledTimes(1)
	expect(sdk.caldavTokensList).toHaveBeenCalledWith(expect.objectContaining({
		query: {page: 2},
	}))
})

it('treats a missing token list as empty', async () => {
	const client = new QueryClient()
	sdk.caldavTokensList.mockResolvedValue({data: {items: null}})
	expect((await client.fetchQuery(caldavTokensQuery(1))).items).toEqual([])
})

it('removes a deleted token and rewrites the totals on every cached page', async () => {
	const client = new QueryClient()
	client.setQueryData(caldavTokenKeys.list(1), tokenPage(1, [1, 2], 3))
	client.setQueryData(caldavTokenKeys.list(2), tokenPage(2, [3], 3))
	sdk.caldavTokensDelete.mockResolvedValue({})
	await client.getMutationCache().build(client, deleteCaldavTokenMutationOptions()).execute(2)
	expect(sdk.caldavTokensDelete).toHaveBeenCalledWith({path: {id: 2}})
	expect(client.getQueryData(caldavTokenKeys.list(1))).toEqual(tokenPage(1, [1], 2))
	expect(client.getQueryData(caldavTokenKeys.list(2))).toEqual(tokenPage(2, [3], 2))
	expect(client.getQueryState(caldavTokenKeys.list(1))?.isInvalidated).toBe(true)
	expect(client.getQueryState(caldavTokenKeys.list(2))?.isInvalidated).toBe(true)
})

it('deletes a CalDAV API token through the API token route', async () => {
	const client = new QueryClient()
	client.setQueryData(apiTokenKeys.ownAll, [{id: 1}, {id: 2}])
	sdk.tokensDelete.mockResolvedValue({})
	await client.getMutationCache().build(client, deleteCaldavApiTokenMutationOptions()).execute(2)
	expect(sdk.tokensDelete).toHaveBeenCalledWith({path: {id: 2}})
	expect(sdk.caldavTokensDelete).not.toHaveBeenCalledWith({path: {id: 2}})
	expect(client.getQueryData(apiTokenKeys.ownAll)).toEqual([{id: 1}])
	expect(success).toHaveBeenCalledWith({message: 'The CalDAV token was deleted successfully.'})
})

it('only lists dedicated CalDAV tokens', () => {
	expect(isCaldavOnlyToken({permissions: {caldav: ['access']}})).toBe(true)
	expect(isCaldavOnlyToken({permissions: {caldav: ['access'], tasks: ['read_all']}})).toBe(false)
	expect(isCaldavOnlyToken({permissions: {feeds: ['access']}})).toBe(false)
	expect(isCaldavOnlyToken({permissions: {caldav: null}})).toBe(false)
	expect(isCaldavOnlyToken({})).toBe(false)
})
