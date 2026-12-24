import { needsDarkText } from './needsDarkText'

// Fixed colors (not grey-200/grey-800) to guarantee 4.5:1 contrast at the luminance flip point
export const LIGHT = '#fff'
const DARK = '#000'

export function getTextColor(backgroundColor: string) {
	return needsDarkText(backgroundColor)
		? DARK
		: LIGHT
}
