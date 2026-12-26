import {test, expect} from '../../support/fixtures'
import {openWs, waitForMessage, sendMessage, authenticateWs, subscribeWs, collectMessages, closeWs} from '../../support/websocket'
import {UserFactory} from '../../factories/user'
import {TEST_PASSWORD} from '../../support/constants'
import type {APIRequestContext} from '@playwright/test'
import type WebSocket from 'ws'

const MAX_SUBSCRIPTIONS = 50

/** Login without setting page localStorage — just returns the token. */
async function loginRaw(apiContext: APIRequestContext, user: {username: string}): Promise<{token: string}> {
	const response = await apiContext.post('login', {
		data: {username: user.username, password: TEST_PASSWORD},
	})
	return response.json()
}

/** A second user adds the current one to a team, which notifies the current user. */
async function triggerNotification(apiContext: APIRequestContext, currentUser: {username: string}) {
	const [doer] = await UserFactory.create(1, {id: 100}, false)
	const {token} = await loginRaw(apiContext, doer)
	const headers = {Authorization: `Bearer ${token}`}

	const teamResponse = await apiContext.put('teams', {
		data: {name: 'Scope Test Team'},
		headers,
	})
	const team = await teamResponse.json()

	const addResponse = await apiContext.put(`teams/${team.id}/members`, {
		data: {username: currentUser.username},
		headers,
	})
	expect(addResponse.ok()).toBe(true)
}

function request(ws: WebSocket, action: string, event: string) {
	const reply = waitForMessage(ws)
	sendMessage(ws, {
		action,
		event,
	})
	return reply
}

function acknowledged(scope: string) {
	return {
		action: 'subscribed',
		event: scope,
	}
}

async function fillSubscriptions(ws: WebSocket) {
	for (let id = 1; id <= MAX_SUBSCRIPTIONS; id++) {
		expect(await request(ws, 'subscribe', `project:${id}`)).toEqual(acknowledged(`project:${id}`))
	}
}

