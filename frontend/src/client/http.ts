import {client} from '@/client/generated/client.gen'
import type {ResolvedRequestOptions} from '@/client/generated/client/types.gen'
import {
	assertClientRequestContext,
	assertClientRequestMatchesContext,
	captureClientRequestContext,
	type ClientRequestContext,
} from '@/client/requestContext'
import {normalizeProblemBody} from '@/client/problem'
import {getToken, refreshToken} from '@/helpers/auth'
import {getApiBaseUrl} from '@/helpers/apiUrl'
import {AUTH_TYPES} from '@/constants/auth'

async function getProblemCode(response: Response): Promise<number | null> {
	try {
		const problem = await response.clone().json() as {code?: unknown}
		return typeof problem.code === 'number' ? problem.code : null
	} catch {
		return null
	}
}

const sentRequests = new WeakMap<Request, {
	context: ClientRequestContext
	token: string | null
	retry?: Request
}>()

// The generated client hands these out as a stream.
function isStreamingResponse(response: Response, options: ResolvedRequestOptions): boolean {
	return response.ok && options.parseAs === 'auto' && response.headers.get('Content-Type') === null
}

async function fenceResponseBody(
	response: Response,
	context: ClientRequestContext,
	options: ResolvedRequestOptions,
): Promise<Response> {
	assertClientRequestContext(context)
	if (response.body === null || isStreamingResponse(response, options)) {
		return response
	}

	// Handing the drained blob back fences without the clone's second copy of a large download.
	if (response.ok && options.parseAs === 'blob') {
		const blob = await response.blob()
		assertClientRequestContext(context)
		return new Response(blob, {
			status: response.status,
			statusText: response.statusText,
			headers: response.headers,
		})
	}

	await response.clone().arrayBuffer()
	assertClientRequestContext(context)
	return response
}

export function configureApiClient(): void {
	client.setConfig({
		baseUrl: getApiBaseUrl(),
		credentials: 'include',
		throwOnError: true,
	})
	client.interceptors.request.clear()
	client.interceptors.response.clear()
	client.interceptors.error.clear()

	client.interceptors.request.use((request, options: ResolvedRequestOptions) => {
		const context = captureClientRequestContext()
		assertClientRequestMatchesContext(request, context, options.baseUrl)

		const token = getToken()
		if (!token) {
			sentRequests.set(request, {context, token})
			return request
		}

		const headers = new Headers(request.headers)
		headers.set('Authorization', `Bearer ${token}`)
		const managedRequest = new Request(request, {headers})
		sentRequests.set(managedRequest, {
			context,
			token,
			retry: managedRequest.clone(),
		})
		return managedRequest
	})

	client.interceptors.response.use(async (response, request, options: ResolvedRequestOptions) => {
		const {context, token, retry} = sentRequests.get(request)!
		sentRequests.delete(request)
		response = await fenceResponseBody(response, context, options)

		if (!retry || response.status !== 401) {
			return response
		}
		const problemCode = await getProblemCode(response)
		assertClientRequestContext(context)
		if (problemCode !== 11 || context.identity?.type !== AUTH_TYPES.USER) {
			return response
		}

		if (getToken() === token) {
			try {
				await refreshToken(true)
			} catch {
				assertClientRequestContext(context)
				return response
			}
			assertClientRequestContext(context)
		}

		const headers = new Headers(retry.headers)
		headers.set('Authorization', `Bearer ${getToken()}`)
		const retryResponse = await (options.fetch ?? globalThis.fetch)(new Request(retry, {headers}))
		return fenceResponseBody(retryResponse, context, options)
	})

	client.interceptors.error.use((error, response) => normalizeProblemBody(error, response))
}
