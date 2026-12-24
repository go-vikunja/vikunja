import type {DateKebab} from '@/types/DateKebab'

export function parseDateProp(kebabDate: DateKebab | undefined): string | undefined {
	const [, year, month, day] = /^(\d{1,4})-(\d{1,2})-(\d{1,2})$/.exec(kebabDate ?? '')?.map(Number) ?? []
	if (month >= 1 && month <= 12 && day >= 1 && day <= 31) {
		return new Date(year, month - 1, day).toISOString()
	}
}
