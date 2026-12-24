import {test, expect} from '../../support/fixtures'
import {UserFactory} from '../../factories/user'
import {ProjectFactory} from '../../factories/project'
import {TaskFactory} from '../../factories/task'
import {login} from '../../support/authenticateUser'
import {DATE_DISPLAY} from '../../../src/constants/dateDisplay'
import {TIME_FORMAT} from '../../../src/constants/timeFormat'
import {createDefaultViews} from '../project/prepareProjects'

const createdDate = new Date(Date.UTC(2022, 6, 25, 17))

test.describe('Date display setting', () => {
	test.use({timezoneId: 'UTC'})

	for (const {dateDisplay, timeFormat, expected} of [
		{
			dateDisplay: DATE_DISPLAY.MM_DD_YYYY,
			timeFormat: TIME_FORMAT.HOURS_12,
			expected: '07-25-2022 05:00 PM',
		},
		{
			dateDisplay: DATE_DISPLAY.DD_SLASH_MM_YYYY,
			timeFormat: TIME_FORMAT.HOURS_24,
			expected: '25/07/2022 17:00',
		},
	]) {
		test(`shows ${dateDisplay} with ${timeFormat} time format`, async ({page, apiContext}) => {
			const user = (await UserFactory.create(1, {
				frontend_settings: JSON.stringify({date_display: dateDisplay, time_format: timeFormat}),
			}))[0]
			const project = (await ProjectFactory.create(1, {owner_id: user.id}))[0]
			const task = (await TaskFactory.create(1, {
				id: 1,
				project_id: project.id,
				created_by_id: user.id,
				created: createdDate.toISOString(),
				updated: createdDate.toISOString(),
			}))[0]

			await login(page, apiContext, user)
			await page.goto(`/tasks/${task.id}`)
			await expect(page.locator('.task-view .created time span')).toContainText(expected)
		})
	}
})

test.describe('Due date tooltip time format', () => {
	test.use({timezoneId: 'UTC', locale: 'en-GB'})

	for (const language of ['en', 'de-DE']) {
		for (const timeFormat of [TIME_FORMAT.HOURS_12, TIME_FORMAT.HOURS_24]) {
			test(`respects ${timeFormat} in ${language}`, async ({page, apiContext}) => {
				const user = (await UserFactory.create(1, {
					language,
					frontend_settings: JSON.stringify({time_format: timeFormat}),
				}))[0]
				const project = (await ProjectFactory.create(1, {owner_id: user.id}))[0]
				const views = await createDefaultViews(project.id)
				await TaskFactory.create(1, {
					project_id: project.id,
					created_by_id: user.id,
					due_date: '2026-10-01T17:30:00Z',
				})

				await login(page, apiContext, user)
				await page.goto(`/projects/${project.id}/${views[0].id}`)
				await page.locator('.task .dueDate').hover()
				const tooltip = page.locator('.v-popper--theme-tooltip.v-popper__popper--shown')
				await expect(tooltip).toContainText(timeFormat === TIME_FORMAT.HOURS_24 ? '17:30' : '5:30')
				if (timeFormat === TIME_FORMAT.HOURS_24) {
					await expect(tooltip).not.toContainText(/AM|PM/)
				} else {
					await expect(tooltip).toContainText('PM')
				}
			})
		}
	}
})
