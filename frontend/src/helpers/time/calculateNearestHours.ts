export function calculateNearestHours(currentDate: Date = new Date()): number {
	const hours = currentDate.getHours()
	const minutes = currentDate.getMinutes()

	return [9, 12, 15, 18, 21].find(hour => hours < hour || (hours === hour && minutes === 0)) ?? 9
}
