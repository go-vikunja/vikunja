import type {Task} from '@/client/generated'
import type {TaskCompletion} from '@/composables/useTaskCompletion'
import {playPopSound} from '@/helpers/playPop'
import {i18n} from '@/i18n'
import {success} from '@/message'

export function notifyTaskCompletion({updated, done, undo}: TaskCompletion, onUpdated?: (task: Task) => void) {
	if (done) playPopSound()
	onUpdated?.(updated)
	success({message: i18n.global.t(done ? 'task.doneSuccess' : 'task.undoneSuccess')}, [{
		title: i18n.global.t('task.undo'),
		callback: async () => {
			const restored = await undo()
			if (restored) onUpdated?.(restored)
		},
	}])
}
