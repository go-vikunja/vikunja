import {mount} from '@vue/test-utils'
import {h} from 'vue'
import {expect, it} from 'vitest'

import {draggableFor} from './Draggable'

it('detaches the native dragend listener when a list unmounts mid-drag', () => {
	const wrapper = mount(draggableFor<{id: number}>(), {
		attachTo: document.body,
		props: {
			list: [{id: 1}],
			itemKey: 'id',
		},
		slots: {item: () => h('div', 'Task')},
	})
	// happy-dom has no native drag support.
	const vm = wrapper.vm as unknown as {_sortable: {nativeDraggable: boolean}}
	vm._sortable.nativeDraggable = true
	const item = wrapper.element.firstElementChild as HTMLElement
	item.dispatchEvent(new PointerEvent('pointerdown', {
		bubbles: true,
		cancelable: true,
	}))
	expect(item.draggable).toBe(true)
	wrapper.unmount()
	expect(() => item.dispatchEvent(new Event('dragend'))).not.toThrow()
})
