import emojiDataUrl from 'emoji-picker-element-data/en/emojibase/data.json?url'
import {maxSupportedEmojiVersion} from './emojiSupport'

export interface EmojiEntry {
	emoji: string
	shortcode: string
	annotation: string
	tags: string[]
}

export interface EmojiCatalogEntry {
	shortcodes: string[]
	annotation: string
	tags?: string[]
	emoji: string
	group: number
	version: number
	skins?: {
		emoji: string
		tone: number | number[]
		version: number
	}[]
}

const MAX_RESULTS = 15

let catalogCache: Promise<EmojiCatalogEntry[]> | null = null
let cache: Promise<EmojiEntry[]> | null = null

export function __resetEmojiCacheForTest() {
	catalogCache = null
	cache = null
}

export function loadEmojiCatalog(): Promise<EmojiCatalogEntry[]> {
	if (catalogCache) return catalogCache
	catalogCache = fetch(emojiDataUrl)
		.then(res => {
			if (!res.ok) throw new Error(`emoji data HTTP ${res.status}`)
			return res.json() as Promise<EmojiCatalogEntry[]>
		})
		.then(entries => {
			const maxVersion = maxSupportedEmojiVersion()
			return entries
				.filter(entry => entry.version <= maxVersion)
				.map(entry => ({
					...entry,
					skins: entry.skins?.filter(skin => skin.version <= maxVersion),
				}))
		})
		.catch(err => {
			catalogCache = null
			throw err
		})
	return catalogCache
}

export function loadEmojis(): Promise<EmojiEntry[]> {
	if (cache) return cache
	cache = loadEmojiCatalog()
		.then(raw => {
			const flat: EmojiEntry[] = []
			for (const entry of raw) {
				for (const shortcode of entry.shortcodes) {
					flat.push({
						emoji: entry.emoji,
						shortcode,
						annotation: entry.annotation,
						tags: entry.tags ?? [],
					})
				}
			}
			flat.sort((a, b) => a.shortcode.localeCompare(b.shortcode))
			return flat
		})
		.catch(err => {
			cache = null
			throw err
		})
	return cache
}

export function filterEmojis(index: EmojiEntry[], rawQuery: string, limit = MAX_RESULTS): EmojiEntry[] {
	const query = rawQuery.toLowerCase()
	if (query === '') return []

	const starts: EmojiEntry[] = []
	const contains: EmojiEntry[] = []

	for (const entry of index) {
		if (entry.shortcode.startsWith(query)) {
			starts.push(entry)
			continue
		}
		if (
			entry.shortcode.includes(query) ||
			entry.annotation.toLowerCase().includes(query) ||
			entry.tags.some(t => t.toLowerCase().includes(query))
		) {
			contains.push(entry)
		}
		if (starts.length >= limit) break
	}

	return [...starts, ...contains].slice(0, limit)
}

const RRF_K = 60

export function rankPickerEmojis(index: EmojiEntry[], query: string, related: string[]): string[] {
	const normalized = query.toLowerCase()
	const literal = new Set<string>()
	const exact = new Set<string>()
	for (const match of filterEmojis(index, normalized, Infinity)) {
		literal.add(match.emoji)
		if (match.shortcode === normalized || match.annotation.toLowerCase() === normalized) {
			exact.add(match.emoji)
		}
	}

	const scores = new Map<string, number>()
	for (const ranking of [literal, related]) {
		let rank = 0
		for (const emoji of ranking) {
			rank++
			scores.set(emoji, (scores.get(emoji) ?? 0) + 1 / (RRF_K + rank))
		}
	}

	// Stable sorting breaks equal scores in favor of the literal ranking.
	const fused = [...scores].sort((a, b) => b[1] - a[1]).map(([emoji]) => emoji)
	return [...new Set([...exact, ...fused])]
}
