import {readFile, writeFile} from 'node:fs/promises'
import {DIMENSIONS, embed, tokenize} from '../src/components/input/editor/emoji/emojiEmbedding.ts'
import catalog from 'emoji-picker-element-data/en/emojibase/data.json' with {type: 'json'}

const revision = '389b9f64be5aa4ae7a6bc6fe95ef20ce485ae5da'
const base = `https://huggingface.co/minishlab/potion-base-2M/resolve/${revision}/`
const assets = new URL('../src/assets/emoji-search/', import.meta.url)

async function download(file) {
	const response = await fetch(base + file)
	if (!response.ok) throw new Error(`${file}: HTTP ${response.status}`)
	return response
}

const [tokenizer, model] = await Promise.all([
	download('tokenizer.json').then(response => response.json()),
	download('model.safetensors').then(response => response.arrayBuffer()),
])
const headerSize = Number(new DataView(model).getBigUint64(0, true))
const {embeddings} = JSON.parse(new TextDecoder().decode(new Uint8Array(model, 8, headerSize)))
if (embeddings.dtype !== 'F32' || embeddings.shape[1] !== DIMENSIONS) throw new Error('Unexpected model dimensions')
const floats = new Float32Array(model, 8 + headerSize + embeddings.data_offsets[0], embeddings.shape[0] * DIMENSIONS)
const vocab = tokenizer.model.vocab
const entries = catalog.filter(entry => entry.group !== 2)
const descriptions = entries.map(entry => [entry.annotation, ...entry.shortcodes, ...(entry.tags ?? [])].join(' '))
const words = [...new Set([...Object.keys(vocab).filter(word => /^[a-z0-9]+$/.test(word)), ...descriptions.flatMap(tokenize)])]
const wordRows = new Map(words.map((word, i) => [word, i]))

// Pool WordPiece fragments once for catalog words missing from the whole-word vocabulary.
function wordPieces(word) {
	const ids = []
	let start = 0
	while (start < word.length) {
		let end = word.length
		let id
		while (end > start) {
			id = vocab[(start ? '##' : '') + word.slice(start, end)]
			if (typeof id === 'number') break
			end--
		}
		if (end === start) return []
		ids.push(id)
		start = end
	}
	return ids
}

// One scale preserves the model's relative token weights when pooling a phrase.
let peak = 0
for (const value of floats) peak = Math.max(peak, Math.abs(value))
const weights = new Int8Array(words.length * DIMENSIONS)
for (const [row, word] of words.entries()) {
	const ids = wordPieces(word)
	for (let i = 0; i < DIMENSIONS; i++) {
		const sum = ids.reduce((n, id) => n + floats[id * DIMENSIONS + i], 0)
		weights[row * DIMENSIONS + i] = ids.length ? Math.round(sum / ids.length * 127 / peak) : 0
	}
}

const glyphs = []
const rows = []
for (const [i, entry] of entries.entries()) {
	const vector = embed(descriptions[i], wordRows, weights)
	if (!vector) throw new Error(`No embedding for ${entry.emoji}`)
	glyphs.push(entry.emoji)
	rows.push(Buffer.from(vector.map(value => Math.round(value * 127))))
}

const license = await readFile(new URL('LICENSE', assets), 'utf8')
const header = JSON.stringify({words, glyphs, license})
await writeFile(new URL('index.bin', assets), Buffer.concat([Buffer.from(header + '\n'), Buffer.from(weights.buffer), ...rows]))
