import {
	keepPreviousData,
	queryOptions,
	useMutation,
} from '@tanstack/vue-query'
import {
	caldavTokensList,
	caldavTokensDelete,
	type ApiTokenWritable,
	type ApiToken,
	type Token,
} from '@/client/generated'
import {
	removeFromPages,
	toPaginated,
	type Paginated,
} from './pagination'
import {contextMutationOptions} from './contextMutation'
import {deleteApiTokenMutationOptions} from './apiTokens'
import {i18n} from '@/i18n'
import {MILLISECONDS_A_DAY} from '@/constants/date'

export type CaldavTokenPage = Paginated<Token>

export const caldavTokenKeys = {
	all: ['caldav-tokens'] as const,
	list: (page: number) => ['caldav-tokens', 'list', page] as const,
}

export function caldavTokensQuery(page: number) {
	return queryOptions({
		queryKey: caldavTokenKeys.list(page),
		queryFn: async ({signal}): Promise<CaldavTokenPage> => {
			const {data} = await caldavTokensList({
				query: {page},
				signal,
			})
			return toPaginated(data, page)
		},
		placeholderData: keepPreviousData,
	})
}

// Keep multi-purpose tokens in API settings so deletion can't revoke unrelated access.
export function isCaldavOnlyToken({permissions}: ApiToken) {
	return permissions?.caldav?.length === 1 && permissions.caldav[0] === 'access' && Object.keys(permissions).length === 1
}

export function caldavApiToken(): ApiTokenWritable {
	return {
		title: i18n.global.t('user.settings.caldav.title'),
		permissions: {caldav: ['access']},
		expires_at: new Date(Date.now() + 90 * MILLISECONDS_A_DAY).toISOString(),
	}
}

export function deleteCaldavTokenMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => (await caldavTokensDelete({path: {id}})).data,
		onSuccess: (_data, id, client) => removeFromPages<Token>(client, caldavTokenKeys.all, token => token.id === id),
		onSettled: (_input, client) => client.invalidateQueries({queryKey: caldavTokenKeys.all}),
		successMessage: () => i18n.global.t('user.settings.caldav.deleteSuccess'),
	})
}

export function useDeleteCaldavTokenMutation() {
	return useMutation(deleteCaldavTokenMutationOptions())
}

export function deleteCaldavApiTokenMutationOptions() {
	return deleteApiTokenMutationOptions(() => i18n.global.t('user.settings.caldav.deleteSuccess'))
}

export function useDeleteCaldavApiTokenMutation() {
	return useMutation(deleteCaldavApiTokenMutationOptions())
}
