package embedding

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

type Tokenizer struct {
	vocab  map[string]int32
	ids    map[int32]string
	unkID  int32
	clsID  int32
	sepID  int32
	padID  int32
	MaxLen int
}

func NewTokenizer(vocabPath string, maxLen int) (*Tokenizer, error) {
	vocab, err := loadVocab(vocabPath)
	if err != nil {
		return nil, fmt.Errorf("load vocab: %w", err)
	}

	ids := make(map[int32]string, len(vocab))
	for token, id := range vocab {
		ids[id] = token
	}

	for _, name := range []string{"[UNK]", "[CLS]", "[SEP]", "[PAD]"} {
		if _, ok := vocab[name]; !ok {
			return nil, fmt.Errorf("special token %q not found in vocab", name)
		}
	}

	return &Tokenizer{
		vocab:  vocab,
		ids:    ids,
		unkID:  vocab["[UNK]"],
		clsID:  vocab["[CLS]"],
		sepID:  vocab["[SEP]"],
		padID:  vocab["[PAD]"],
		MaxLen: maxLen,
	}, nil
}

func loadVocab(path string) (map[string]int32, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	vocab := make(map[string]int32)
	scanner := bufio.NewScanner(f)
	var id int32
	for scanner.Scan() {
		vocab[scanner.Text()] = id
		id++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return vocab, nil
}

type Encoding struct {
	InputIDs      []int64
	AttentionMask []int64
	TokenTypeIDs  []int64
}

func (t *Tokenizer) Encode(text string) Encoding {
	tokens := t.tokenize(text)

	maxTokens := t.MaxLen - 2
	if len(tokens) > maxTokens {
		tokens = tokens[:maxTokens]
	}

	inputIDs := make([]int64, t.MaxLen)
	attentionMask := make([]int64, t.MaxLen)
	tokenTypeIDs := make([]int64, t.MaxLen)

	for i := range inputIDs {
		inputIDs[i] = int64(t.padID)
	}

	inputIDs[0] = int64(t.clsID)
	attentionMask[0] = 1

	for i, token := range tokens {
		id, ok := t.vocab[token]
		if !ok {
			id = t.unkID
		}
		inputIDs[i+1] = int64(id)
		attentionMask[i+1] = 1
	}

	sepPos := len(tokens) + 1
	inputIDs[sepPos] = int64(t.sepID)
	attentionMask[sepPos] = 1

	return Encoding{
		InputIDs:      inputIDs,
		AttentionMask: attentionMask,
		TokenTypeIDs:  tokenTypeIDs,
	}
}

func (t *Tokenizer) tokenize(text string) []string {
	text = strings.ToLower(text)
	words := basicTokenize(text)

	var tokens []string
	for _, word := range words {
		subwords := t.wordPiece(word)
		tokens = append(tokens, subwords...)
	}
	return tokens
}

func basicTokenize(text string) []string {
	var words []string
	var current []rune

	for _, r := range text {
		if unicode.IsSpace(r) {
			if len(current) > 0 {
				words = append(words, string(current))
				current = nil
			}
		} else if unicode.IsPunct(r) {
			if len(current) > 0 {
				words = append(words, string(current))
				current = nil
			}
			words = append(words, string(r))
		} else {
			current = append(current, r)
		}
	}
	if len(current) > 0 {
		words = append(words, string(current))
	}
	return words
}

func (t *Tokenizer) wordPiece(word string) []string {
	if _, ok := t.vocab[word]; ok {
		return []string{word}
	}

	var tokens []string
	runes := []rune(word)
	start := 0

	for start < len(runes) {
		end := len(runes)
		found := false

		for end > start {
			subword := string(runes[start:end])
			if start > 0 {
				subword = "##" + subword
			}

			if _, ok := t.vocab[subword]; ok {
				tokens = append(tokens, subword)
				found = true
				break
			}
			end--
		}

		if !found {
			tokens = append(tokens, "[UNK]")
			break
		}

		start = end
	}

	return tokens
}
