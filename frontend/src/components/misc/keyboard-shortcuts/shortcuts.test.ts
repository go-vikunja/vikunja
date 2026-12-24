import {describe, it, expect} from 'vitest'

import {SHORTCUTS} from '@/constants/shortcuts'
import {shortcutBindingToDisplay} from '@/helpers/shortcut'

describe('keyboard shortcuts help data', () => {
	it('uses the centralized show keyboard shortcuts binding for the help dialog trigger', () => {
		expect(shortcutBindingToDisplay(SHORTCUTS.showKeyboardShortcuts)).toEqual({
			keys: ['?'],
		})
	})
})
