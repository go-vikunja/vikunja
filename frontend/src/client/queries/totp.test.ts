import {it, expect, vi} from 'vitest'
import {QueryClient} from '@tanstack/vue-query'
import {ApiError} from '@/client/problem'
import {totpQuery, totpKeys, enableTotpMutationOptions, disableTotpMutationOptions} from './totp'
const sdk = vi.hoisted(() => ({
	totpGet: vi.fn(),
	totpEnable: vi.fn(),
	totpDisable: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({success: vi.fn(), error: vi.fn()}))

it('treats absent enrollment as disabled without retrying', async () => {
	const client = new QueryClient()
	sdk.totpGet.mockRejectedValue(new ApiError({status: 412, code: 1016, detail: 'not enrolled'}))
	expect(await client.fetchQuery(totpQuery())).toEqual({enabled: false})
	expect(sdk.totpGet).toHaveBeenCalledTimes(1)
})
it('rethrows every other error', async () => {
	const client = new QueryClient({defaultOptions: {queries: {retry: false}}})
	sdk.totpGet.mockReset().mockRejectedValue({
		code: 4003,
		message: 'Internal server error',
	})
	await expect(client.fetchQuery(totpQuery())).rejects.toEqual({
		code: 4003,
		message: 'Internal server error',
	})
})
it('drops the enrollment secret and QR data after enabling', async () => {
	const client = new QueryClient()
	client.setQueryData(totpKeys.current, {
		enabled: false,
		secret: 'SHAREDSECRET',
	})
	client.setQueryData(totpKeys.qr, new Blob())
	sdk.totpEnable.mockResolvedValue({data: {}})
	await client.getMutationCache().build(client, enableTotpMutationOptions()).execute({passcode: '123456', password: 'password'})
	expect(sdk.totpEnable).toHaveBeenCalledWith({body: {passcode: '123456', password: 'password'}})
	expect(client.getQueryData(totpKeys.current)).toEqual({enabled: true})
	expect(client.getQueryData(totpKeys.qr)).toBeUndefined()
})
it('drops enrollment secrets and QR data after disabling', async () => {
	const client = new QueryClient()
	client.setQueryData(totpKeys.current, {enabled: true, secret: 'old'})
	client.setQueryData(totpKeys.qr, new Blob())
	sdk.totpDisable.mockResolvedValue({data: {}})
	await client.getMutationCache().build(client, disableTotpMutationOptions()).execute({password: 'password', totp_passcode: '123456'})
	expect(sdk.totpDisable).toHaveBeenCalledWith({body: {password: 'password', totp_passcode: '123456'}})
	expect(client.getQueryData(totpKeys.current)).toEqual({enabled: false})
	expect(client.getQueryData(totpKeys.qr)).toBeUndefined()
})
