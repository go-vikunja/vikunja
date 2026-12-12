import {keepPreviousData, queryOptions, useMutation, type QueryClient} from '@tanstack/vue-query'
import {
	adminOverview,
	adminUsersList,
	adminUsersCreate,
	adminUsersPatchAdmin,
	adminUsersPatchStatus,
	adminUsersSetEmployeeNumber,
	adminUsersSetPassword,
	adminUsersPasswordResetEmail,
	adminUsersDelete,
	adminProjectsList,
	adminProjectsPatchOwner,
	adminInviteLinksList,
	adminInviteLinksCreate,
	adminInviteLinksDelete,
	adminTeamsList,
} from '@/client/generated'
import type {
	AdminProjectsListData,
	AdminDirectoryUser,
	PaginatedAdminDirectoryUser,
	AdminCreateDirectoryUserBodyWritable,
	CreateInviteLinkBodyWritable,
} from '@/client/generated'
import {captureClientRequestContext, assertClientRequestContext} from '@/client/requestContext'
import {contextMutationOptions} from './contextMutation'
import {useSecretMutation} from './secretMutation'
import {PICKER_PAGE_SIZE, toPaginated} from './pagination'
import {projectKeys} from './projects'
import {userSearchKeys} from './userSearch'
import {accountKeys, type UserInfoResponse} from './account'
import {i18n} from '@/i18n'

export type DeleteUserMode = 'now' | 'scheduled'
export type AdminProjectsQuery = NonNullable<AdminProjectsListData['query']>

export const adminKeys = {
	all: ['admin'] as const,
	overview: ['admin', 'overview'] as const,
	users: ['admin', 'users'] as const,
	usersPage: (q: string, page: number) => ['admin', 'users', q, page] as const,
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

export function adminUsersQuery(q = '', page = 1) {
	return queryOptions({
		queryKey: adminKeys.usersPage(q, page),
		queryFn: async ({signal}) => (await adminUsersList({query: {q, page}, signal})).data,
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

function patchUser(client: QueryClient, updated: AdminDirectoryUser | undefined) {
	if (!updated?.id) return
	client.setQueriesData<PaginatedAdminDirectoryUser>(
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
		client.invalidateQueries({queryKey: userSearchKeys.all}),
		client.invalidateQueries({queryKey: adminKeys.overview}),
	])
}

export function createAdminUserMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (body: AdminCreateDirectoryUserBodyWritable) => (await adminUsersCreate({body})).data,
		onSettled: (_body, client) => invalidateUsers(client),
		successMessage: data => i18n.global.t('admin.users.createdSuccess', {username: data.username}),
	})
}

export function updateAdminUserMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, is_admin, status, employee_number}: {id: number, is_admin?: boolean, status?: number, employee_number?: string}) => {
			const context = captureClientRequestContext()
			let updated: AdminDirectoryUser | undefined
			if (is_admin !== undefined) updated = (await adminUsersPatchAdmin({path: {id}, body: {is_admin}})).data
			assertClientRequestContext(context)
			if (status !== undefined) updated = (await adminUsersPatchStatus({path: {id}, body: {status}})).data
			assertClientRequestContext(context)
			if (employee_number !== undefined) updated = (await adminUsersSetEmployeeNumber({path: {id}, body: {employee_number}})).data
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
export function useSetAdminUserPasswordMutation() { return useSecretMutation(setAdminUserPasswordMutationOptions()) }
export function useResetAdminUserPasswordMutation() { return useMutation(resetAdminUserPasswordMutationOptions()) }
export function useDeleteAdminUserMutation() { return useMutation(deleteAdminUserMutationOptions()) }
export function useReassignAdminProjectMutation() { return useMutation(reassignAdminProjectMutationOptions()) }
export function useCreateAdminInviteMutation() { return useSecretMutation(createAdminInviteMutationOptions()) }
export function useDeleteAdminInviteMutation() { return useMutation(deleteAdminInviteMutationOptions()) }
