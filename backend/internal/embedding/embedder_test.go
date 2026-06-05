package embedding

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalEmbedder_Embed(t *testing.T) {
	modelDir := os.Getenv("EMBEDDING_MODEL_PATH")
	if modelDir == "" {
		modelDir = filepath.Join("..", "..", "models", "all-MiniLM-L6-v2")
	}

	libPath := os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_PATH")

	t.Logf("model dir: %s", modelDir)
	t.Logf("lib path: %s", libPath)

	embedder, err := NewLocal(modelDir)
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	defer embedder.Close()

	vec, err := embedder.Embed(context.Background(), "Hello, world!")
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}

	if len(vec.Slice()) != 384 {
		t.Fatalf("expected 384-dim vector, got %d", len(vec.Slice()))
	}

	var sumSq float64
	for _, v := range vec.Slice() {
		sumSq += float64(v) * float64(v)
	}
	if sumSq < 0.99 || sumSq > 1.01 {
		t.Fatalf("expected unit vector (L2 norm ~1), got %f", sumSq)
	}

	// Same text should produce the same embedding
	vec2, err := embedder.Embed(context.Background(), "Hello, world!")
	if err != nil {
		t.Fatalf("Embed (repeat): %v", err)
	}
	for i := range vec.Slice() {
		if vec.Slice()[i] != vec2.Slice()[i] {
			t.Fatalf("expected deterministic embeddings, diff at index %d", i)
		}
	}

	t.Logf("embedding OK (dim=%d, L2 norm=%f)", len(vec.Slice()), sumSq)
}
