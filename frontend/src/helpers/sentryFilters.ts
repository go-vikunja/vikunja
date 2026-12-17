import {ApiError} from '@/client/problem'
import {SENSITIVE_QUERY_PARAMS} from '@/helpers/sensitiveQueryParams'

// Failed requests are surfaced to the user through the UI already, and an
// expired session (401 on token refresh) is expected rather than a bug.
// Errors wrapping one of them via `cause` count too.
const MAX_CAUSE_DEPTH = 10

// Thrown when a user has an old index.html open and a deploy changed the asset
// hashes. handleChunkLoadErrors() reloads the page instead.
// The MIME variants are what browsers report when the server answers the request
// for a gone chunk with index.html instead of a 404.
const CHUNK_LOAD_ERROR_PATTERNS = [
	/failed to fetch dynamically imported module/i,
	/error loading dynamically imported module/i,
	/importing a module script failed/i,
	/unable to preload css/i,
	/is not a valid javascript mime type/i,
	/was blocked because of a disallowed mime type/i,
	/expected a javascript(-or-wasm)? module script but the server responded with a mime type/i,
]

// Fallout from a chunk that never arrived, after handleChunkLoadErrors() already
// reacted to it: vite's preload helper resolves the import with `undefined` once
// we preventDefault() its vite:preloadError, and vue-router turns that into
// "Couldn't resolve component" while the reload is still in flight.
// The timeout is createAsyncComponent()'s — a network too slow to deliver the
// chunk within a minute, which is nothing we can fix either.
const STALE_CHUNK_FALLOUT_PATTERNS = [
	/couldn['’]t resolve component/i,
	/async component timed out after \d+ms/i,
]

// Injected into our page by browser extensions and by in-app webviews
// (Instagram, WeChat, ...). Their scripts run on our origin but none of it is
// our code, and we can't fix any of it.
const THIRD_PARTY_INJECTION_PATTERNS = [
	/runtime\.sendmessage\(\)/i,
	/window\.webkit\.messagehandlers/i,
	/error invoking postmessage/i,
	/weixinpostmessagehandlers/i,
	/wkwebview api client did not respond/i,
]

// fetch() rejects with a bare TypeError, so the message text is the only signal the request never landed.
const NETWORK_ERROR_PATTERNS = [
	/failed to fetch/i,
	/fetch failed/i,
	/load failed/i,
	/networkerror/i,
]

// Vue's DOM ops hitting a node a browser translator swapped out from under it.
const DETACHED_NODE_ERROR_PATTERN = /\b(?:insertBefore|nextSibling|parentNode|removeChild)\b/

const THIRD_PARTY_URL_PATTERN = /^(?:(?:chrome|moz|safari-web|safari|ms-browser)-extension:|iabjs:)/i

type SentryEventLike = {
	message?: string
	exception?: {
		values?: {
			type?: string
			value?: string
			stacktrace?: {
				frames?: {filename?: string}[]
			}
		}[]
	}
}

function isRequestError(e: unknown): boolean {
	if (e instanceof TypeError && NETWORK_ERROR_PATTERNS.some(pattern => pattern.test(e.message))) {
		return true
	}

	// 5xx are server bugs we want to see.
	if (e instanceof ApiError) {
		return e.status < 500
	}

	return isApiErrorBody(e)
}

// Problem bodies copied out of an ApiError, e.g. RefreshTokenError's cause.
// Requiring a plain object keeps out DOMException and other Error subclasses,
// which also carry a `code` and a `message`.
function isApiErrorBody(e: unknown): boolean {
	if (typeof e !== 'object' || e === null || Object.getPrototypeOf(e) !== Object.prototype) {
		return false
	}

	const {code, message, status, detail} = e as {code?: unknown, message?: unknown, status?: unknown, detail?: unknown}

	if (typeof status === 'number' && status >= 500) return false
	if (typeof status === 'number' && status >= 400 && typeof detail === 'string') return true

	return (typeof code === 'number' || typeof code === 'string')
		&& typeof message === 'string'
}

export function isChunkLoadError(message: unknown): boolean {
	return typeof message === 'string'
		&& CHUNK_LOAD_ERROR_PATTERNS.some(pattern => pattern.test(message))
}

function isNoisyMessage(message: unknown): boolean {
	if (typeof message !== 'string') {
		return false
	}

	return isChunkLoadError(message)
		|| STALE_CHUNK_FALLOUT_PATTERNS.some(pattern => pattern.test(message))
		|| THIRD_PARTY_INJECTION_PATTERNS.some(pattern => pattern.test(message))
}

function hasThirdPartyTopFrame(event?: SentryEventLike): boolean {
	return event?.exception?.values?.some(value => {
		const frames = value?.stacktrace?.frames
		// Sentry orders frames oldest first, so the one that threw is last.
		const filename = frames?.[frames.length - 1]?.filename

		return typeof filename === 'string' && THIRD_PARTY_URL_PATTERN.test(filename)
	}) ?? false
}

// Sentry sends an event even when it has neither a message nor an exception to
// put in it, e.g. after a `Promise.reject()` with no value. There is nothing to
// act on in those.
function hasNothingToReport(event?: SentryEventLike): boolean {
	if (!event || event.message) {
		return false
	}

	const values = event.exception?.values

	return !values?.length || values.every(value => !value?.value && !value?.type)
}

// `Promise.reject({})`: Sentry still fills in a type and value, so
// hasNothingToReport() doesn't catch it.
function isEmptyObject(e: unknown): boolean {
	return typeof e === 'object'
		&& e !== null
		&& Object.getPrototypeOf(e) === Object.prototype
		&& Object.keys(e).length === 0
}

// Chrome's and Edge's translators replace text nodes Vue still references with
// <font> wrappers. We never render <font> ourselves, only user HTML might.
function isPageMachineTranslated(): boolean {
	if (typeof document === 'undefined') {
		return false
	}

	return Array.from(document.getElementsByTagName('font'))
		.some(font => !font.closest('[data-user-content]'))
}

function isTranslatorDomError(e: unknown): boolean {
	return (e instanceof TypeError || (e instanceof DOMException && e.name === 'NotFoundError'))
		&& DETACHED_NODE_ERROR_PATTERN.test(e.message)
		&& isPageMachineTranslated()
}

export function shouldDropEvent(originalException: unknown, event?: SentryEventLike): boolean {
	if (isNoisyMessage(event?.message)) {
		return true
	}

	if (event?.exception?.values?.some(value => isNoisyMessage(value?.value))) {
		return true
	}

	if (hasThirdPartyTopFrame(event)) {
		return true
	}

	if (isTranslatorDomError(originalException)) {
		return true
	}

	if (hasNothingToReport(event) || isEmptyObject(originalException)) {
		return true
	}

	let current = originalException

	for (let depth = 0; depth < MAX_CAUSE_DEPTH && current; depth++) {
		if (isRequestError(current) || isNoisyMessage((current as {message?: unknown}).message)) {
			return true
		}

		current = (current as {cause?: unknown}).cause
	}

	return false
}


// Only a resource the browser fetched can fail for a reason we own: a wrong
// path, a stale deploy, a 404. data:, blob: and cid: srcs carry their own bytes,
// so an error there is undecodable bytes, not a load failure, and the payload
// ends up in the issue title where it defeats grouping.
const FETCHED_RESOURCE_PROTOCOLS = new Set(['http:', 'https:'])

export function isReportableResourceUrl(url: string, pageUrl: string): boolean {
	let resource: URL
	let page: URL
	try {
		resource = new URL(url)
		page = new URL(pageUrl)
	} catch {
		// A src the browser could not resolve at all, e.g. an empty one.
		return false
	}

	if (!FETCHED_RESOURCE_PROTOCOLS.has(resource.protocol)) {
		return false
	}

	// API images arrive as blob: or data: urls, so a cross-origin one comes from
	// user content, a custom logo or a browser extension, never from our bundle.
	if (resource.origin !== page.origin) {
		return false
	}

	// An empty, blank or fragment-only src resolves to the page itself, which is never a resource.
	resource.hash = ''
	page.hash = ''

	return resource.href !== page.href
}


export function stripNavigationFragment<T>(span: T): T {
	if (!span || typeof span !== 'object' || !('op' in span) || typeof span.op !== 'string' ||
		!('description' in span) || typeof span.description !== 'string' ||
		!(span.op.startsWith('browser.') || span.op.startsWith('navigation.'))) {
		return span
	}
	// Navigation timings retain the initial fragment after history.replaceState.
	return {...span, description: span.description.split('#')[0]}
}

// Streamed spans (Sentry v11) keep the document URL on url.full instead of the description.
export function stripSpanNavigationFragment<T extends {attributes?: Record<string, unknown>}>(span: T): T {
	const op = span.attributes?.['sentry.op']
	const url = span.attributes?.['url.full']
	if (typeof op !== 'string' || !op.startsWith('browser.') || typeof url !== 'string') {
		return span
	}
	return {...span, attributes: {...span.attributes, 'url.full': url.split('#')[0]}}
}

const SHARE_AUTH_PATH = /((?:\/|%2f)shares?(?:\/|%2f))[^/?#\s"']+?((?:\/|%2f)auth\b)/gi
// OpenID and migration callbacks: the backend redeems a bare code, Trello puts its token in the fragment.
const OAUTH_CALLBACK_PARAMS = ['code', 'state', 'token']
const REDACTED_QUERY_PARAMS = [...SENSITIVE_QUERY_PARAMS, ...OAUTH_CALLBACK_PARAMS]
const SENSITIVE_PARAM_PATTERN = new RegExp(`((?:^|[?&#]|%3F|%26|%23)(?:share-auth-token|${REDACTED_QUERY_PARAMS.join('|')})(?:=|%3D))[^&#\\s"']*`, 'gi')
// Sentry's router instrumentation copies bare route params and query values into span attributes.
const SENSITIVE_ATTRIBUTE_KEYS = new Set([
	'params.share',
	'url.path.parameter.share',
	...REDACTED_QUERY_PARAMS.map(param => `query.${param}`),
])

export function redactSensitiveParams<T>(value: T): T {
	return redact(value, new WeakMap())
}

// Events can hold cycles: console breadcrumbs keep the raw logged arguments
// until Sentry normalizes the event, which happens after our event processor.
function redact<T>(value: T, copies: WeakMap<object, unknown>): T {
	if (typeof value === 'string') {
		return value.replace(SHARE_AUTH_PATH, '$1[Filtered]$2').replace(SENSITIVE_PARAM_PATTERN, '$1[Filtered]') as T
	}

	if (!value || typeof value !== 'object') {
		return value
	}

	if (copies.has(value)) {
		return copies.get(value) as T
	}

	if (Array.isArray(value)) {
		const copy: unknown[] = []
		copies.set(value, copy)
		for (const item of value) {
			copy.push(redact(item, copies))
		}
		return copy as T
	}

	if (Object.getPrototypeOf(value) === Object.prototype) {
		const copy: Record<string, unknown> = {}
		copies.set(value, copy)
		for (const [key, v] of Object.entries(value)) {
			copy[key] = SENSITIVE_ATTRIBUTE_KEYS.has(key) ? '[Filtered]' : redact(v, copies)
		}
		return copy as T
	}

	return value
}
