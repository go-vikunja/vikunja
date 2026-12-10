import {keepPreviousData, queryOptions, useMutation, type QueryClient} from '@tanstack/vue-query'
import {
	adminOverview,
	adminUsersList,
	adminUsersCreate,
	adminUsersPatchAdmin,
	adminUsersPatchStatus,
	adminUsersSetPassword,
	adminUsersPasswordResetEmail,
	adminUsersDelete,
	adminUsersPromoteGuest,
	adminProjectsList,
	adminProjectsPatchOwner,
	adminInviteLinksList,
	adminInviteLinksCreate,
	adminInviteLinksDelete,
	adminTeamsList,
	adminUsersSettingsRead,
	patchAdminUsersSettingsRead,
} from '@/client/generated'
import type {
	AdminProjectsListData,
	AdminUser,
	PaginatedAdminUser,
	CreateUserBodyWritable,
	CreateInviteLinkBodyWritable,
} from '@/client/generated'
import {captureClientRequestContext, assertClientRequestContext} from '@/client/requestContext'
import {contextMutationOptions} from './contextMutation'
import {useSecretMutation} from './secretMutation'
import {PICKER_PAGE_SIZE, toPaginated} from './pagination'
import {projectKeys} from './projects'
import {accountKeys, normalizeUserSettings, sendSettingsMergePatch, type UserInfoResponse, type UserSettingsEdits} from './account'
import {i18n} from '@/i18n'

export type DeleteUserMode = 'now' | 'scheduled'
export type AdminProjectsQuery = NonNullable<AdminProjectsListData['query']>

export const adminKeys = {
	all: ['admin'] as const,
	overview: ['admin', 'overview'] as const,
	users: ['admin', 'users'] as const,
	usersPage: (q: string, page: number, guests = false) => ['admin', 'users', q, page, guests] as const,
	userSettings: (id: number) => ['admin', 'userSettings', id] as const,
	userSearches: ['admin', 'userSearch'] as const,
	userSearch: (q: string) => [...adminKeys.userSearches, q] as const,
	projects: ['admin', 'projects'] as const,
	projectsPage: (query: AdminProjectsQuery) => ['admin', 'projects', query] as const,
	invites: ['admin', 'invites'] as const,
	invitesPage: (page: number) => ['admin', 'invites', page] as const,
	teams: (q: string) => ['admin', 'teams', q] as const,
}

export function adminOverviewQuery() {
	return queryOptions({
		queryKey: adminKeys.overview,
		queryFn: async ({signal}) => (await adminOverview({signal})).data,
	})
}

export function adminUsersQuery(q = '', page = 1, guests = false) {
	return queryOptions({
		queryKey: adminKeys.usersPage(q, page, guests),
		queryFn: async ({signal}) => (await adminUsersList({query: {q, page, guests: guests || undefined}, signal})).data,
	})
}

export function adminUserSearchQuery(q: string) {
	return queryOptions({
		queryKey: adminKeys.userSearch(q),
		queryFn: async ({signal}) => toPaginated((await adminUsersList({
			query: {page: 1, per_page: PICKER_PAGE_SIZE, q},
			signal,
		})).data, 1),
	})
}

export function adminUserSettingsQuery(id: number) {
	return queryOptions({
		queryKey: adminKeys.userSettings(id),
		queryFn: async ({signal}) => {
			const {data} = await adminUsersSettingsRead({path: {id}, signal})
			return {settings: normalizeUserSettings(data), user: data.user}
		},
	})
}

export function adminProjectsQuery(query: AdminProjectsQuery) {
	return queryOptions({
		queryKey: adminKeys.projectsPage(query),
		queryFn: async ({signal}) => (await adminProjectsList({query, signal})).data,
		placeholderData: keepPreviousData,
	})
}

export function adminInvitesQuery(page: number) {
	return queryOptions({
		queryKey: adminKeys.invitesPage(page),
		queryFn: async ({signal}) => (await adminInviteLinksList({query: {page}, signal})).data,
	})
}

export function adminTeamsQuery(q: string) {
	return queryOptions({
		queryKey: adminKeys.teams(q),
		queryFn: async ({signal}) => toPaginated((await adminTeamsList({
			query: {page: 1, per_page: PICKER_PAGE_SIZE, q},
			signal,
		})).data, 1),
	})
}

function patchUser(client: QueryClient, updated: AdminUser | undefined) {
	if (!updated?.id) return
	client.setQueriesData<PaginatedAdminUser>(
		{queryKey: adminKeys.users},
		current => current && ({...current, items: current.items?.map(u => u.id === updated.id ? updated : u)}),
	)
	client.setQueryData<UserInfoResponse>(
		accountKeys.user(updated.id),
		current => current ? {...current, is_admin: updated.is_admin ?? current.is_admin} : current,
	)
}

function invalidateUsers(client: QueryClient) {
	return Promise.all([
		client.invalidateQueries({queryKey: adminKeys.users}),
		client.invalidateQueries({queryKey: adminKeys.userSearches}),
		client.invalidateQueries({queryKey: adminKeys.overview}),
	])
}

export function createAdminUserMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (body: CreateUserBodyWritable) => (await adminUsersCreate({body})).data,
		onSettled: (_body, client) => invalidateUsers(client),
		successMessage: data => i18n.global.t('admin.users.createdSuccess', {username: data.username}),
	})
}

