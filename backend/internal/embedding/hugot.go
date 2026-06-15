package embedding

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/knights-analytics/hugot"
	"github.com/knights-analytics/hugot/pipelines"
	"github.com/pgvector/pgvector-go"
)

type HugotEmbedder struct {
	pipeline *pipelines.FeatureExtractionPipeline
	session  *hugot.Session
}

func NewHugot(modelDir string) (*HugotEmbedder, error) {
	if modelDir == "" {
		return nil, fmt.Errorf("EMBEDDING_MODEL_PATH is required")
	}

	modelPath := filepath.Join(modelDir, "model.onnx")
	tokenizerPath := filepath.Join(modelDir, "tokenizer.json")

	if _, err := os.Stat(modelPath); err != nil {
		return nil, fmt.Errorf("model.onnx not found at %s: %w", modelPath, err)
	}
	if _, err := os.Stat(tokenizerPath); err != nil {
		return nil, fmt.Errorf("tokenizer.json not found at %s: %w", tokenizerPath, err)
	}

	ctx := context.Background()
	session, err := hugot.NewGoSession(ctx)
	if err != nil {
		return nil, fmt.Errorf("hugot session: %w", err)
	}

	config := hugot.FeatureExtractionConfig{
		ModelPath: modelDir,
		Name:      "minilm",
		Options: []hugot.FeatureExtractionOption{
			pipelines.WithNormalization(),
		},
	}

	pipeline, err := hugot.NewPipeline(session, config)
	if err != nil {
		session.Destroy()
		return nil, fmt.Errorf("feature extraction pipeline: %w", err)
	}

	return &HugotEmbedder{
		pipeline: pipeline,
		session:  session,
	}, nil
}

func (h *HugotEmbedder) Embed(ctx context.Context, text string) (pgvector.Vector, error) {
	if text == "" {
		return pgvector.NewVector(nil), fmt.Errorf("empty embed text")
	}

	result, err := h.pipeline.RunPipeline(ctx, []string{text})
	if err != nil {
		return pgvector.NewVector(nil), fmt.Errorf("hugot inference: %w", err)
	}

	if len(result.Embeddings) == 0 || len(result.Embeddings[0]) == 0 {
		return pgvector.NewVector(nil), fmt.Errorf("empty embedding result")
	}

	return pgvector.NewVector(result.Embeddings[0]), nil
}

func (h *HugotEmbedder) Close() error {
	return h.session.Destroy()
}
