package main

import (
	"fmt"
	"strings"
)

type Tokenizer struct {
	vocab   map[string]int
	revVocab map[int]string
	unkToken int
}

func NewTokenizer() *Tokenizer {
	// Mock vocabulary for demonstration
	vocab := map[string]int{
		"<UNK>": 0,
		"hello": 1,
		"world": 2,
		" ":     3,
		"this":  4,
		"is":    5,
		"a":     6,
		"test":  7,
	}
	
	rev := make(map[int]string)
	for k, v := range vocab {
		rev[v] = k
	}
	
	return &Tokenizer{
		vocab:    vocab,
		revVocab: rev,
		unkToken: 0,
	}
}

// Encode converts a string into a slice of integer token IDs
// For this mock, we just split by spaces and try to match words
func (t *Tokenizer) Encode(text string) []int {
	var tokens []int
	
	// A real BPE would handle sub-words. This is a simplified word-level mock.
	words := strings.Split(text, " ")
	
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		if id, exists := t.vocab[lowerWord]; exists {
			tokens = append(tokens, id)
		} else {
			tokens = append(tokens, t.unkToken)
		}
		
		// Add space token if it's not the last word
		if i < len(words)-1 {
			tokens = append(tokens, t.vocab[" "])
		}
	}
	
	return tokens
}

// Decode converts a slice of token IDs back into a string
func (t *Tokenizer) Decode(tokens []int) string {
	var sb strings.Builder
	
	for _, id := range tokens {
		if word, exists := t.revVocab[id]; exists {
			sb.WriteString(word)
		} else {
			sb.WriteString("<UNK>")
		}
	}
	
	return sb.String()
}

func main() {
	tok := NewTokenizer()
	
	text := "Hello World this is a test"
	fmt.Println("Original Text:", text)
	
	encoded := tok.Encode(text)
	fmt.Println("Encoded Tokens:", encoded)
	
	decoded := tok.Decode(encoded)
	fmt.Println("Decoded Text:", decoded)
	
	// Test unknown word
	unkText := "Hello Universe"
	fmt.Println("\nTesting Unknown word:")
	fmt.Println("Original:", unkText)
	unkEncoded := tok.Encode(unkText)
	fmt.Println("Encoded:", unkEncoded)
	fmt.Println("Decoded:", tok.Decode(unkEncoded))
}
