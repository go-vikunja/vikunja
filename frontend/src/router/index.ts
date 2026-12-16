import { createRouter, createWebHistory } from 'vue-router'
import type { RouteLocation, RouteLocationNormalized } from 'vue-router'
import {saveLastVisited} from '@/helpers/saveLastVisited'
import {getSensitiveParam} from '@/helpers/sensitiveQueryParams'

import {getProjectViewId} from '@/helpers/projectView'
import {parseDateOrString} from '@/helpers/time/parseDateOrString'
import {getNextWeekDate} from '@/helpers/time/getNextWeekDate'
import {LINK_SHARE_HASH_PREFIX} from '@/constants/linkShareHash'
import {REDIRECT_HASH_PREFIX} from '@/constants/redirectHash'
import {AUTH_ROUTE_NAMES} from '@/constants/authRouteNames'
import {PRO_FEATURE} from '@/constants/proFeatures'
import {i18n} from '@/i18n'
import {error, success} from '@/message'

import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'
import {useConfigStore} from '@/stores/config'
import {loadUserInfo} from '@/router/loadUserInfo'
import {resolveTaskRef} from '@/router/resolveTaskRef'
import {canLinkAccounts} from '@/helpers/canLinkAccounts'
import {guestRedirect} from '@/helpers/capabilities'

import Login from '@/views/user/Login.vue'
import Register from '@/views/user/Register.vue'
import LinkSharingAuth from '@/views/sharing/LinkSharingAuth.vue'
import OpenIdAuth from '@/views/user/OpenIdAuth.vue'
import UpcomingTasks from '@/views/tasks/ShowTasks.vue'

import NotFoundComponent from '@/views/404.vue'

