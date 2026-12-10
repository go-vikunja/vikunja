The emoji picker ships 64-dimensional vectors derived from MinishLab's English
[potion-base-2M](https://huggingface.co/minishlab/potion-base-2M) model
and the English emojibase catalog in `emoji-picker-element-data`.

`index.bin` includes a quantized copy of the model's word vectors for local
search. The MIT license requires its copyright and permission notice to accompany
redistributed copies. The generator embeds [LICENSE](./LICENSE) in the binary
header for that reason. The notice comes from [MinishLab's Model2Vec repository](https://github.com/MinishLab/model2vec/blob/main/LICENSE).

Renovate runs the generator on `emoji-picker-element-data` updates and includes
the changed index in the dependency PR. Both commands in the repository's
`postUpgradeTasks` rule must be allowed by the Renovate host.

For manual catalog or model updates, install the frontend dependencies and run
`node scripts/generate-emoji-search.mjs` from `frontend/`. Only regeneration
downloads the pinned source model.

The binary starts with a newline-terminated JSON header listing words and glyphs
in row order, followed by signed 8-bit word vectors and normalized emoji vectors.
The picker sums known word vectors, normalizes the query, and ranks emoji by
approximate cosine similarity. Unknown words contribute no weight.

Exact shortcode and name matches come first. The picker combines the literal
and semantic rankings using reciprocal rank fusion. Each list contributes
`1 / (60 + rank)` per emoji, with ranks starting at 1. Literal order breaks ties.
