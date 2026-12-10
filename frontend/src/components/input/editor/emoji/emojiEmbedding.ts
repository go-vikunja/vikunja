export const DIMENSIONS = 64

export function tokenize(text: string) {
	return text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').match(/[a-z0-9]+/g) ?? []
}

export function embed(text: string, wordRows: Map<string, number>, weights: Int8Array) {
	const sum = new Float32Array(DIMENSIONS)
	for (const word of tokenize(text)) {
		const row = wordRows.get(word)
		if (row === undefined) continue
		for (let i = 0; i < DIMENSIONS; i++) {
			sum[i] += weights[row * DIMENSIONS + i]
		}
	}
	const norm = Math.hypot(...sum)
	return norm ? sum.map(value => value / norm) : null
}
