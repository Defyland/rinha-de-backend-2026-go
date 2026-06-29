# Study dataset

This directory keeps the smallest honest runtime dataset for this repo.

- `normalization.json` and `mcc_risk.json` are exact copies of the official
  files.
- `references.json` is a curated slice of the official
  `resources/example-references.json` file.
- The slice keeps 20 references so the repo runs in minutes, with deterministic
  contract tests, while still exercising the real vectorization and fixed
  `k=5` scoring rule.

Use `make fetch-official-resources` to download the full official
`references.json.gz` dataset into `resources/official/`.
