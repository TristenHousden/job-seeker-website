package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/pgvector/pgvector-go"
)

type Embedder interface {
	Embed(ctx context.Context, text string) (pgvector.Vector, error)
}

type Client struct {
	baseURL string
	model   string
	apiKey  string
	http    *http.Client
}

func New(baseURL, model, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

type embeddingsRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embeddingsResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (c *Client) Embed(ctx context.Context, text string) (pgvector.Vector, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return pgvector.NewVector(nil), fmt.Errorf("empty embed text")
	}
	if c.baseURL == "" || c.model == "" {
		return pgvector.NewVector(nil), fmt.Errorf("embedding not configured (EMBEDDING_BASE_URL / EMBEDDING_MODEL)")
	}

	body, err := json.Marshal(embeddingsRequest{
		Model: c.model,
		Input: []string{text},
	})
	if err != nil {
		return pgvector.NewVector(nil), err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return pgvector.NewVector(nil), err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return pgvector.NewVector(nil), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return pgvector.NewVector(nil), fmt.Errorf("embeddings API status %d", resp.StatusCode)
	}

	var out embeddingsResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return pgvector.NewVector(nil), err
	}
	if len(out.Data) == 0 || len(out.Data[0].Embedding) == 0 {
		return pgvector.NewVector(nil), fmt.Errorf("empty embedding response")
	}

	vec := normalize(out.Data[0].Embedding)
	return pgvector.NewVector(vec), nil
}

func NewFromEnv() (Embedder, error) {
	mode := os.Getenv("EMBEDDING_MODE")
	switch mode {
	case "local", "hugot":
		modelPath := os.Getenv("EMBEDDING_MODEL_PATH")
		if modelPath == "" {
			return nil, fmt.Errorf("EMBEDDING_MODEL_PATH is required when EMBEDDING_MODE=%s", mode)
		}
		return NewHugot(modelPath)
	default:
		baseURL := os.Getenv("EMBEDDING_BASE_URL")
		model := os.Getenv("EMBEDDING_MODEL")
		apiKey := os.Getenv("EMBEDDING_API_KEY")
		return New(baseURL, model, apiKey), nil
	}
}

func normalize(v []float32) []float32 {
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
