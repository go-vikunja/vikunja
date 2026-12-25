import type {QueryClient} from '@tanstack/vue-query'
import type {ProjectUsersDeleteData} from '@/client/generated'
import {ApiError} from '@/client/problem'
import {linkShareKeys} from './linkShares'
import {webhookKeys} from './webhooks'

export const ERROR_CODE_ACCESS_LOSS_NEEDS_CONFIRMATION = 3022

export type AccessLossCleanup = Required<NonNullable<ProjectUsersDeleteData['query']>>

export type AccessLossChoice = AccessLossCleanup | {ask_before_access_loss: true}

export function defaultAccessLossCleanup(): AccessLossCleanup {
	return {
		delete_webhooks: true,
		revoke_link_shares: false,
	}
}

// The cleanup reaches every project the users lost, not just the one on screen.
export function invalidateAccessLossCleanup(client: QueryClient, refetchType: 'active' | 'none' = 'active') {
	return Promise.all([
		client.invalidateQueries({
			queryKey: linkShareKeys.all,
			refetchType,
		}),
		client.invalidateQueries({
			queryKey: webhookKeys.projects,
			refetchType,
		}),
	])
}

export function isAccessLossNeedsConfirmationError(error: unknown): error is ApiError {
	return error instanceof ApiError && error.code === ERROR_CODE_ACCESS_LOSS_NEEDS_CONFIRMATION
}
