import {test, expect} from '../../support/fixtures'
import {UserProjectFactory} from '../../factories/users_project'
import {TaskFactory} from '../../factories/task'
import {TaskRelationFactory} from '../../factories/task_relation'
import {UserFactory} from '../../factories/user'
import {ProjectFactory} from '../../factories/project'
import {ProjectViewFactory} from '../../factories/project_view'
import {createDefaultViews, createProjects} from './prepareProjects'
import {BucketFactory} from '../../factories/bucket'
import {createTasksWithPriorities, createTasksWithSearch} from '../../support/filterTestHelpers'

test.describe('Project View List', () => {
	test('Should be an empty project', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await page.goto('/projects/1')
		await expect(page).toHaveURL(/\/projects\/1\/1/)
		await expect(page.locator('.project-title')).toContainText('First Project')
		await expect(page.locator('.project-title-dropdown')).toBeVisible()
		await expect(page.locator('.has-text-centered.has-text-grey.is-italic').filter({hasText: 'This project is currently empty.'})).toBeVisible()
	})

	test('opens settings and the project description separately on mobile', async ({authenticatedPage: page}) => {
		await page.setViewportSize({
			width: 320,
			height: 640,
		})
		const title = 'A long project title that does not fit on a phone'
		const [project] = await ProjectFactory.create(1, {
			title,
			description: '<p>Project details</p>',
		})
		await createDefaultViews(project.id)
		await page.goto(`/projects/${project.id}/1`)

		const header = page.locator('.navbar')
		const trigger = header.getByRole('button', {name: title})
		await header.getByText(title, {exact: true}).click()
		await expect(trigger).toHaveAttribute('aria-expanded', 'true')
		await expect(header.getByRole('link', {name: /^Edit$/})).toBeVisible()
		await page.keyboard.press('Escape')
		await expect(trigger).toBeFocused()
		await expect(trigger).toHaveAttribute('aria-expanded', 'false')

		const info = header.getByRole('link', {name: 'Project description'})
		await expect(info).toBeInViewport({ratio: 1})
		await info.click()
		await expect(page.getByRole('dialog')).toContainText('Project details')
	})

	test('Should create a new task', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await BucketFactory.create(2, {
			project_view_id: 4,
		})

		const newTaskTitle = 'New task'

		await page.goto('/projects/1/1')
		await page.locator('.task-add textarea').fill(newTaskTitle)
		await page.locator('.task-add textarea').press('Enter')
		await expect(page.locator('.tasks')).toContainText(newTaskTitle)
	})

	test('Should create multiple tasks from multiline input and keep their order', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await BucketFactory.create(2, {
			project_view_id: 4,
		})

		const titles = ['first multi task', 'second multi task', 'third multi task', 'fourth multi task']

		await page.goto('/projects/1/1')
		await page.locator('.task-add textarea').fill(titles.join('\n'))
		await page.locator('.task-add textarea').press('Enter')

		await expect(page.locator('.tasks')).toContainText(titles[3])
		await expect(page.locator('.tasks .task .tasktext')).toContainText(titles)

		// The order must survive a reload, not only hold in memory
		await page.reload()
		await expect(page.locator('.tasks .task .tasktext')).toContainText(titles)
	})

	test('Should create subtasks from indented multiline input', async ({authenticatedPage: page}) => {
		await createProjects(1)
		await BucketFactory.create(2, {
			project_view_id: 4,
		})

		await page.goto('/projects/1/1')
		await page.locator('.task-add textarea').fill('Parent multi task\n  Sub multi task')
		await page.locator('.task-add textarea').press('Enter')

		await expect(page.locator('.tasks')).toContainText('Sub multi task')

		await page.reload()
		await expect(page.locator('ul.tasks > div > .single-task')).toBeVisible()
		await expect(page.locator('ul.tasks > div > .single-task').first()).toContainText('Parent multi task')
		await expect(page.locator('ul.tasks > div > .subtask-nested')).toBeVisible()
		await expect(page.locator('.subtask-nested')).toContainText('Sub multi task')
	})

	test('Should navigate to the task when the title is clicked', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const tasks = await TaskFactory.create(5, {
			id: '{increment}',
			project_id: 1,
		})
		await page.goto('/projects/1/1')

		await page.locator('.tasks .task .tasktext').filter({hasText: tasks[0].title}).first().click()

		await expect(page).toHaveURL(new RegExp(`/tasks/${tasks[0].id}`))
	})

	test('Should mark overdue tasks with an icon, not only by color', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const [overdue] = await TaskFactory.create(1, {
			id: 1,
			project_id: 1,
			due_date: new Date(Date.now() - 3 * 86_400_000).toISOString(),
		})
		const [future] = await TaskFactory.create(1, {
			id: 2,
			project_id: 1,
			due_date: new Date(Date.now() + 3 * 86_400_000).toISOString(),
		}, false)
		await page.goto('/projects/1/1')

		const overdueRow = page.locator('.tasks .task').filter({hasText: overdue.title})
		await expect(overdueRow.locator('.overdue-indicator svg')).toBeVisible()
		await expect(overdueRow.locator('.overdue-indicator')).toContainText('Overdue')
		await expect(page.locator('.tasks .task').filter({hasText: future.title}).locator('.overdue-indicator')).toHaveCount(0)
	})

	test('Should show the last change in the task glance tooltip', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const day = 86_400_000
		const created = new Date(Date.now() - 10 * day).toISOString()
		const [changed] = await TaskFactory.create(1, {
			id: 1,
			project_id: 1,
			created,
			updated: new Date(Date.now() - 2 * day).toISOString(),
		})
		const [unchanged] = await TaskFactory.create(1, {
			id: 2,
			project_id: 1,
			created,
			updated: created,
		}, false)
		await page.goto('/projects/1/1')

		await page.locator('.tasks .task .task-link').filter({hasText: changed.title}).hover()
		const changedTooltip = page.locator('.task-glance-tooltip').filter({hasText: changed.title})
		await expect(changedTooltip.locator('.task-glance-updated')).toContainText('2 days ago')

		await page.locator('.tasks .task .task-link').filter({hasText: unchanged.title}).hover()
		const unchangedTooltip = page.locator('.task-glance-tooltip').filter({hasText: unchanged.title})
		await expect(unchangedTooltip.locator('.task-glance-created')).toBeVisible()
		await expect(unchangedTooltip.locator('.task-glance-updated')).toHaveCount(0)
	})

	test('Should not see any elements for a project which is shared read only', async ({authenticatedPage: page}) => {
		await UserFactory.create(2)
		await UserProjectFactory.create(1, {
			project_id: 2,
			user_id: 1,
			permission: 0,
		})
		const projects = await ProjectFactory.create(2, {
			owner_id: '{increment}',
		})
		await createDefaultViews(projects[1].id)
		await TaskFactory.create(1, {
			project_id: projects[1].id,
		})
		await page.goto(`/projects/${projects[1].id}/`)

		await expect(page.locator('.project-title')).toHaveText(projects[1].title)
		await expect(page.locator('.project-title-wrapper').getByRole('button')).toHaveCount(0)
		await expect(page.locator('input.input[placeholder="Add a task…"]')).not.toBeVisible()

		await page.locator('.tasks .single-task')
			.first()
			.click({modifiers: ['ControlOrMeta'], position: {x: 500, y: 10}})
		await expect(page.getByRole('region', {name: 'Edit selected tasks'})).toHaveCount(0)
	})

	test('Should not allow changes in an archived project', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1, {
			is_archived: true,
		})
		await createDefaultViews(1)
		await TaskFactory.create(1, {
			project_id: 1,
		})
		await page.goto('/projects/1/1')

		const row = page.locator('.tasks .single-task')
		await expect(row).toHaveCount(1)
		await expect(row.getByRole('checkbox')).toBeDisabled()
		await row.click({modifiers: ['ControlOrMeta'], position: {x: 500, y: 10}})
		await expect(page.getByRole('region', {name: 'Edit selected tasks'})).toHaveCount(0)
	})

	test('Should only show the color of a project in the navigation and not in the list view', async ({authenticatedPage: page}) => {
		const projects = await ProjectFactory.create(1, {
			id: 1,
			hex_color: '00db60',
		})
		await TaskFactory.create(10, {
			project_id: projects[0].id,
		})
		await page.goto(`/projects/${projects[0].id}/1`)

		await expect(page.locator('.menu-list li .list-menu-link .color-bubble')).toHaveCSS('background-color', 'rgb(0, 219, 96)')
		await expect(page.locator('.tasks .color-bubble')).not.toBeVisible()
	})

	test('Should paginate for > 50 tasks', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const tasks = await TaskFactory.create(100, {
			id: '{increment}',
			title: i => `task${i}`,
			project_id: 1,
		})
		await page.goto('/projects/1/1')

		await expect(page.locator('.tasks')).toContainText(tasks[20].title)
		await expect(page.locator('.tasks')).not.toContainText(tasks[99].title)

		await page.locator('.card-content .pagination .pagination-link').filter({hasText: '2'}).click()

		await expect(page).toHaveURL(/\?page=2/)
		await expect(page.locator('.tasks')).toContainText(tasks[99].title)
		await expect(page.locator('.tasks')).not.toContainText(tasks[20].title)
	})

	test('Should not navigate to a negative page when clicking previous on the first page', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const tasks = await TaskFactory.create(100, {
			id: '{increment}',
			title: i => `task${i}`,
			project_id: 1,
		})
		await page.goto('/projects/1/1?page=1')

		await expect(page.locator('.tasks')).toContainText(tasks[20].title)

		const previous = page.locator('.card-content .pagination .pagination-previous')
		await expect(previous).toHaveAttribute('aria-disabled', 'true')
		await previous.click({force: true})

		await expect(page).not.toHaveURL(/\?page=0/)
		await expect(page.locator('.tasks')).toContainText(tasks[20].title)
		await expect(page.locator('.global-notification .error')).not.toBeVisible()
	})

	test('Should show cross-project subtasks in their own project List view', async ({authenticatedPage: page}) => {
		const projects = await createProjects(2)

		await TaskFactory.create(1, {
			id: 1,
			title: 'Parent Task in Project A',
			project_id: projects[0].id,
		}, false)
		await TaskFactory.create(1, {
			id: 2,
			title: 'Subtask in Project B',
			project_id: projects[1].id,
		}, false)

		// Make task 2 a subtask of task 1
		await TaskRelationFactory.create(1, {
			id: 1,
			task_id: 2,
			other_task_id: 1,
			relation_kind: 'subtask',
		}, false)
		await TaskRelationFactory.create(1, {
			id: 2,
			task_id: 1,
			other_task_id: 2,
			relation_kind: 'parenttask',
		}, false)

		await page.goto(`/projects/${projects[1].id}/${projects[1].views[0].id}`)

		await expect(page.locator('.tasks')).toContainText('Subtask in Project B')
	})

	test('Should show same-project subtasks under their parent', async ({authenticatedPage: page}) => {
		const projects = await createProjects(1)

		await TaskFactory.create(1, {
			id: 1,
			title: 'Parent Task',
			project_id: projects[0].id,
		}, false)
		await TaskFactory.create(1, {
			id: 2,
			title: 'Subtask Same Project',
			project_id: projects[0].id,
		}, false)

		// Make task 2 a subtask of task 1
		await TaskRelationFactory.create(1, {
			id: 1,
			task_id: 2,
			other_task_id: 1,
			relation_kind: 'subtask',
		}, false)
		await TaskRelationFactory.create(1, {
			id: 2,
			task_id: 1,
			other_task_id: 2,
			relation_kind: 'parenttask',
		}, false)

		await page.goto(`/projects/${projects[0].id}/${projects[0].views[0].id}`)

		await expect(page.locator('.tasks')).toContainText('Parent Task')
		await expect(page.locator('.tasks')).toContainText('Subtask Same Project')

		await expect(page.locator('ul.tasks > div > .single-task')).toBeVisible()
		await expect(page.locator('ul.tasks > div > .subtask-nested')).toBeVisible()
	})

	test('Should respect filter query parameter from URL', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const {highPriorityTasks, lowPriorityTasks} = await createTasksWithPriorities()

		await page.goto('/projects/1/1?filter=priority%20>=%204')

		await expect(page).toHaveURL(/filter=priority/)

		// Wait for tasks to load and verify high priority tasks are visible
		await expect(page.locator('.tasks')).toContainText(highPriorityTasks[0].title, {timeout: 10000})
		await expect(page.locator('.tasks')).toContainText(highPriorityTasks[1].title)

		// Verify low priority tasks are NOT visible
		await expect(page.locator('.tasks')).not.toContainText(lowPriorityTasks[0].title)
		await expect(page.locator('.tasks')).not.toContainText(lowPriorityTasks[1].title)
	})

	test('Should respect search query parameter from URL', async ({authenticatedPage: page}) => {
		await createProjects(1)
		const {searchableTask} = await createTasksWithSearch()

		await page.goto('/projects/1/1?s=meeting')

		await expect(page).toHaveURL(/s=meeting/)

		// Wait for tasks to load and verify searchable task is visible
		await expect(page.locator('.tasks')).toContainText(searchableTask.title, {timeout: 10000})

		// Only one task should be visible (the searchable one)
		await expect(page.locator('.tasks .task')).toHaveCount(1)
	})

	test('Should search in a view with a filter when the term contains a filter operator', async ({authenticatedPage: page}) => {
		await ProjectFactory.create(1, {title: 'First Project'})
		await ProjectViewFactory.create(1, {
			id: 1,
			project_id: 1,
			view_kind: 0,
			filter: JSON.stringify({filter: 'done = false'}),
		})
		// "meeting" contains the "in" operator
		const {searchableTask} = await createTasksWithSearch()

		await page.goto('/projects/1/1')
		await expect(page.locator('.tasks')).toContainText('Regular task 1')

		await page.locator('.filter-container button').filter({hasText: 'Filters'}).click()
		await page.getByRole('tab', {name: 'Advanced', exact: true}).click()
		await page.locator('.filter-popup .filter-input .ProseMirror').fill('meeting')
		await page.locator('.filter-popup button').filter({hasText: 'Show results'}).click()

		await expect(page).toHaveURL(/s=meeting/)
		await expect(page.locator('.tasks .task')).toHaveCount(1)
		await expect(page.locator('.tasks')).toContainText(searchableTask.title)
	})
})
