#!/usr/bin/env bash
set -euo pipefail

MODEL_DIR="$(dirname "$0")/../models/all-MiniLM-L6-v2"
MODEL_URL="https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main"
ONNX_URL="https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/onnx"

mkdir -p "$MODEL_DIR"

echo "Downloading vocab.txt..."
curl -fSL "$MODEL_URL/vocab.txt" -o "$MODEL_DIR/vocab.txt"

echo "Downloading model.onnx..."
curl -fSL "$ONNX_URL/model.onnx" -o "$MODEL_DIR/model.onnx"

echo "Done. Model files saved to $MODEL_DIR"
ls -lh "$MODEL_DIR"
