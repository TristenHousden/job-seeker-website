package embedding

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pgvector/pgvector-go"
	"github.com/yalue/onnxruntime_go"
)

var (
	onnxOnce    sync.Once
	onnxInitErr error
)

const (
	defaultSeqLen = 256
	embedDim      = 384
)

type LocalEmbedder struct {
	session       *onnxruntime_go.AdvancedSession
	tokenizer     *Tokenizer
	inputIDs      *onnxruntime_go.Tensor[int64]
	attentionMask *onnxruntime_go.Tensor[int64]
	tokenTypeIDs  *onnxruntime_go.Tensor[int64]
	output        *onnxruntime_go.Tensor[float32]
	mu            sync.Mutex
	closed        bool
}

func NewLocal(modelDir string) (*LocalEmbedder, error) {
	if modelDir == "" {
		return nil, fmt.Errorf("EMBEDDING_MODEL_PATH is required")
	}

	modelPath := filepath.Join(modelDir, "model.onnx")
	vocabPath := filepath.Join(modelDir, "vocab.txt")

	if _, err := os.Stat(modelPath); err != nil {
		return nil, fmt.Errorf("model.onnx not found at %s: %w", modelPath, err)
	}
	if _, err := os.Stat(vocabPath); err != nil {
		return nil, fmt.Errorf("vocab.txt not found at %s: %w", vocabPath, err)
	}

	tokenizer, err := NewTokenizer(vocabPath, defaultSeqLen)
	if err != nil {
		return nil, fmt.Errorf("tokenizer: %w", err)
	}

	libPath := os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_PATH")
	if libPath != "" {
		onnxruntime_go.SetSharedLibraryPath(libPath)
	}

	onnxOnce.Do(func() {
		onnxInitErr = onnxruntime_go.InitializeEnvironment()
	})
	if onnxInitErr != nil {
		return nil, fmt.Errorf("initialize onnxruntime: %w", onnxInitErr)
	}

	inputShape := onnxruntime_go.NewShape(1, int64(defaultSeqLen))

	inputIDs, err := onnxruntime_go.NewEmptyTensor[int64](inputShape)
	if err != nil {
		return nil, fmt.Errorf("create input_ids tensor: %w", err)
	}

	attentionMask, err := onnxruntime_go.NewEmptyTensor[int64](inputShape)
	if err != nil {
		inputIDs.Destroy()
		return nil, fmt.Errorf("create attention_mask tensor: %w", err)
	}

	tokenTypeIDs, err := onnxruntime_go.NewEmptyTensor[int64](inputShape)
	if err != nil {
		inputIDs.Destroy()
		attentionMask.Destroy()
		return nil, fmt.Errorf("create token_type_ids tensor: %w", err)
	}

	outputShape := onnxruntime_go.NewShape(1, int64(defaultSeqLen), int64(embedDim))
	output, err := onnxruntime_go.NewEmptyTensor[float32](outputShape)
	if err != nil {
		inputIDs.Destroy()
		attentionMask.Destroy()
		tokenTypeIDs.Destroy()
		return nil, fmt.Errorf("create output tensor: %w", err)
	}

	inputNames := []string{"input_ids", "attention_mask", "token_type_ids"}
	outputNames := []string{"last_hidden_state"}

	session, err := onnxruntime_go.NewAdvancedSession(
		modelPath,
		inputNames,
		outputNames,
		[]onnxruntime_go.Value{inputIDs, attentionMask, tokenTypeIDs},
		[]onnxruntime_go.Value{output},
		nil,
	)
	if err != nil {
		inputIDs.Destroy()
		attentionMask.Destroy()
		tokenTypeIDs.Destroy()
		output.Destroy()
		return nil, fmt.Errorf("create onnx session: %w", err)
	}

	return &LocalEmbedder{
		session:       session,
		tokenizer:     tokenizer,
		inputIDs:      inputIDs,
		attentionMask: attentionMask,
		tokenTypeIDs:  tokenTypeIDs,
		output:        output,
	}, nil
}

func (e *LocalEmbedder) Embed(ctx context.Context, text string) (pgvector.Vector, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return pgvector.NewVector(nil), fmt.Errorf("empty embed text")
	}

	enc := e.tokenizer.Encode(text)

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return pgvector.NewVector(nil), fmt.Errorf("embedder is closed")
	}

	copy(e.inputIDs.GetData(), enc.InputIDs)
	copy(e.attentionMask.GetData(), enc.AttentionMask)
	copy(e.tokenTypeIDs.GetData(), enc.TokenTypeIDs)

	if err := e.session.Run(); err != nil {
		return pgvector.NewVector(nil), fmt.Errorf("onnx inference: %w", err)
	}

	outputData := e.output.GetData()

	embedding := meanPool(outputData, enc.AttentionMask, defaultSeqLen, embedDim)
	embedding = l2Normalize(embedding)

	return pgvector.NewVector(embedding), nil
}

func (e *LocalEmbedder) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true

	var errs []string
	if e.session != nil {
		if err := e.session.Destroy(); err != nil {
			errs = append(errs, fmt.Sprintf("session: %v", err))
		}
	}
	if e.inputIDs != nil {
		e.inputIDs.Destroy()
	}
	if e.attentionMask != nil {
		e.attentionMask.Destroy()
	}
	if e.tokenTypeIDs != nil {
		e.tokenTypeIDs.Destroy()
	}
	if e.output != nil {
		e.output.Destroy()
	}
	if len(errs) > 0 {
		return fmt.Errorf("close errors: %s", strings.Join(errs, "; "))
	}
	return nil
}

func meanPool(hidden []float32, attentionMask []int64, seqLen, dim int) []float32 {
	result := make([]float32, dim)
	var maskSum float32

	for i := 0; i < seqLen; i++ {
		if attentionMask[i] == 0 {
			continue
		}
		maskSum++
		offset := i * dim
		for j := 0; j < dim; j++ {
			result[j] += hidden[offset+j]
		}
	}

	if maskSum > 0 {
		for j := 0; j < dim; j++ {
			result[j] /= maskSum
		}
	}

	return result
}

func l2Normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	n := float32(1.0 / math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * n
	}
	return out
}
