import {readFile} from 'node:fs/promises'
import {type APIRequestContext} from '@playwright/test'
import {test, expect} from '../../support/fixtures'
import {apiV1Url, apiRootUrl} from '../../support/apiUrl'

const base = apiRootUrl(apiV1Url()) + '/api/v2'
const dayMs = 86_400_000

test.use({locale: 'zh-CN'})

async function create<T>(api: APIRequestContext, token: string, path: string, data: object): Promise<T> {
	const response = await api.post(base + path, {headers: {Authorization: 'Bearer ' + token}, data})
	expect(response.ok(), await response.text()).toBeTruthy()
	return response.json()
}

test('shows project risk, edits task priority in preview, and keeps report filters on reload', async ({
	authenticatedPage: page, apiContext, userToken, currentUser,
}) => {
	const project = await create<{id: number, views: {id: number, view_kind: number}[]}>(apiContext, userToken, '/projects', {
		title: 'Workflow risk project', identifier: 'FLOWRISK',
	})
	await create(apiContext, userToken, '/projects', {title: 'Workflow quiet project', identifier: 'FLOWQUIET'})
	const task = await create<{id: number}>(apiContext, userToken, '/projects/' + project.id + '/tasks', {
		title: 'Workflow overdue task', due_date: new Date(Date.now() - dayMs).toISOString(), priority: 1,
	})
	const workDay = new Date().toLocaleDateString('en-CA')
	await create(apiContext, userToken, '/worklogs', {
		project_id: project.id, task_id: task.id, work_date: workDay + 'T00:00:00Z', minutes: 45,
	})

	await page.goto('/projects')
	await page.getByRole('searchbox', {name: '搜索当前项目列表'}).fill('flowrisk')
	const card = page.locator('.project-card').filter({hasText: 'Workflow risk project'})
	await expect(card).toContainText('逾期 1')
	await expect(page.locator('.project-card').filter({hasText: 'Workflow quiet project'})).toHaveCount(0)
	await page.getByRole('searchbox', {name: '搜索当前项目列表'}).clear()
	await page.getByRole('button', {name: '只看风险项目'}).click()
	await expect(page.locator('.project-card').filter({hasText: 'Workflow quiet project'})).toHaveCount(0)
	await expect(card).toBeVisible()

	await page.goto('/projects/' + project.id)
	const preview = page.getByRole('button', {name: '预览任务：Workflow overdue task'})
	await preview.click()
	const dialog = page.getByRole('dialog', {name: '任务预览：Workflow overdue task'})
	await dialog.locator('select').selectOption('3')
	await dialog.getByRole('button', {name: '保存日期和优先级'}).click()
	await expect(dialog.getByRole('status')).toContainText('已保存')
	const saved = await apiContext.get(base + '/tasks/' + task.id, {headers: {Authorization: 'Bearer ' + userToken}})
	expect(await saved.json()).toMatchObject({priority: 3})
	await dialog.getByRole('button', {name: '关闭预览'}).click()
	await expect(preview).toBeFocused()

	await page.goto('/daily-worklogs?project_id=' + project.id + '&task_id=' + task.id)
	await page.getByRole('button', {name: '本周', exact: true}).click()
	await page.locator('#daily-report-user').selectOption(String(currentUser.id))
	await expect(page).toHaveURL(/user_id=\d+/)
	await expect(page).toHaveURL(/from_date=\d{4}-\d{2}-\d{2}/)
	await page.reload()
	await expect(page.locator('#daily-report-user')).toHaveValue(String(currentUser.id))
	await expect(page.getByText('导出范围：', {exact: false})).toContainText('Workflow risk project')
	await expect(page.getByRole('button', {name: '清除任务筛选 #' + task.id})).toBeVisible()
	await page.getByRole('button', {name: '复制筛选链接'}).click()
	const copied = new URL(await page.evaluate(() => navigator.clipboard.readText()))
	expect(copied.searchParams.get('user_id')).toBe(String(currentUser.id))
	expect(copied.searchParams.get('task_id')).toBe(String(task.id))
	for (const [section, label, prefix, endpoint] of [
		['.report-exports', '导出工时表（Excel）', '人员工时记录表-', '/export-xlsx'],
		['.report-actions', '导出工时表（Excel）', '人员工时记录表-', '/export-xlsx'],
		['.report-exports', '导出周报（Excel）', '工时周报-', '/export-weekly'],
	]) {
		const request = page.waitForRequest(r => new URL(r.url()).pathname.endsWith(endpoint))
		const pending = page.waitForEvent('download')
		await page.locator(section).getByRole('button', {name: label, exact: true}).click()
		const exported = new URL((await request).url())
		for (const key of ['project_id', 'task_id', 'user_id', 'from_date', 'to_date']) {
			expect(exported.searchParams.get(key)).toBe(copied.searchParams.get(key))
		}
		const download = await pending
		expect(download.suggestedFilename().startsWith(prefix)).toBeTruthy()
		expect(download.suggestedFilename().endsWith('.xlsx')).toBeTruthy()
		expect((await readFile(await download.path())).subarray(0, 4)).toEqual(Buffer.from([0x50, 0x4b, 0x03, 0x04]))
	}
})

