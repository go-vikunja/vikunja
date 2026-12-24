import {TaskFactory} from '../factories/task'
import {TaskBucketFactory} from '../factories/task_buckets'

async function createTasks(attributes: {title: string, priority?: number}[], buckets?: {id: number, project_view_id: number}[]) {
	const tasks = []
	for (const [i, task] of attributes.entries()) {
		tasks.push((await TaskFactory.create(1, {
			id: i + 1,
			project_id: 1,
			...task,
		}, false))[0])
	}

	// Kanban only shows tasks which are in a bucket
	if (buckets && buckets.length > 0) {
		for (const task of tasks) {
			await TaskBucketFactory.create(1, {
				task_id: task.id,
				bucket_id: buckets[0].id,
				project_view_id: buckets[0].project_view_id,
			}, false)
		}
	}

	return tasks
}

export async function createTasksWithPriorities(buckets?: any[]) {
	const tasks = await createTasks([
		{title: 'High Priority Task 1', priority: 4},
		{title: 'High Priority Task 2', priority: 4},
		{title: 'Low Priority Task 1', priority: 1},
		{title: 'Low Priority Task 2', priority: 1},
	], buckets)

	return {
		highPriorityTasks: tasks.slice(0, 2),
		lowPriorityTasks: tasks.slice(2),
	}
}

export async function createTasksWithSearch(buckets?: any[]) {
	const tasks = await createTasks([
		{title: 'Regular task 1'},
		{title: 'Regular task 2'},
		{title: 'Regular task 3'},
		{title: 'Meeting notes for project'},
	], buckets)

	return {searchableTask: tasks[3]}
}
