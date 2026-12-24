export const getChecklistStatistics = (text: string) => {
	const checkboxes = [...text.matchAll(/data-checked="(true|false)"/g)]

	return {
		total: checkboxes.length,
		checked: checkboxes.filter(([, checked]) => checked === 'true').length,
	}
}