const router = createRouter({
	history: createWebHistory(import.meta.env.BASE_URL),
	scrollBehavior(to, from, savedPosition) {
		// If the user is using their forward/backward keys to navigate, we want to restore the scroll view
		if (savedPosition) {
			return savedPosition
		}

		// Scroll to anchor should still work
		if (to.hash && !to.hash.startsWith(LINK_SHARE_HASH_PREFIX) && !to.hash.startsWith(REDIRECT_HASH_PREFIX)) {
			return {el: to.hash}
		}

		// Otherwise just scroll to the top
		return {
			left: 0,
			top: 0,
		}
	},
	routes: [
		{
			path: '/',
			name: 'home',
			component: () => import('@/views/Home.vue'),
		},
		{
			path: '/:pathMatch(.*)*',
			name: 'not-found',
			component: NotFoundComponent,
		},
		// if you omit the last `*`, the `/` character in params will be encoded when resolving or pushing
		{
			path: '/:pathMatch(.*)',
			name: 'bad-not-found',
			component: NotFoundComponent,
		},
		{
			path: '/login',
			name: 'user.login',
			component: Login,
			meta: {
				title: 'user.auth.login',
			},
		},
		{
			path: '/get-password-reset',
			name: 'user.password-reset.request',
			component: () => import('@/views/user/RequestPasswordReset.vue'),
			meta: {
				title: 'user.auth.resetPassword',
			},
		},
		{
			path: '/password-reset',
			name: 'user.password-reset.reset',
			component: () => import('@/views/user/PasswordReset.vue'),
			meta: {
				title: 'user.auth.resetPassword',
			},
		},
		{
			path: '/register',
			name: 'user.register',
			// FIXME: use dynamic imports
			// component: () => import('@/views/user/Register.vue'),
			component: Register,
			meta: {
				title: 'user.auth.createAccount',
			},
		},
		{
			path: '/guest-invite',
			name: 'user.guest-invite',
			component: () => import('@/views/user/GuestInvite.vue'),
			meta: {
				title: 'user.auth.guestInvite.title',
			},
		},
		{
			path: '/user/settings',
			name: 'user.settings',
			component: () => import('@/views/user/Settings.vue'),
			redirect: {name: 'user.settings.general'},
			children: [
				{
					path: '/user/settings/avatar',
					name: 'user.settings.avatar',
					component: () => import('@/views/user/settings/Avatar.vue'),
				},
				{
					path: '/user/settings/caldav',
					name: 'user.settings.caldav',
					component: () => import('@/views/user/settings/Caldav.vue'),
					beforeEnter: async () => {
						const {useConfigStore} = await import('@/stores/config')
						if (!useConfigStore().caldav_enabled) {
							return {name: 'user.settings.general'}
						}
					},
				},
				{
					path: '/user/settings/mcp',
					name: 'user.settings.mcp',
					component: () => import('@/views/user/settings/Mcp.vue'),
				},
				{
					path: '/user/settings/data-export',
					name: 'user.settings.data-export',
					component: () => import('@/views/user/settings/DataExport.vue'),
				},
				{
					path: '/user/settings/feeds',
					name: 'user.settings.feeds',
					component: () => import('@/views/user/settings/AtomFeed.vue'),
				},
				{
					path: '/user/settings/deletion',
					name: 'user.settings.deletion',
					component: () => import('@/views/user/settings/Deletion.vue'),
				},
				{
					path: '/user/settings/email-update',
					name: 'user.settings.email-update',
					component: () => import('@/views/user/settings/EmailUpdate.vue'),
				},
				{
					path: '/user/settings/general',
					name: 'user.settings.general',
					component: () => import('@/views/user/settings/General.vue'),
				},
				{
					path: '/user/settings/password-update',
					name: 'user.settings.password-update',
					component: () => import('@/views/user/settings/PasswordUpdate.vue'),
				},
				{
					path: '/user/settings/totp',
					name: 'user.settings.totp',
					component: () => import('@/views/user/settings/TOTP.vue'),
					beforeEnter: async () => {
						const info = await loadUserInfo()
						const {useConfigStore} = await import('@/stores/config')
						if (!useConfigStore().totp_enabled || !info?.is_local_user) {
							return {name: 'user.settings.general'}
						}
					},
				},
				{
					path: '/user/settings/linked-accounts',
					name: 'user.settings.linked-accounts',
					component: () => import('@/views/user/settings/LinkedAccounts.vue'),
					beforeEnter: async () => {
						const info = await loadUserInfo()
						if (!canLinkAccounts(useConfigStore().auth.openid_connect, info)) {
							return {name: 'user.settings.general'}
						}
					},
				},
				{
					path: '/user/settings/api-tokens',
					name: 'user.settings.apiTokens',
					component: () => import('@/views/user/settings/ApiTokens.vue'),
				},
				{
					path: '/user/settings/sessions',
					name: 'user.settings.sessions',
					component: () => import('@/views/user/settings/Sessions.vue'),
				},
				{
					path: '/user/settings/webhooks',
					name: 'user.settings.webhooks',
					component: () => import('@/views/user/settings/Webhooks.vue'),
				},
				{
					path: '/user/settings/bots',
					name: 'user.settings.bots',
					component: () => import('@/views/user/settings/BotUsers.vue'),
				},
				{
					path: '/user/settings/migrate',
					name: 'migrate.start',
					component: () => import('@/views/migrate/Migration.vue'),
				},
				{
					path: '/migrate/csv',
					name: 'migrate.csv',
					component: () => import('@/views/migrate/MigrationCSV.vue'),
				},
				{
					path: '/migrate/:service',
					name: 'migrate.service',
					component: () => import('@/views/migrate/MigrationHandler.vue'),
					props: route => ({
						service: route.params.service as string,
						code: route.query.code as string,
						state: route.query.state as string,
					}),
				},
			],
		},
		{
			path: '/user/export/download',
			name: 'user.export.download',
			component: () => import('@/views/user/DataExportDownload.vue'),
		},
		{
			path: '/share/:share/auth',
			name: 'link-share.auth',
			// FIXME: use dynamic imports
			// component: () => import('@/views/sharing/LinkSharingAuth.vue'),
			component: LinkSharingAuth,
		},
		{
			path: '/tasks/:id(\\d+)',
			name: 'task.detail',
			component: () => import('@/views/tasks/TaskDetailView.vue'),
			props: route => ({ taskId: Number(route.params.id as string) }),
		},
		{
			// PROJ-12, or 42-12 for project id 42 when the project has no identifier
			path: '/tasks/:ref',
			name: 'task.by-ref',
			component: NotFoundComponent,
			beforeEnter: resolveTaskRef,
		},
		{
			path: '/tasks/by/upcoming',
			name: 'tasks.range',
			component: UpcomingTasks,
			props: route => ({
				dateFrom: parseDateOrString(route.query.from as string, new Date()),
				dateTo: parseDateOrString(route.query.to as string, getNextWeekDate()),
				showNulls: route.query.showNulls === 'true',
				showOverdue: route.query.showOverdue === 'true',
			}),
		},
		{
			// Redirect old list routes to the respective project routes
			// see: https://router.vuejs.org/guide/essentials/dynamic-matching.html#catch-all-404-not-found-route
			path: '/lists/:pathMatch(.*)*',
			name: 'lists',
			redirect(to) {
				return {
					path: to.path.replace('/lists', '/projects'),
					query: to.query,
					hash: to.hash,
				}
			},
		},
		{
			path: '/projects',
			name: 'projects.index',
			component: () => import('@/views/project/ListProjects.vue'),
		},
		{
			path: '/projects/new',
			name: 'project.create',
			component: () => import('@/views/project/NewProject.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:parentProjectId/new',
			name: 'project.createFromParent',
			component: () => import('@/views/project/NewProject.vue'),
			props: route => ({ parentProjectId: Number(route.params.parentProjectId as string) }),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId(\\d+)/settings/edit',
			name: 'project.settings.edit',
			component: () => import('@/views/project/settings/ProjectSettingsEdit.vue'),
			props: route => ({ projectId: Number(route.params.projectId as string) }),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId/settings/background',
			name: 'project.settings.background',
			component: () => import('@/views/project/settings/ProjectSettingsBackground.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId/settings/duplicate',
			name: 'project.settings.duplicate',
			component: () => import('@/views/project/settings/ProjectSettingsDuplicate.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId/settings/share',
			name: 'project.settings.share',
			component: () => import('@/views/project/settings/ProjectSettingsShare.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId/settings/webhooks',
			name: 'project.settings.webhooks',
			component: () => import('@/views/project/settings/ProjectSettingsWebhooks.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId(\\d+)/settings/delete',
			name: 'project.settings.delete',
			component: () => import('@/views/project/settings/ProjectSettingsDelete.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId/settings/archive',
			name: 'project.settings.archive',
			component: () => import('@/views/project/settings/ProjectSettingsArchive.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/projects/:projectId/settings/views',
			name: 'project.settings.views',
			component: () =>  import('@/views/project/settings/ProjectSettingsViews.vue'),
			meta: {
				showAsModal: true,
			},
			props: route => ({ projectId: Number(route.params.projectId as string) }),
		},
		{
			// Saved-filter pseudo-projects use IDs <= -2; -1 is the Favorites pseudo-project.
			path: '/projects/:projectId(-[2-9]\\d*|-1\\d+)/settings/edit',
			name: 'filter.settings.edit',
			component: () => import('@/views/filters/FilterEdit.vue'),
			meta: {
				showAsModal: true,
			},
			props: route => ({ projectId: Number(route.params.projectId as string) }),
		},
		{
			path: '/projects/:projectId(-[2-9]\\d*|-1\\d+)/settings/delete',
			name: 'filter.settings.delete',
			component: () => import('@/views/filters/FilterDelete.vue'),
			meta: {
				showAsModal: true,
			},
			props: route => ({ projectId: Number(route.params.projectId as string) }),
		},
		{
			path: '/projects/:projectId/info',
			name: 'project.info',
			component: () => import('@/views/project/ProjectInfo.vue')			,
			meta: {
				showAsModal: true,
			},
			props: route => ({ projectId: Number(route.params.projectId as string) }),
		},
		{
			path: '/projects/:projectId',
			name: 'project.index',
			redirect(to) {
				const viewId = getProjectViewId(Number(to.params.projectId as string))

				if (viewId) {
					console.debug('Replaced list view with', viewId)
				}

				return {
					name: 'project.view',
					params: {
						projectId: parseInt(to.params.projectId as string),
						viewId: viewId ?? 0,
					},
				}
			},
		},
		{
			path: '/projects/:projectId/:viewId',
			name: 'project.view',
			component: () => import('@/views/project/ProjectView.vue'),
			props: route => ({ 
				projectId: parseInt(route.params.projectId as string),
				viewId: route.params.viewId ? parseInt(route.params.viewId as string): undefined,
			}),
		},
		{
			path: '/teams',
			name: 'teams.index',
			component: () => import('@/views/teams/ListTeams.vue'),
		},
		{
			path: '/teams/new',
			name: 'teams.create',
			component: () =>  import('@/views/teams/NewTeam.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/teams/:id/edit',
			name: 'teams.edit',
			component: () => import('@/views/teams/EditTeam.vue'),
		},
		{
			path: '/labels',
			name: 'labels.index',
			component: () => import('@/views/labels/ListLabels.vue'),
		},
		{
			path: '/labels/new',
			name: 'labels.create',
			component: () => import('@/views/labels/NewLabel.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/filters/new',
			name: 'filters.create',
			component: () => import('@/views/filters/FilterNew.vue'),
			meta: {
				showAsModal: true,
			},
		},
		{
			path: '/auth/openid/:provider',
			name: 'openid.auth',
			component: OpenIdAuth,
		},
		{
			path: '/oauth/authorize',
			name: 'oauth.authorize',
			component: () => import('@/views/user/OAuthAuthorize.vue'),
		},
		{
			path: '/about',
			name: 'about',
			component: () => import('@/views/About.vue'),
		},
		{
			path: '/time-tracking',
			name: 'time-tracking',
			component: () => import('@/views/time-tracking/TimeTracking.vue'),
			meta: {
				requiresTimeTracking: true,
				title: 'timeTracking.title',
			},
		},
		{
			path: '/trash',
			component: () => import('@/views/trash/TrashView.vue'),
			meta: {
				title: 'trash.title',
			},
			children: [
				{
					path: '',
					name: 'trash',
					redirect: {name: 'trash.tasks'},
				},
				{
					path: 'tasks',
					name: 'trash.tasks',
					component: () => import('@/views/trash/TrashTasks.vue'),
				},
				{
					path: 'projects',
					name: 'trash.projects',
					component: () => import('@/views/trash/TrashProjects.vue'),
				},
			],
		},
		{
			path: '/admin',
			component: () => import('@/views/admin/AdminShell.vue'),
			meta: {
				requiresAdminPanel: true,
				adminMode: true,
			},
			children: [
				{
					path: '',
					name: 'admin.overview',
					component: () => import('@/views/admin/OverviewView.vue'),
				},
				{
					path: 'users',
					name: 'admin.users',
					component: () => import('@/views/admin/UsersView.vue'),
				},
				{
					path: 'users/:id(\\d+)/settings',
					name: 'admin.userSettings',
					component: () => import('@/views/admin/UserSettingsView.vue'),
					props: route => ({userId: Number(route.params.id as string)}),
				},
				{
					path: 'projects',
					name: 'admin.projects',
					component: () => import('@/views/admin/ProjectsView.vue'),
				},
				{
					path: 'invite-links',
					name: 'admin.inviteLinks',
					component: () => import('@/views/admin/InviteLinksView.vue'),
					meta: {
						requiresUserInvites: true,
					},
				},
			],
		},
	],
})

export async function getAuthForRoute(to: RouteLocation, authStore: {
	authUser: boolean,
	authLinkShare: boolean,
	info: {pending_email?: string} | null,
	verifyEmail: (token: string) => Promise<unknown>,
	refreshUserInfo: () => Promise<unknown>,
}) {
	// vue-router already decoded to.hash once, so slicing off the prefix yields the original
	// fullPath (e.g. /oauth/authorize?...) losslessly — no extra decodeURIComponent needed.
	const redirectDest = to.name === 'user.login' && to.hash.startsWith(REDIRECT_HASH_PREFIX)
		? to.hash.slice(REDIRECT_HASH_PREFIX.length)
		: ''

	// Accepting replaces the session, so a signed-in browser reaches the page too.
	const guestInviteToken = getSensitiveParam(to, 'guestInvite')
	if (guestInviteToken && to.name !== 'user.guest-invite') {
		return {name: 'user.guest-invite', hash: '#guestInvite=' + guestInviteToken}
	}
	if (!guestInviteToken && to.name === 'user.guest-invite') {
		return {name: 'user.login', hash: ''}
	}

	// Signed-in browsers bounce off the login page, so the token has to be redeemed here.
	const confirmToken = getSensitiveParam(to, 'userEmailConfirm')
	if (confirmToken && authStore.authUser) {
		try {
			// info may predate a change requested in another session; re-read before judging.
			await authStore.refreshUserInfo()
			const hadPending = !!authStore.info?.pending_email
			await authStore.verifyEmail(confirmToken)
			await authStore.refreshUserInfo()
			if (hadPending && !authStore.info?.pending_email) {
				success({message: i18n.global.t('user.settings.updateEmailConfirmed')})
				return {name: 'user.settings.email-update', hash: ''}
			}
		} catch (e) {
			// Keep the original API error code for translation.
			error((e as {cause?: unknown})?.cause ?? e)
		}
		return {name: 'home', hash: ''}
	}

	if (authStore.authUser || authStore.authLinkShare) {
		// An already-signed-in browser that opens a copied /login#redirect=<oauth.authorize> URL
		// must run the OAuth flow with its existing session instead of short-circuiting to home.
		// The destination has no redirect hash, so the second guard pass just early-returns (#2654).
		if (redirectDest) {
			return redirectDest
		}
		return
	}

	const resetToken = getSensitiveParam(to, 'userPasswordReset')
	
	if (resetToken && to.name !== 'user.password-reset.reset') {
		return {name: 'user.password-reset.reset', hash: '#userPasswordReset=' + resetToken}
	}

	if (typeof resetToken === 'undefined' && to.name === 'user.password-reset.reset') {
		return {name: 'user.login'}
	}

	const emailConfirmToken = getSensitiveParam(to, 'userEmailConfirm')
	if (emailConfirmToken) {
		// Save token to localStorage before redirecting
		localStorage.setItem('emailConfirmToken', emailConfirmToken)
		// Redirect to login page where it will be processed
		if (to.name !== 'user.login') {
			return {name: 'user.login'}
		}
	}

	// Keep the destination in the address bar (not just per-browser localStorage) so a native
	// client's /oauth/authorize URL stays copyable into another browser. Hash, not query, so the
	// embedded OAuth params never reach access logs (#2654). Pass fullPath raw: vue-router encodes
	// the hash itself, so an extra encodeURIComponent here would be double-encoded in the URL.
	if (to.name === 'oauth.authorize') {
		return {
			name: 'user.login',
			hash: REDIRECT_HASH_PREFIX + to.fullPath,
		}
	}

	// Fold the hash destination into localStorage: it's the only bridge that survives the
	// external OIDC round-trip out of the SPA, so redirectIfSaved() works after any auth method.
	// vue-router already decoded to.hash once, so it equals the fullPath we wrote above as-is.
	if (to.hash.startsWith(REDIRECT_HASH_PREFIX)) {
		const destination = to.hash.slice(REDIRECT_HASH_PREFIX.length)
		const resolved = router.resolve(destination)
		saveLastVisited(resolved.name as string, resolved.params, resolved.query)
	}

	// Check if the route the user wants to go to is a route which needs authentication. We use this to
	// redirect the user after successful login.
	const isValidUserAppRoute = !AUTH_ROUTE_NAMES.has(to.name as string) &&
		localStorage.getItem('emailConfirmToken') === null

	if (isValidUserAppRoute) {
		saveLastVisited(to.name as string, to.params, to.query)
	}

	if (isValidUserAppRoute) {
		return {name: 'user.login'}
	}
	
	if(localStorage.getItem('emailConfirmToken') !== null && to.name !== 'user.login') {
		return {name: 'user.login', query: to.query}
	}
}

function getGuestRedirect(to: RouteLocationNormalized, authStore: ReturnType<typeof useAuthStore>) {
	if (!authStore.authUser || !authStore.isGuest) {
		return
	}
	return guestRedirect(authStore.info, to.name, authStore.settings.default_project_id)
}

router.beforeEach(async (to, from) => {
	const authStore = useAuthStore()

	await authStore.checkAuth()

	const guestRoute = getGuestRedirect(to, authStore)
	if (guestRoute) return guestRoute

	if (to.meta?.requiresAdminPanel) {
		// Also awaits config hydration, so the license check doesn't race the empty default.
		const info = await loadUserInfo()
		const featureOn = useConfigStore().isProFeatureEnabled(PRO_FEATURE.ADMIN_PANEL)
		if (!featureOn || !info?.is_admin) {
			return {name: 'not-found'}
		}
	}

	if (to.meta?.requiresUserInvites) {
		const baseStore = useBaseStore()
		await baseStore.appReady
		const configStore = useConfigStore()
		if (!configStore.isProFeatureEnabled(PRO_FEATURE.USER_INVITES)) {
			return {name: 'not-found'}
		}
	}

	if (to.meta?.requiresTimeTracking) {
		const baseStore = useBaseStore()
		await baseStore.appReady
		const configStore = useConfigStore()
		if (!configStore.isProFeatureEnabled(PRO_FEATURE.TIME_TRACKING)) {
			return {name: 'not-found'}
		}
	}

	if(from.hash.startsWith(LINK_SHARE_HASH_PREFIX)) {
		to.hash = from.hash
	}

	if (to.hash.startsWith(LINK_SHARE_HASH_PREFIX) && !authStore.authLinkShare) {
		saveLastVisited(to.name as string, to.params, to.query)
		return {
			name: 'link-share.auth',
			params: {
				share: to.hash.replace(LINK_SHARE_HASH_PREFIX, ''),
			},
		}
	}

	const newRoute = await getAuthForRoute(to, authStore)
	if(newRoute) {
		// A string target (the decoded redirect destination for an authed browser) already
		// carries its own query/path and no redirect hash, so navigate to it verbatim — don't
		// re-attach to.hash or it would re-enter the redirect loop.
		if (typeof newRoute === 'string') {
			return newRoute
		}
		return {
			hash: to.hash,
			...newRoute,
		}
	}

	// to.fullPath keeps the redirect hash url-encoded while to.hash is decoded, so the endsWith
	// check below never matches and would re-append the hash forever. The hash is already on the
	// URL here, so skip the re-attach (#2654).
	if (to.hash.startsWith(REDIRECT_HASH_PREFIX)) {
		return
	}

	if(!to.fullPath.endsWith(to.hash)) {
		return to.fullPath + to.hash
	}
})


export default router
