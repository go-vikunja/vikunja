import indexUrl from '@/assets/emoji-search/index.bin?url'
import {DIMENSIONS, embed} from './emojiEmbedding'

const MIN_SIMILARITY = 0.55
const MAX_RELATED = 16

function readIndex(buffer: ArrayBuffer) {
	const bytes = new Uint8Array(buffer)
	const end = bytes.indexOf(10)
	const {words, glyphs}: {words: string[], glyphs: string[]} = JSON.parse(new TextDecoder().decode(bytes.subarray(0, end)))
	const weights = new Int8Array(buffer, end + 1, words.length * DIMENSIONS)
	const vectors = new Int8Array(buffer, end + 1 + weights.length)
	if (vectors.length !== glyphs.length * DIMENSIONS) throw new Error('Invalid emoji search index')
	const wordRows = new Map(words.map((word, i) => [word, i]))

	return (text: string, available: ReadonlyMap<string, unknown>) => {
		const query = embed(text, wordRows, weights)
		if (!query) return []

		const matches: {emoji: string, score: number}[] = []
		for (const [row, emoji] of glyphs.entries()) {
			if (!available.has(emoji)) continue
			let score = 0
			for (let i = 0; i < DIMENSIONS; i++) {
				score += query[i] * vectors[row * DIMENSIONS + i]
			}
			if (score >= MIN_SIMILARITY * 127) matches.push({emoji, score})
		}
		return matches.sort((a, b) => b.score - a.score).slice(0, MAX_RELATED).map(match => match.emoji)
	}
}

export type EmojiSemanticSearch = ReturnType<typeof readIndex>
let index: Promise<EmojiSemanticSearch> | undefined

export function loadEmojiSemanticSearch() {
	index ??= fetch(indexUrl)
		.then(async response => {
			if (!response.ok) throw new Error(`Emoji search index HTTP ${response.status}`)
			return readIndex(await response.arrayBuffer())
		})
		.catch(error => {
			index = undefined
			throw error
		})
	return index
}
