import {test, expect} from '../../support/fixtures'
import {apiRootUrl, apiV1Url} from '../../support/apiUrl'

test.use({locale: 'zh-CN'})

test('aligns the Chinese Gantt date buttons and still resets filters', async ({authenticatedPage: page, apiContext, userToken}) => {
	const api = apiRootUrl(apiV1Url()) + '/api/v2'
	const headers = {Authorization: 'Bearer ' + userToken}
	const settings = await apiContext.patch(api + '/user/settings/general', {headers, data: {language: 'zh-CN'}})
	expect(settings.ok(), await settings.text()).toBeTruthy()

	const created = await apiContext.post(api + '/projects', {
		headers,
		data: {title: 'Gantt toolbar', start_date: '2030-02-05T00:00:00Z', end_date: '2030-02-12T00:00:00Z'},
	})
	expect(created.ok(), await created.text()).toBeTruthy()
	const {id} = await created.json() as {id: number}
	const project = await apiContext.get(api + '/projects/' + id, {headers})
	expect(project.ok()).toBeTruthy()
	const {views} = await project.json() as {views: {id: number, view_kind: string}[]}
	const gantt = views.find(view => view.view_kind === 'gantt')!
	await page.goto('/projects/' + id + '/' + gantt.id + '?dateFrom=2030-02-03&dateTo=2030-02-17')

	const toolbar = page.locator('.gantt-options')
	const dates = toolbar.locator('#range')
	const projectDates = toolbar.getByRole('button', {name: '按项目起止时间', exact: true})
	const reset = toolbar.getByRole('button', {name: '重置筛选', exact: true})
	await expect(reset).toBeVisible()
	await expect(toolbar.getByText('Reset', {exact: true})).toHaveCount(0)
	const dateBox = (await dates.boundingBox())!
	const projectBox = (await projectDates.boundingBox())!
	const resetBox = (await reset.boundingBox())!
	expect(Math.abs(projectBox.y - resetBox.y)).toBeLessThan(1)
	expect(Math.abs(dateBox.y + dateBox.height - resetBox.y - resetBox.height)).toBeLessThan(1)
	expect(resetBox.x).toBeGreaterThan(projectBox.x)

	await page.setViewportSize({width: 390, height: 844})
	await expect(reset).toBeVisible()
	const mobileToolbar = (await toolbar.boundingBox())!
	const mobileDate = (await dates.boundingBox())!
	const mobileReset = (await reset.boundingBox())!
	expect(mobileReset.y).toBeGreaterThanOrEqual(mobileDate.y + mobileDate.height)
	expect(mobileReset.x + mobileReset.width).toBeLessThanOrEqual(mobileToolbar.x + mobileToolbar.width + 1)

	await reset.click()
	await expect(reset).toHaveCount(0)
	await expect(page).not.toHaveURL(/dateFrom=/)
	await projectDates.click()
	await expect(reset).toBeVisible()
	await expect(page).toHaveURL(/dateFrom=2030-02-05/)
})
