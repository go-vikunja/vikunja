import {test, expect} from '../../support/fixtures'
import {ProjectFactory} from '../../factories/project'
import {createDefaultViews} from './prepareProjects'

// Regression test for #3449: on a desktop with a touchscreen the drag handle used to be
// forced visible on top of the project color, because visibility was keyed off touch-event
// support instead of the pointer type.
test.describe('Project sidebar drag handle', () => {
	test('does not overlap the project color on a touch capable desktop', async ({authenticatedPage: page, currentUser}) => {
		const project = (await ProjectFactory.create(1, {
			owner_id: currentUser.id,
			title: 'Colored Project',
			hex_color: 'e8590c',
		}))[0]
		await createDefaultViews(project.id)

		// A touchscreen desktop reports touch points while keeping a fine pointer and hover.
		// Playwright's hasTouch option can't model that – it also switches the pointer to coarse.
		await page.addInitScript(() => {
			Object.defineProperty(navigator, 'maxTouchPoints', {get: () => 1})
		})
		await page.goto('/')

		const item = page.locator(`li[data-project-id="${project.id}"]`)
		const colorBubble = item.locator('.color-bubble')
		const dragHandle = item.locator('.drag-handle')

		await expect(colorBubble).toBeVisible()
		expect(await page.evaluate(() => window.matchMedia('(pointer: fine)').matches)).toBe(true)
		expect(await page.evaluate(() => navigator.maxTouchPoints)).toBe(1)

		await expect(dragHandle).toHaveCSS('opacity', '0')
		await expect(colorBubble).toHaveCSS('opacity', '1')

		await item.locator('.list-menu-link').hover()

		await expect(dragHandle).toHaveCSS('opacity', '1')
		await expect(colorBubble).toHaveCSS('opacity', '0')
	})

	// Regression test for #4653: Vivaldi cancels a native drag that starts inside a link,
	// so the handle must not be part of the project link but still sit on the color bubble.
	for (const [name, projectId, dir] of [
		['a project with children', 1, 'ltr'],
		['a child project', 2, 'ltr'],
		['a child project in RTL', 2, 'rtl'],
	] as const) {
		test(`sits outside the link, over the project color, for ${name}`, async ({authenticatedPage: page, currentUser}) => {
			await ProjectFactory.create(1, {id: 1, owner_id: currentUser.id, title: 'Parent', hex_color: 'e8590c'})
			await ProjectFactory.create(1, {id: 2, owner_id: currentUser.id, title: 'Child', hex_color: '1973ff', parent_project_id: 1}, false)
			await createDefaultViews(1)
			await createDefaultViews(2, 5)
			await page.goto('/')

			const navigationItem = page.locator(`li[data-project-id="${projectId}"] > .navigation-item`)
			const colorBubble = navigationItem.locator('.color-bubble')
			const dragHandle = navigationItem.locator('> .drag-handle')

			await expect(navigationItem).toBeVisible()
			await page.evaluate(d => document.documentElement.dir = d, dir)

			await navigationItem.locator('.list-menu-link').hover()
			await expect(navigationItem.locator('.list-menu-link .drag-handle')).toHaveCount(0)
			await expect(dragHandle).toHaveCSS('opacity', '1')

			const bubbleBox = (await colorBubble.boundingBox())!
			const handleBox = (await dragHandle.boundingBox())!
			expect(Math.abs((handleBox.x + handleBox.width / 2) - (bubbleBox.x + bubbleBox.width / 2))).toBeLessThan(2)
			expect(Math.abs((handleBox.y + handleBox.height / 2) - (bubbleBox.y + bubbleBox.height / 2))).toBeLessThan(2)

			const hitsHandle = await page.evaluate(([x, y]) => !!document.elementFromPoint(x, y)?.closest('.drag-handle'),
				[handleBox.x + handleBox.width / 2, handleBox.y + handleBox.height / 2])
			expect(hitsHandle).toBe(true)
		})
	}
})