export function updateAdminUserMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, is_admin, status}: {id: number, is_admin?: boolean, status?: number}) => {
			const context = captureClientRequestContext()
			let updated: AdminUser | undefined
			if (is_admin !== undefined) updated = (await adminUsersPatchAdmin({path: {id}, body: {is_admin}})).data
			assertClientRequestContext(context)
			if (status !== undefined) updated = (await adminUsersPatchStatus({path: {id}, body: {status}})).data
			return updated
		},
		onSuccess: (updated, _input, client) => patchUser(client, updated),
		onSettled: ({id}, client) => Promise.all([
			invalidateUsers(client),
			// A self-targeting call that failed halfway must not leave the acting admin's is_admin stale.
			client.invalidateQueries({queryKey: accountKeys.user(id)}),
		]),
		successMessage: data => i18n.global.t('admin.users.updatedSuccess', {username: data?.username}),
	})
}

export function promoteAdminGuestMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id}: {id: number}) => (await adminUsersPromoteGuest({path: {id}})).data,
		onSuccess: (updated, _input, client) => patchUser(client, updated),
		onSettled: (_input, client) => invalidateUsers(client),
		successMessage: data => i18n.global.t('admin.users.promoteSuccess', {username: data.username}),
	})
}

export function setAdminUserPasswordMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, password}: {id: number, password: string}) => (await adminUsersSetPassword({
			path: {id},
			body: {new_password: password},
		})).data,
		onSuccess: (updated, _input, client) => patchUser(client, updated),
		onSettled: (_input, client) => invalidateUsers(client),
		successMessage: data => i18n.global.t('admin.users.setPasswordSuccess', {username: data.username}),
	})
}

export function updateAdminUserSettingsMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, edits}: {id: number, edits: UserSettingsEdits}) => {
			await sendSettingsMergePatch(edits, request => patchAdminUsersSettingsRead({...request, path: {id}}))
		},
		onSettled: ({id}, client) => Promise.all([
			client.invalidateQueries({queryKey: adminKeys.userSettings(id)}),
			// The admin may be editing their own account.
			client.invalidateQueries({queryKey: accountKeys.user(id)}),
		]),
		successMessage: () => i18n.global.t('user.settings.general.savedSuccess'),
	})
}

export function resetAdminUserPasswordMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id}: {id: number, username?: string}) => (await adminUsersPasswordResetEmail({path: {id}})).data,
		successMessage: (_data, {username}) => i18n.global.t('admin.users.sendResetEmailSuccess', {username}),
	})
}

export function deleteAdminUserMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, mode}: {id: number, mode: DeleteUserMode, username?: string}) => (await adminUsersDelete({
			path: {id},
			query: {mode},
		})).data,
		onSettled: (_input, client) => Promise.all([
			client.invalidateQueries({queryKey: adminKeys.all}),
			client.invalidateQueries({queryKey: projectKeys.all}),
		]),
		successMessage: (_data, {mode, username}) => i18n.global.t(
			mode === 'now' ? 'admin.users.deletedSuccess' : 'admin.users.deleteScheduledSuccess',
			{username},
		),
	})
}

export function reassignAdminProjectMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, ownerId}: {id: number, ownerId: number}) => (await adminProjectsPatchOwner({
			path: {id},
			body: {owner_id: ownerId},
		})).data,
		onSettled: (_input, client) => Promise.all([
			client.invalidateQueries({queryKey: adminKeys.projects}),
			client.invalidateQueries({queryKey: projectKeys.all}),
		]),
		successMessage: () => i18n.global.t('admin.projects.reassignedSuccess'),
	})
}

export function createAdminInviteMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (body: CreateInviteLinkBodyWritable) => (await adminInviteLinksCreate({body})).data,
		onSettled: (_input, client) => client.invalidateQueries({queryKey: adminKeys.invites}),
	})
}

export function deleteAdminInviteMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (id: number) => (await adminInviteLinksDelete({path: {id}})).data,
		onSettled: (_input, client) => client.invalidateQueries({queryKey: adminKeys.invites}),
		successMessage: () => i18n.global.t('admin.inviteLinks.deleted'),
	})
}

export function useCreateAdminUserMutation() { return useSecretMutation(createAdminUserMutationOptions()) }
export function useUpdateAdminUserMutation() { return useMutation(updateAdminUserMutationOptions()) }
export function usePromoteAdminGuestMutation() { return useMutation(promoteAdminGuestMutationOptions()) }
export function useSetAdminUserPasswordMutation() { return useSecretMutation(setAdminUserPasswordMutationOptions()) }
export function useUpdateAdminUserSettingsMutation() { return useMutation(updateAdminUserSettingsMutationOptions()) }
export function useResetAdminUserPasswordMutation() { return useMutation(resetAdminUserPasswordMutationOptions()) }
export function useDeleteAdminUserMutation() { return useMutation(deleteAdminUserMutationOptions()) }
export function useReassignAdminProjectMutation() { return useMutation(reassignAdminProjectMutationOptions()) }
export function useCreateAdminInviteMutation() { return useSecretMutation(createAdminInviteMutationOptions()) }
export function useDeleteAdminInviteMutation() { return useMutation(deleteAdminInviteMutationOptions()) }
