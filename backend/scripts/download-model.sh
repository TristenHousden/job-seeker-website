#!/usr/bin/env bash
set -euo pipefail

MODEL_DIR="$(dirname "$0")/../models/all-MiniLM-L6-v2"
MODEL_BASE="https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main"
ONNX_BASE="$MODEL_BASE/onnx"

mkdir -p "$MODEL_DIR"

echo "Downloading tokenizer.json..."
curl -fSL "$MODEL_BASE/tokenizer.json" -o "$MODEL_DIR/tokenizer.json"

echo "Downloading model.onnx..."
curl -fSL "$ONNX_BASE/model.onnx" -o "$MODEL_DIR/model.onnx"

# Remove vocab.txt if present (Hugot uses tokenizer.json)
rm -f "$MODEL_DIR/vocab.txt"

echo "Done. Model files saved to $MODEL_DIR"
ls -lh "$MODEL_DIR"
