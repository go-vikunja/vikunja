import {readFile} from 'node:fs/promises'
import {test, expect} from '../../support/fixtures'
import {apiRootUrl, apiV1Url} from '../../support/apiUrl'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'

test.use({timezoneId: 'Asia/Shanghai'})

test('downloads the last seven days or manual dates with the same project, task and person filters', async ({
	authenticatedPage: page, apiContext, currentUser, userToken,
}) => {
	const [project] = await ProjectFactory.create(1)
	const [task] = await TaskFactory.create(1, {project_id: project.id})
	const api = apiRootUrl(apiV1Url()) + '/api/v2'
	const [from, to] = await page.evaluate(() => {
		const now = new Date()
		const first = new Date(now)
		first.setDate(first.getDate() - 6)
		return [first.toLocaleDateString('en-CA'), now.toLocaleDateString('en-CA')]
	})
	const manual = '2026-10-19'
	for (const day of new Set([from, to, manual])) {
		const response = await apiContext.post(api + '/worklogs', {
			headers: {Authorization: 'Bearer ' + userToken},
			data: {project_id: project.id, task_id: task.id, work_date: day + 'T00:00:00Z', minutes: 60, comment: '周报测试记录'},
		})
		expect(response.status(), await response.text()).toBe(201)
	}
	await page.goto('/daily-worklogs?' + new URLSearchParams({
		project_id: String(project.id),
		task_id: String(task.id),
		user_id: String(currentUser.id),
		from_date: manual,
		to_date: manual,
	}))

	const openButton = page.getByRole('button', {name: '导出周报（Excel）', exact: true})
	const dialog = page.getByRole('dialog', {name: '导出工时周报'})
	const start = dialog.getByLabel('开始日期')
	const end = dialog.getByLabel('结束日期')
	const downloadButton = dialog.getByRole('button', {name: '下载周报（Excel）'})
	const downloadRange = async (startDate: string, endDate: string) => {
		const [response, download] = await Promise.all([
			page.waitForResponse(r => r.url().includes('/api/v2/worklogs/export-weekly')),
			page.waitForEvent('download'),
			downloadButton.click(),
		])
		expect(response.ok()).toBeTruthy()
		const query = new URL(response.url()).searchParams
		expect(query.get('project_id')).toBe(String(project.id))
		expect(query.get('task_id')).toBe(String(task.id))
		expect(query.get('user_id')).toBe(String(currentUser.id))
		expect(query.get('from_date')).toBe(startDate)
		expect(query.get('to_date')).toBe(endDate)
		expect(download.suggestedFilename()).toBe('工时周报-' + startDate + '-' + endDate + '.xlsx')
		const path = await download.path()
		expect((await readFile(path!)).subarray(0, 4)).toEqual(Buffer.from([80, 75, 3, 4]))
		await expect(dialog).toBeHidden()
	}

	await openButton.click()
	await expect(start).toHaveValue(from)
	await expect(end).toHaveValue(to)
	await downloadRange(from, to)

	await openButton.click()
	await start.fill(manual)
	await end.fill('2026-10-18')
	await expect(downloadButton).toBeDisabled()
	await end.fill(manual)
	await downloadRange(manual, manual)
	await expect(page.locator('#daily-report-from')).toHaveValue(manual)
	await expect(page.locator('#daily-report-to')).toHaveValue(manual)
})