test('opens the personal weekly timesheet and sets, displays, and clears a project budget', async ({
	authenticatedPage: page, apiContext, userToken, currentUser,
}) => {
	const language = await apiContext.patch(base + '/user/settings/general', {
		headers: {Authorization: 'Bearer ' + userToken},
		data: {language: 'zh-CN'},
	})
	expect(language.ok(), await language.text()).toBeTruthy()
	const project = await create<{id: number}>(apiContext, userToken, '/projects', {title: 'Budget workflow project'})
	const task = await create<{id: number}>(apiContext, userToken, '/projects/' + project.id + '/tasks', {title: 'Budget workflow task'})
	const today = new Date()
	const date = today.toLocaleDateString('en-CA')
	await create(apiContext, userToken, '/worklogs', {
		project_id: project.id, task_id: task.id, work_date: date + 'T00:00:00Z', minutes: 45,
	})

	await page.goto('/daily-worklogs?project_id=' + project.id)
	await page.getByRole('button', {name: '我的本周工时', exact: true}).click()
	await expect(page).toHaveURL(/user_id=\d+/)
	const selected = new URL(page.url())
	expect(selected.searchParams.get('user_id')).toBe(String(currentUser.id))
	expect(selected.searchParams.has('project_id')).toBe(false)
	await page.reload()
	await expect(page.getByRole('button', {name: '我的本周工时', exact: true})).toHaveAttribute('aria-pressed', 'true')
	const day = page.getByRole('row').filter({has: page.getByRole('rowheader', {name: date, exact: true})})
	await expect(day).toContainText('0.75 小时')
	if (today.getDay() !== 1) await expect(page.getByRole('cell', {name: '无记录', exact: true}).first()).toBeVisible()
	await expect(page.getByText('未填工作说明', {exact: true})).toBeVisible()
	await page.getByRole('link', {name: '回任务补说明'}).click()
	await expect(page).toHaveURL(new RegExp('/tasks/' + task.id + '#task-daily-worklogs$'))
	await expect(page.locator('#task-daily-worklogs')).toBeFocused()

	await page.goto('/projects/' + project.id + '/info')
	const budget = page.getByRole('region', {name: '项目工时预算'})
	await expect(budget.getByText('未设置', {exact: true})).toBeVisible()
	await expect(budget.getByText('0.75 小时', {exact: true})).toBeVisible()
	const hours = budget.getByRole('spinbutton', {name: '预算（小时）'})
	const save = budget.getByRole('button', {name: '保存工时预算'})
	await hours.fill('0.5')
	await save.click()
	await expect(budget.getByRole('status')).toContainText('工时预算已保存')
	await expect(budget.getByText('超支工时', {exact: true})).toBeVisible()
	await expect(budget.getByText('0.25 小时', {exact: true})).toBeVisible()
	await hours.fill('2')
	await save.click()
	await expect(budget.getByText('剩余工时', {exact: true})).toBeVisible()
	await expect(budget.getByText('1.25 小时', {exact: true})).toBeVisible()
	await page.reload()
	await expect(hours).toHaveValue('2')
	await hours.clear()
	await save.click()
	await expect(budget.getByText('未设置', {exact: true})).toBeVisible()
	await expect(budget.getByText('0.75 小时', {exact: true})).toBeVisible()

	const headers = {Authorization: 'Bearer ' + userToken}
	const projectRead = await apiContext.get(base + '/projects/' + project.id, {headers})
	expect(projectRead.ok()).toBeTruthy()
	const {views} = await projectRead.json() as {views: {id: number, view_kind: string, default_bucket_id: number}[]}
	const kanban = views.find(view => view.view_kind === 'kanban')!
	const bucketPath = '/projects/' + project.id + '/views/' + kanban.id + '/buckets'
	await create(apiContext, userToken, bucketPath, {title: 'Doing'})
	await page.goto('/projects/' + project.id + '/' + kanban.id)
	const board = page.locator('.bucket')
	for (const title of ['待办', '进行中', '已完成', 'Doing']) {
		await expect(board.getByRole('heading', {name: title, exact: true})).toBeVisible()
	}
	await expect(page.getByText('添加一列', {exact: true})).toBeVisible()
	const todo = board.getByRole('heading', {name: '待办', exact: true})
	await todo.click()
	await todo.press('Tab')
	const response = await apiContext.get(base + bucketPath, {headers})
	expect(response.ok()).toBeTruthy()
	const savedBuckets = (await response.json()).items as {id: number, title: string}[]
	expect(savedBuckets.find(bucket => bucket.id === kanban.default_bucket_id)?.title).toBe('To-Do')
})
