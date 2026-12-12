import {test, expect} from '../../support/fixtures'
import {BucketFactory} from '../../factories/bucket'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {TaskAssigneeFactory} from '../../factories/task_assignee'
import {TaskBucketFactory} from '../../factories/task_buckets'
import {TaskFactory} from '../../factories/task'
import {UserFactory} from '../../factories/user'
import {UserProjectFactory} from '../../factories/users_project'

test('shows complete names for selected assignees and task creators', async ({authenticatedPage: page}) => {
	const names = ['王晓明', '王晓月', '王欣怡', '王子涵', '王志远', '王若楠']
	const creator = '李晓华'
	const users = await UserFactory.create(names.length + 1, {
		id: (i: number) => 100 + i,
		name: (i: number) => [...names, creator][i - 1],
		employee_number: (i: number) => i === 1 ? '00012' : null,
	}, false)
	const [project] = await ProjectFactory.create(1)
	const [kanban, table, list] = await ProjectViewFactory.create(3, {
		project_id: project.id,
		view_kind: (i: number) => i === 1 ? 3 : i === 2 ? 2 : 0,
		bucket_configuration_mode: (i: number) => i === 1 ? 1 : 0,
	})
	const [bucket] = await BucketFactory.create(1, {project_view_id: kanban.id})
	const [task] = await TaskFactory.create(1, {
		project_id: project.id,
		created_by_id: users.at(-1)!.id,
	})
	await TaskBucketFactory.create(1, {task_id: task.id, bucket_id: bucket.id, project_view_id: kanban.id})
	await UserProjectFactory.create(users.length, {project_id: project.id, user_id: (i: number) => users[i - 1].id})
	await TaskAssigneeFactory.create(names.length, {task_id: task.id, user_id: (i: number) => users[i - 1].id})

	await page.goto('/tasks/' + task.id)
	const editor = page.locator('.task-view .column.assignees .multiselect')
	const selected = editor.locator('.assignees-list')
	for (const name of names) {
		await expect(selected.getByText(name, {exact: true})).toBeVisible()
	}
	const nameTag = selected.locator('.user-name-tag').getByText(names[0], {exact: true})
	await expect(nameTag).toHaveText(names[0])
	await nameTag.hover()
	await expect(page.locator('.v-popper__popper--shown .v-popper__inner')).toContainText('Employee number: 00012')
	await selected.getByText(names[1], {exact: true}).hover()
	await expect(page.locator('.v-popper__popper--shown .v-popper__inner')).toHaveText(names[1])

	await page.setViewportSize({width: 390, height: 844})
	// Measure all elements in one frame so the responsive sidebar transition
	// cannot change the page scroll offset between measurements.
	await expect.poll(() => editor.evaluate(element => {
		const chips = Array.from(element.querySelectorAll('.assignee'), chip => chip.getBoundingClientRect())
		const search = element.querySelector('[role="combobox"]')!.getBoundingClientRect()
		const rows = new Set(chips.map(chip => Math.round(chip.top)))
		return rows.size > 1 && search.top >= Math.max(...chips.map(chip => chip.bottom))
	})).toBe(true)
	await expect(page.locator('.username-dropdown-trigger .username')).toBeVisible()

	await page.setViewportSize({width: 1280, height: 800})
	await page.goto('/projects/' + project.id + '/' + kanban.id)
	const card = page.locator('.kanban-card__assignees')
	for (const name of names) {
		await expect(card.getByText(name, {exact: true})).toBeVisible()
	}

	await page.goto('/projects/' + project.id + '/' + list.id)
	const listTags = page.locator('.task-assignees .user-name-tag')
	await expect(listTags.getByText(names[0], {exact: true})).toBeVisible()
	await listTags.getByText(names[0], {exact: true}).hover()
	await expect(page.locator('.v-popper__popper--shown .v-popper__inner')).toContainText('Employee number: 00012')

	await page.goto('/projects/' + project.id + '/' + table.id)
	await page.getByRole('button', {name: 'Columns', exact: true}).click()
	await page.getByText('Created By', {exact: true}).click()
	const row = page.getByRole('row').filter({hasText: task.title})
	await expect(row.getByText(creator, {exact: true})).toBeVisible()

	await page.goto('/tasks/' + task.id)
	await selected.getByRole('button', {name: 'Remove 王晓明 as assignee'}).click()
	await expect(selected.getByText('王晓明', {exact: true})).toHaveCount(0)
	await expect(selected.getByText('王晓月', {exact: true})).toBeVisible()
})
