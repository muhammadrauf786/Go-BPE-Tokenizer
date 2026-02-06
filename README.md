# Go Custom Tokenizer (BPE Tokenizer)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

## Description
This project implements a mock Byte-Pair Encoding (BPE) tokenizer from scratch in Go. Tokenization is the process of converting raw text into integer arrays (tokens) that Large Language Models understand. This custom implementation demonstrates the core `Encode` and `Decode` logic.

## Features
- **Encode:** Converts strings to integer token IDs.
- **Decode:** Converts token IDs back to strings.
- **Unknown Token Handling:** Safely falls back to `<UNK>` if a word isn't in the vocabulary.

## Setup
1. Install Go 1.20+
2. Run the unit tests:
```bash
cd tests
go test
```

## Usage
Run the main script to see encoding and decoding in action:
```bash
go run src/tokenizer.go
```
