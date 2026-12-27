# Contributing

Thanks for your interest in Go BPE Tokenizer.

## Setup

- Go 1.20 or newer
- go run src/tokenizer.go

## Process

- Open an issue first for vocabulary, merge, or API changes.
- Unknown handling must never silently destroy known words.
- Add tests for punctuation, empty input, repeated spaces, tabs, capitals, and unknown IDs.
