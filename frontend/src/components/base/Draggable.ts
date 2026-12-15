import draggable from 'zhyswan-vuedraggable'
import type {VNode} from 'vue'

type DraggableInstance = InstanceType<typeof draggable>

type SortableListener = EventListenerObject & {constructor: {dragged: HTMLElement | null}}

const draggableWithCleanup = {
	...draggable,
	mixins: [{
		beforeUnmount(this: {_sortable?: SortableListener}) {
			// Sortable.destroy() skips dragend cleanup when called without a drop event.
			const sortable = this._sortable
			sortable?.constructor.dragged?.removeEventListener('dragend', sortable)
		},
	}],
} as typeof draggable

// Upstream omits slot declarations and the item type.
export function draggableFor<T>() {
	return draggableWithCleanup as {
		new(): Omit<DraggableInstance, '$props' | '$slots'> & {
			$props: Omit<DraggableInstance['$props'], 'list' | 'modelValue'> & {
				list?: T[],
				modelValue?: T[],
				'onUpdate:modelValue'?: (value: T[]) => void,
			},
			$slots: {
				item: (props: {element: T, index: number}) => VNode[],
				header?: () => VNode[],
				footer?: () => VNode[],
			},
		},
	}
}
