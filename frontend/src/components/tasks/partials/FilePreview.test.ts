import {
	describe,
	it,
	expect,
	beforeEach,
	afterEach,
	vi,
} from 'vitest'
import {
	mount,
	flushPromises,
	type VueWrapper,
} from '@vue/test-utils'
import FilePreview from './FilePreview.vue'
import {ApiError} from '@/client/problem'
import {queryClient} from '@/client/queryClient'
import {attachmentKeys} from '@/client/queries/attachments'
import type {TaskAttachment as IAttachment} from '@/client/generated'

const {getBlobUrl} = vi.hoisted(() => ({getBlobUrl: vi.fn()}))

vi.mock('@/client/generated', () => ({taskAttachmentsPreview: getBlobUrl}))

function attachment(): IAttachment {
	return {
		id: 1,
		task_id: 1,
		file: {
			name: 'chart.png',
			mime: 'image/png',
		},
	} as unknown as IAttachment
}

const mountedPreviews: VueWrapper[] = []

function mountPreview() {
	const wrapper = mount(FilePreview, {
		props: {modelValue: attachment()},
		global: {stubs: {Icon: true}},
	})
	mountedPreviews.push(wrapper)
	return wrapper
}

beforeEach(() => {
	queryClient.removeQueries({queryKey: attachmentKeys.blobs})
	URL.createObjectURL = vi.fn(blob => (blob as Blob & {testUrl?: string}).testUrl ?? 'blob:real-attachment')
	window.URL.revokeObjectURL = vi.fn()
	getBlobUrl.mockReset()
})

afterEach(() => {
	mountedPreviews.splice(0).forEach(wrapper => wrapper.unmount())
	vi.useRealTimers()
})

describe('FilePreview.vue', () => {
	it('keeps the thumbnail when a list refetch hands over a new object with the same ids', async () => {
		getBlobUrl.mockResolvedValue({data: Object.assign(new Blob(['bytes'], {type: 'image/png'}), {testUrl: 'blob:md'})})

		const wrapper = mountPreview()
		await flushPromises()
		expect(wrapper.find('img').attributes('src')).toBe('blob:md')

		await wrapper.setProps({modelValue: attachment()})

		expect(wrapper.find('img').attributes('src')).toBe('blob:md')
		expect(getBlobUrl).toHaveBeenCalledTimes(1)
	})

	it('requests the md preview and revokes the url it owns when it unmounts', async () => {
		getBlobUrl.mockResolvedValue({data: Object.assign(new Blob(['bytes'], {type: 'image/png'}), {testUrl: 'blob:md'})})

		const wrapper = mountPreview()
		await flushPromises()

		expect(getBlobUrl).toHaveBeenCalledWith(expect.objectContaining({
			path: {
				task: 1,
				attachment: 1,
			},
			query: {size: 'md'},
		}))
		expect(window.URL.revokeObjectURL).not.toHaveBeenCalled()

		wrapper.unmount()
		mountedPreviews.length = 0

		expect(window.URL.revokeObjectURL).toHaveBeenCalledExactlyOnceWith('blob:md')
	})

	it.each(['text/html', 'image/svg+xml'])('shows a response of type %s as inert bytes', async type => {
		getBlobUrl.mockResolvedValue({data: new Blob(['content'], {type})})

		mountPreview()
		await flushPromises()

		expect(URL.createObjectURL).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({
			type: 'application/octet-stream',
			size: 7,
		}))
	})

	it('retries once after a while when the server is busy', async () => {
		vi.useFakeTimers()
		getBlobUrl.mockRejectedValueOnce(new ApiError({
			status: 503,
			detail: 'busy',
		})).mockResolvedValueOnce({data: Object.assign(new Blob(['bytes'], {type: 'image/png'}), {testUrl: 'blob:md'})})

		const wrapper = mountPreview()
		await vi.advanceTimersByTimeAsync(4900)
		expect(getBlobUrl).toHaveBeenCalledOnce()

		await vi.advanceTimersByTimeAsync(200)
		expect(getBlobUrl).toHaveBeenCalledTimes(2)
		expect(wrapper.find('img').attributes('src')).toBe('blob:md')
	})

	it('keeps the file icon when there is no preview', async () => {
		vi.useFakeTimers()
		getBlobUrl.mockRejectedValue(new ApiError({
			status: 404,
			detail: 'not previewable',
		}))

		const wrapper = mountPreview()
		await vi.advanceTimersByTimeAsync(10_000)

		expect(getBlobUrl).toHaveBeenCalledOnce()
		expect(wrapper.find('img').exists()).toBe(false)
	})

	it('hands every preview of the same attachment its own url over one request', async () => {
		getBlobUrl.mockResolvedValue({data: Object.assign(new Blob(['bytes'], {type: 'image/png'}), {testUrl: 'blob:md'})})

		mountPreview()
		mountPreview()
		await flushPromises()

		expect(getBlobUrl).toHaveBeenCalledTimes(1)
		expect(URL.createObjectURL).toHaveBeenCalledTimes(2)
	})
})
