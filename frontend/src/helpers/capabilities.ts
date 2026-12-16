import type {RouteLocationRaw, RouteRecordNameGeneric} from 'vue-router'

type CapabilityUser = {is_guest?: boolean} | null | undefined

// UI only: pkg/models/guest_routes.go is the real boundary.
const GUEST_HIDDEN_ROUTES: ReadonlySet<string> = new Set([
	'project.create',
	'project.createFromParent',
	'project.settings.edit',
	'project.settings.background',
	'project.settings.duplicate',
	'project.settings.share',
	'project.settings.webhooks',
	'project.settings.delete',
	'project.settings.archive',
	'project.settings.views',
	'filter.settings.edit',
	'filter.settings.delete',
	'filters.create',
	'teams.index',
	'teams.create',
	'teams.edit',
	'time-tracking',
	'trash',
	'trash.tasks',
	'trash.projects',
	'user.settings.webhooks',
	'user.settings.bots',
	'user.settings.mcp',
	'user.settings.feeds',
	'user.settings.linked-accounts',
	'user.settings.deletion',
	'migrate.start',
	'migrate.csv',
	'migrate.service',
])

export function isRouteAllowed(user: CapabilityUser, routeName: RouteRecordNameGeneric): boolean {
	return !user?.is_guest || typeof routeName !== 'string' || !GUEST_HIDDEN_ROUTES.has(routeName)
}

export function guestRedirect(
	user: CapabilityUser,
	routeName: RouteRecordNameGeneric,
	defaultProjectId?: number,
): RouteLocationRaw | undefined {
	if (isRouteAllowed(user, routeName)) return undefined
	return defaultProjectId
		? {name: 'project.index', params: {projectId: defaultProjectId}}
		: {name: 'home'}
}
