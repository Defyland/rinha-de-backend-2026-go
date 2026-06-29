#!/bin/sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
DEST_DIR="$ROOT_DIR/resources/official"
BASE_URL="https://raw.githubusercontent.com/zanfranceschi/rinha-de-backend-2026/main/resources"

mkdir -p "$DEST_DIR"

curl -fsSL "$BASE_URL/normalization.json" -o "$DEST_DIR/normalization.json"
curl -fsSL "$BASE_URL/mcc_risk.json" -o "$DEST_DIR/mcc_risk.json"
curl -fsSL "$BASE_URL/references.json.gz" -o "$DEST_DIR/references.json.gz"

printf 'Downloaded official resources to %s\n' "$DEST_DIR"
