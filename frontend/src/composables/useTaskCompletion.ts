import {useQueryClient} from '@tanstack/vue-query'
import {klona} from 'klona/lite'
import {useI18n} from 'vue-i18n'
import type {Task} from '@/client/generated'
import {useUpdateTaskMutation} from '@/client/queries/taskMutations'
import {taskQuery} from '@/client/queries/tasks'
import {
	assertClientRequestContext,
	captureClientRequestContext,
	isClientRequestContextCurrent,
} from '@/client/requestContext'
import {playPopSound} from '@/helpers/playPop'
import {isRecurringTask} from '@/helpers/task'
import {success} from '@/message'

type CompletionOptions = {
	optimistic?: boolean
	animationMs?: number
	related?: boolean
	onUpdated?: (task: Task) => void
}

type CompletionPatch = Pick<Task, 'start_date' | 'end_date' | 'due_date' | 'reminders' | 'description'> & {
	id: number
	done: boolean
}

export function useTaskCompletion({optimistic, animationMs, related, onUpdated}: CompletionOptions = {}) {
	const {t} = useI18n({useScope: 'global'})
	const client = useQueryClient()
	const update = useUpdateTaskMutation(optimistic)
	const pending = new Set<number>()

	async function save(id: number, write: () => Promise<Task>) {
		if (pending.has(id)) return
		pending.add(id)
		try {
			return await write()
		} catch {
			// Queries and mutations report their own errors.
		} finally {
			pending.delete(id)
		}
	}

	async function setDone(task: Task, done: boolean) {
		const {id} = task
		if (!id) return
		const context = captureClientRequestContext()
		const undo: CompletionPatch = {
			id,
			done: !done,
		}

		const updated = await save(id, async () => {
			// Toggling a reopened task would complete its next occurrence.
			if (done && isRecurringTask(task)) {
				// Nested relations omit reminders.
				const previous = related ? await client.fetchQuery(taskQuery(id)) : task
				assertClientRequestContext(context)
				undo.start_date = previous.start_date
				undo.end_date = previous.end_date
				undo.due_date = previous.due_date
				undo.reminders = klona(previous.reminders)
				undo.description = previous.description
			}

			const [result] = await Promise.all([
				update.mutateAsync({id, done}),
				done && animationMs && new Promise(resolve => setTimeout(resolve, animationMs)),
			])
			return result
		})
		if (!updated || !isClientRequestContextCurrent(context)) return

		// Only restore the description when completion reset a checklist.
		if (undo.description === updated.description) delete undo.description
		if (done) playPopSound()
		onUpdated?.(updated)
		success({message: t(done ? 'task.doneSuccess' : 'task.undoneSuccess')}, [{
			title: t('task.undo'),
			callback: async () => {
				if (!isClientRequestContextCurrent(context)) return
				const restored = await save(id, () => update.mutateAsync(undo))
				if (restored) onUpdated?.(restored)
			},
		}])
		return updated
	}

	return {
		setDone,
		isPending: update.isPending,
	}
}
