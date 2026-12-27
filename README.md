# Go BPE Tokenizer: Encode and Decode Token IDs in Go

A small Go sketch of the tokenizer contract: encode text to integer token IDs, decode IDs back to text, with an unknown token fallback.

Full write-up: https://muhammadrauf.com/go-bpe-tokenizer-encode-decode/

## Scope, read first

This is a word level mock, not byte pair encoding. The vocabulary is hardcoded with eight entries (unknown, hello, world, space, this, is, a, test). There is no training, no merges, no byte fallback, and no subword splitting, so any other word, punctuation attached word, tab separated text, or accented word collapses to the unknown token. Encoding lowercases, so decode does not reproduce capitalisation. Read it to learn the encode decode shape before using a real BPE library.

## Features

- Encode: split on single spaces, lowercase, map words to IDs, insert an explicit space token between words
- Decode: concatenate the string for each ID, unknown marker for out of range IDs
- Standard library only, Go 1.20+

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-BPE-Tokenizer.git
cd Go-BPE-Tokenizer
go run src/tokenizer.go
```

## Testing

One unit test exists in the tests folder. As shipped it declares package main in a separate folder from the source, so it cannot import the tokenizer and the usual test flow will not compile against it. The test was read, not run, on 2026-12-27 because Go was unavailable in the checking environment. Restructure into an importable package before relying on it.

## Limitations

- Eight word hardcoded vocabulary, no training, merges, byte fallback, or subwords
- Punctuation attached to a known word makes it unknown, information is lost silently
- Double, leading, or trailing spaces produce unknown tokens; tabs and newlines are not separators; empty string encodes to one unknown token
- Lowercasing is lossy, decode never restores capitals
- Vocabulary cannot be injected or loaded; duplicate IDs would overwrite silently in the reverse map
- No error returns, unknown rate is invisible to callers
- Package main in src with a local module name, not importable as a library

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Real merges with byte fallback, an injectable vocabulary, and an importable package layout are the highest value first fixes.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM and AI automation work: https://muhammadrauf.com/ai-solutions/