test.describe('WebSocket Protocol', () => {

	test.describe('Authentication', () => {
		test('authenticates with valid token', async ({userToken}) => {
			const ws = await openWs()
			try {
				const msg = await authenticateWs(ws, userToken)
				expect(msg.action).toBe('auth.success')
				expect(msg.success).toBe(true)
			} finally {
				closeWs(ws)
			}
		})

		test('rejects invalid token', async () => {
			const ws = await openWs()
			try {
				sendMessage(ws, {action: 'auth', token: 'invalid-token'})
				const msg = await waitForMessage(ws)
				expect(msg.error).toBe('invalid_token')
			} finally {
				closeWs(ws)
			}
		})

		test('closes connection after auth timeout', async () => {
			test.setTimeout(45000)
			const ws = await openWs()
			const closed = new Promise<{code: number; reason: string}>((resolve) => {
				ws.on('close', (code, reason) => {
					resolve({code, reason: reason.toString()})
				})
			})
			const result = await closed
			// websocket StatusPolicyViolation = 1008
			expect(result.code).toBe(1008)
		})

		test('re-authenticates with a token of the same session', async ({userToken}) => {
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				sendMessage(ws, {action: 'auth', token: userToken})
				const msg = await waitForMessage(ws)
				expect(msg).toEqual({action: 'auth.success', success: true})
			} finally {
				closeWs(ws)
			}
		})

		test('rejects re-authentication with a token of another session', async ({apiContext, userToken, currentUser}) => {
			// A fresh login creates a new session for the same user
			const {token: otherSessionToken} = await loginRaw(apiContext, currentUser)
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				const closed = new Promise<void>((resolve) => ws.on('close', () => resolve()))
				sendMessage(ws, {action: 'auth', token: otherSessionToken})
				const msg = await waitForMessage(ws)
				expect(msg.error).toBe('invalid_token')
				await closed
			} finally {
				closeWs(ws)
			}
		})
	})

	test.describe('Subscribe / Unsubscribe Events', () => {
		test('subscribes to valid event', async ({userToken}) => {
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				sendMessage(ws, {action: 'subscribe', event: 'notification.created'})
				// No error response means success — verify by collecting messages
				// for a short window. If there was an error, it would arrive.
				const messages = await collectMessages(ws, 500)
				const errors = messages.filter(m => m.error)
				expect(errors).toHaveLength(0)
			} finally {
				closeWs(ws)
			}
		})

		test('rejects invalid event', async ({userToken}) => {
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				sendMessage(ws, {action: 'subscribe', event: 'nonexistent.event'})
				const msg = await waitForMessage(ws)
				expect(msg.error).toBe('invalid_event')
				expect(msg.event).toBe('nonexistent.event')
			} finally {
				closeWs(ws)
			}
		})

		test('requires auth before subscribe', async () => {
			const ws = await openWs()
			try {
				sendMessage(ws, {action: 'subscribe', event: 'notification.created'})
				const msg = await waitForMessage(ws)
				expect(msg.error).toBe('auth_required')
			} finally {
				closeWs(ws)
			}
		})

		test('unsubscribe stops receiving events', async ({apiContext, userToken, currentUser}) => {
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				subscribeWs(ws, 'notification.created')

				// Create a second user to trigger the notification
				const [userA] = await UserFactory.create(1, {id: 100}, false)
				const {token: tokenA} = await loginRaw(apiContext, userA)

				// User A creates a team
				const teamResponse = await apiContext.put('teams', {
					data: {name: 'Test Team'},
					headers: {Authorization: `Bearer ${tokenA}`},
				})
				const team = await teamResponse.json()

				// Unsubscribe before the notification is triggered
				sendMessage(ws, {action: 'unsubscribe', event: 'notification.created'})
				// Give the server a moment to process the unsubscribe
				await new Promise(r => setTimeout(r, 200))

				// Now add currentUser to team — should NOT receive WS notification
				await apiContext.put(`teams/${team.id}/members`, {
					data: {username: currentUser.username},
					headers: {Authorization: `Bearer ${tokenA}`},
				})

				// Collect messages for 2 seconds — should get none
				const messages = await collectMessages(ws, 2000)
				const notifications = messages.filter(m => m.event === 'notification.created')
				expect(notifications).toHaveLength(0)
			} finally {
				closeWs(ws)
			}
		})
	})

	test.describe('Scopes', () => {
		let ws: WebSocket

		test.beforeEach(async ({userToken}) => {
			ws = await openWs()
			await authenticateWs(ws, userToken)
		})

		test.afterEach(() => closeWs(ws))

		test('authentication alone delivers no events', async ({apiContext, currentUser}) => {
			const messages = collectMessages(ws, 3000)
			await triggerNotification(apiContext, currentUser)
			expect(await messages).toEqual([])
		})

		test('acknowledges scopes but not events', async () => {
			// Replies keep their order, so an acknowledged event would arrive before the scope's.
			subscribeWs(ws, 'notification.created')
			expect(await request(ws, 'subscribe', 'projects')).toEqual(acknowledged('projects'))
		})

		test('acknowledges each overlapping scope', async () => {
			for (const scope of ['tasks', 'project:12', 'task:42', 'project:12']) {
				expect(await request(ws, 'subscribe', scope)).toEqual(acknowledged(scope))
			}
		})

		for (const event of ['project:0', 'project:01', 'project:+1', 'task:abc', 'task:9223372036854775808', 'comment:1']) {
			test(`rejects the invalid scope ${event}`, async () => {
				expect(await request(ws, 'subscribe', event)).toEqual({
					error: 'invalid_event',
					event,
				})
			})
		}

		test('requires auth before subscribing to a scope', async () => {
			const unauthenticated = await openWs()
			try {
				expect(await request(unauthenticated, 'subscribe', 'project:12')).toEqual({error: 'auth_required'})
			} finally {
				closeWs(unauthenticated)
			}
		})

		test('limits subscriptions until one is removed', async () => {
			await fillSubscriptions(ws)

			expect(await request(ws, 'subscribe', 'tasks')).toEqual({
				error: 'too_many_subscriptions',
				event: 'tasks',
			})
			expect(await request(ws, 'subscribe', 'project:1')).toEqual(acknowledged('project:1'))

			sendMessage(ws, {
				action: 'unsubscribe',
				event: 'project:1',
			})
			expect(await request(ws, 'subscribe', 'tasks')).toEqual(acknowledged('tasks'))
		})

		test('token renewal keeps subscriptions', async ({apiContext, userToken, currentUser}) => {
			subscribeWs(ws, 'notification.created')
			for (let id = 1; id < MAX_SUBSCRIPTIONS; id++) {
				expect(await request(ws, 'subscribe', `project:${id}`)).toEqual(acknowledged(`project:${id}`))
			}

			await authenticateWs(ws, userToken)

			// Only a full set rejects this, so the scopes are still there.
			expect(await request(ws, 'subscribe', 'tasks')).toEqual({
				error: 'too_many_subscriptions',
				event: 'tasks',
			})
			const delivered = waitForMessage(ws, 10000)
			await triggerNotification(apiContext, currentUser)
			expect((await delivered).event).toBe('notification.created')
		})

		test('a reconnect starts without subscriptions', async ({apiContext, userToken, currentUser}) => {
			subscribeWs(ws, 'notification.created')
			expect(await request(ws, 'subscribe', 'tasks')).toEqual(acknowledged('tasks'))
			const closed = new Promise<void>((resolve) => ws.on('close', () => resolve()))
			closeWs(ws)
			await closed

			ws = await openWs()
			await authenticateWs(ws, userToken)
			const messages = collectMessages(ws, 3000)
			await triggerNotification(apiContext, currentUser)
			expect(await messages).toEqual([])

			await fillSubscriptions(ws)
		})
	})

	test.describe('Message Delivery', () => {
		test('receives notification when added to team', async ({apiContext, userToken, currentUser}) => {
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				subscribeWs(ws, 'notification.created')

				// Create a second user (the doer)
				const [userA] = await UserFactory.create(1, {id: 100}, false)
				const {token: tokenA} = await loginRaw(apiContext, userA)

				// User A creates a team
				const teamResponse = await apiContext.put('teams', {
					data: {name: 'Notification Test Team'},
					headers: {Authorization: `Bearer ${tokenA}`},
				})
				const team = await teamResponse.json()

				// Listening first: the notification can arrive before the response.
				const received = waitForMessage(ws, 10000)
				// User A adds currentUser to the team
				const addResponse = await apiContext.put(`teams/${team.id}/members`, {
					data: {username: currentUser.username},
					headers: {Authorization: `Bearer ${tokenA}`},
				})
				expect(addResponse.ok()).toBe(true)

				// currentUser should receive the notification via WebSocket
				const msg = await received
				expect(msg.event).toBe('notification.created')
				expect(msg.data).toBeDefined()
			} finally {
				closeWs(ws)
			}
		})

		test('doer does not receive own notification', async ({apiContext, userToken}) => {
			const ws = await openWs()
			try {
				await authenticateWs(ws, userToken)
				subscribeWs(ws, 'notification.created')

				// Create a second user
				const [otherUser] = await UserFactory.create(1, {id: 100}, false)

				// currentUser creates a team (they are the doer)
				const teamResponse = await apiContext.put('teams', {
					data: {name: 'Doer Test Team'},
					headers: {Authorization: `Bearer ${userToken}`},
				})
				const team = await teamResponse.json()

				// currentUser adds otherUser — currentUser is the doer
				await apiContext.put(`teams/${team.id}/members`, {
					data: {username: otherUser.username},
					headers: {Authorization: `Bearer ${userToken}`},
				})

				// currentUser should NOT receive a notification (they did the action)
				const messages = await collectMessages(ws, 3000)
				const notifications = messages.filter(m => m.event === 'notification.created')
				expect(notifications).toHaveLength(0)
			} finally {
				closeWs(ws)
			}
		})

		test('multiple connections receive same notification', async ({apiContext, userToken, currentUser}) => {
			const ws1 = await openWs()
			const ws2 = await openWs()
			try {
				// Both connections authenticate as the same user
				await authenticateWs(ws1, userToken)
				await authenticateWs(ws2, userToken)
				subscribeWs(ws1, 'notification.created')
				subscribeWs(ws2, 'notification.created')

				// Create a second user to trigger notification
				const [userA] = await UserFactory.create(1, {id: 100}, false)
				const {token: tokenA} = await loginRaw(apiContext, userA)

				const teamResponse = await apiContext.put('teams', {
					data: {name: 'Multi-Connection Team'},
					headers: {Authorization: `Bearer ${tokenA}`},
				})
				const team = await teamResponse.json()

				const received = Promise.all([
					waitForMessage(ws1, 10000),
					waitForMessage(ws2, 10000),
				])
				await apiContext.put(`teams/${team.id}/members`, {
					data: {username: currentUser.username},
					headers: {Authorization: `Bearer ${tokenA}`},
				})

				// Both connections should receive the notification
				const [msg1, msg2] = await received
				expect(msg1.event).toBe('notification.created')
				expect(msg2.event).toBe('notification.created')
			} finally {
				closeWs(ws1)
				closeWs(ws2)
			}
		})
	})
})
