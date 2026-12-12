import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {TaskAssigneeFactory} from '../../factories/task_assignee'
import {TaskFactory} from '../../factories/task'
import {createDefaultViews} from '../project/prepareProjects'
import {apiRootUrl, apiV1Url} from '../../support/apiUrl'

test('pins urgent tasks without changing due-date order or date filters', async ({authenticatedPage: page, apiContext, userToken}) => {
	const api = apiRootUrl(apiV1Url()) + '/api/v2'
	const settings = await apiContext.patch(api + '/user/settings/general', {
		headers: {Authorization: 'Bearer ' + userToken},
		data: {language: 'zh-CN'},
	})
	expect(settings.ok(), await settings.text()).toBeTruthy()

	const [project] = await ProjectFactory.create(1)
	await createDefaultViews(project.id)
	const regular = Array.from({length: 51}, (_, i) => ({
		title: '常规任务 ' + (i + 1), due_date: '2030-02-02T00:00:00Z', priority: i === 0 ? 3 : 0,
	}))
	const cases = [
		...regular,
		{title: '后到期的紧急任务', due_date: '2030-02-10T00:00:00Z', priority: 4},
		{title: '先到期的紧急任务', due_date: '2030-02-08T00:00:00Z', priority: 4},
		{title: '同日立即处理的任务', due_date: '2030-02-10T00:00:00Z', priority: 5},
		{title: '区间前的紧急任务', due_date: '2030-01-28T00:00:00Z', priority: 4},
		{title: '无日期的紧急任务', due_date: null, priority: 4},
		{title: '已完成的紧急任务', due_date: '2030-02-09T00:00:00Z', priority: 4, done: true},
		{title: '区间后的紧急任务', due_date: '2030-03-09T00:00:00Z', priority: 4},
	]
	const tasks = await TaskFactory.create(cases.length, {
		project_id: project.id,
		title: (i: number) => cases[i - 1].title,
		due_date: (i: number) => cases[i - 1].due_date,
		priority: (i: number) => cases[i - 1].priority,
		done: (i: number) => Boolean('done' in cases[i - 1]),
	})

	await page.goto('/tasks/by/upcoming?from=2030-02-01&to=2030-03-01')
	const overview = page.getByTestId('showTasks')
	const urgent = overview.getByRole('list', {name: '紧急任务 3'})
	await expect(urgent.locator('.task-link')).toHaveText([
		'先到期的紧急任务', '同日立即处理的任务', '后到期的紧急任务',
	])
	await expect(overview.locator('.task-link').first()).toHaveText('先到期的紧急任务')
	// Equal due dates keep the original ID-descending tiebreaker.
	await expect(overview.locator('.task-link').nth(3)).toHaveText('常规任务 51')
	await expect(overview.locator('.task-link').nth(4)).toHaveText('常规任务 50')
	await expect(urgent.locator('.urgent-priority')).toHaveText(['紧急', '现在立刻', '紧急'])
	await expect(urgent.locator('.task-link').first()).toHaveCSS('font-weight', '700')
	await expect(overview.getByText('已完成的紧急任务', {exact: true})).toHaveCount(0)
	await expect(overview.getByText('区间后的紧急任务', {exact: true})).toHaveCount(0)
	await expect(overview.getByText('区间前的紧急任务', {exact: true})).toHaveCount(0)
	await expect(overview.getByText('无日期的紧急任务', {exact: true})).toHaveCount(0)

	await page.setViewportSize({width: 390, height: 844})
	await expect(urgent.locator('.urgent-priority').first()).toBeVisible()
	await expect.poll(() => urgent.evaluate(list => {
		const bounds = list.getBoundingClientRect()
		return bounds.left >= 0 && bounds.right <= document.documentElement.clientWidth + 1
	})).toBe(true)
	await page.setViewportSize({width: 1280, height: 800})

	await overview.getByText('显示过期任务', {exact: true}).click()
	await expect(overview.getByRole('list', {name: '紧急任务 4'}).locator('.task-link').first()).toHaveText('区间前的紧急任务')
	await overview.getByText('显示没有日期的任务', {exact: true}).click()
	await expect(overview.getByRole('list', {name: '紧急任务 5'}).getByText('无日期的紧急任务', {exact: true})).toBeVisible()
	await expect(overview.getByText('区间后的紧急任务', {exact: true})).toHaveCount(0)

	await page.goto('/tasks/by/upcoming?from=2030-04-01&to=2030-05-01')
	await expect(overview.getByText('没有待办事项 —— 祝你一天好心情！')).toBeVisible()
	await expect(overview.getByRole('heading', {name: '紧急任务'})).toHaveCount(0)

	// The home overview stays restricted to tasks assigned to the current user.
	await TaskAssigneeFactory.create(1, {task_id: tasks[regular.length].id, user_id: 1})
	await page.goto('/')
	await expect(overview.getByRole('list', {name: '紧急任务 1'}).locator('.task-link')).toHaveText(['后到期的紧急任务'])
	await expect(overview.getByText('先到期的紧急任务', {exact: true})).toHaveCount(0)
})
