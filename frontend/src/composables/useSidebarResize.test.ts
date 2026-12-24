import {mount} from '@vue/test-utils'
import {defineComponent, h, nextTick, reactive} from 'vue'
import {beforeEach, expect, it, vi} from 'vitest'

const store = vi.hoisted(() => ({current: undefined as unknown}))
const mutateAsync = vi.hoisted(() => vi.fn())
vi.mock('@/stores/auth', () => ({useAuthStore: () => store.current}))
vi.mock('@/client/queries/account', () => ({useUpdateFrontendSettingsMutation: () => ({mutateAsync})}))

import {useSidebarResize} from './useSidebarResize'

const auth = reactive({
	session: {
		id: 1,
		type: 1,
	},
	settings: {
		frontend_settings: {sidebar_width: 400 as number | null},
	},
})

function mountSidebar() {
	return mount(defineComponent({
		setup() {
			const {sidebarWidthStyle, startResize} = useSidebarResize()
			return () => h('div', {onMousedown: startResize}, sidebarWidthStyle.value)
		},
	}))
}

function move(clientX: number) {
	document.dispatchEvent(new MouseEvent('mousemove', {clientX}))
	return nextTick()
}

beforeEach(() => {
	store.current = auth
	auth.settings.frontend_settings.sidebar_width = 400
	mutateAsync.mockReset()
})

it('uses the saved width of the next user after the layout was mounted again', async () => {
	const first = mountSidebar()
	await nextTick()
	expect(first.text()).toBe('400px')
	first.unmount()

	auth.settings.frontend_settings.sidebar_width = 250
	const second = mountSidebar()
	await nextTick()
	expect(second.text()).toBe('250px')

	auth.settings.frontend_settings.sidebar_width = null
	await nextTick()
	expect(second.text()).toBe('300px')
	second.unmount()
})

it('keeps the dragged width until it is saved', async () => {
	let finishSaving!: () => void
	mutateAsync.mockReturnValue(new Promise<void>(resolve => {
		finishSaving = resolve
	}))
	const wrapper = mountSidebar()
	await wrapper.trigger('mousedown')
	await move(900)
	expect(wrapper.text()).toBe('500px')
	await move(350)
	document.dispatchEvent(new MouseEvent('mouseup'))
	await nextTick()
	expect(wrapper.text()).toBe('350px')
	expect(mutateAsync).toHaveBeenCalledExactlyOnceWith({
		id: 1,
		type: 1,
		frontendSettings: {sidebar_width: 350},
	})

	auth.settings.frontend_settings.sidebar_width = 360
	finishSaving()
	await vi.waitFor(() => expect(wrapper.text()).toBe('360px'))
	wrapper.unmount()
})
