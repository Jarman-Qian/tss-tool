# TSS Encode/Decode Tool

[![zh-CN](https://img.shields.io/badge/README-中文-red)](README-Zh.md)

Bidirectional conversion between TSS-encoded binary files and UTF-8 text, for Infor LN/Baan 3GL `.bc` source files. Developed with reference to the Infor ES Programmers Guide.

For the TSS/UTF-T encoding specification, see [TSS-SPEC.md](TSS-SPEC.md).

## When to Use

If your Infor LN `.bc` source files or logs display as garbled text, they may be TSS-encoded. Use the `decode` command to restore them to readable UTF-8.

## Install

```bash
git clone <repo>
cd 002-LN-TSS-Decode
go build -o tss-tool .
```

Requires Go 1.21+.

## Usage

### Decode (TSS → UTF-8)

```bash
# Basic
tss-tool decode input.bc -o output.bc

# With statistics
tss-tool decode input.bc -o output.bc --stats

# Specify charset for ISO 8859 single-byte range
tss-tool decode input.bc --charset iso-8859-7
```

### Encode (UTF-8 → TSS)

```bash
# Basic (Unicode mode — all non-ASCII uses UTF-T)
tss-tool encode input.txt -o output.bc

# Legacy mode (prefer locale-specific encoding)
tss-tool encode input.txt --mode legacy --locale cjk
```

### Options

| Flag             | Description                                       | Default                      |
| ---------------- | ------------------------------------------------- | ---------------------------- |
| `-o <file>`      | Output file path                                  | `<input>.bc` / `<input>.tss` |
| `--stats`        | Show encode/decode statistics                     | `false`                      |
| `--charset <cs>` | Charset for ISO 8859 range (decode)               | `windows-1252`               |
| `--mode`         | Encode mode:`unicode` or `legacy`                 | `unicode`                    |
| `--locale`       | Legacy locale:`latin`, `greek`, `cyrillic`, `cjk` | `latin`                      |
| `--lang zh\|en`  | Help language                                     | auto-detect from OS          |

### Language

```bash
# Chinese help
tss-tool --lang zh

# English help
tss-tool --lang en
```

Automatically detects the system language: reads `LANG` on Unix/Linux, queries the OS display language on Windows. Manually passing `--lang zh|en` takes priority.

## Test Data Generator

```bash
# Generate multi-language test fixtures
go run ./gen/ ./testdata/
```

Generates 7 file pairs (`*.txt` + `*.txt.tss`) covering ASCII, Chinese, Japanese, Korean, European, supplementary Unicode, and mixed content.

## Self-Test

```bash
go run ./cmd/selftest/
```

Runs UTF-T encode/decode verification against known test vectors and round-trip tests.

## Library

The `tss/` package can be used as a standalone Go library:

```go
import "tss-tool/tss"

// Decode
dec := tss.NewDecoder()
text, _ := dec.Decode(tssBytes)

// Encode
enc := tss.NewEncoder()
tssBytes, _ := enc.Encode(text)

// Legacy CJK encoding
enc.SetMode(tss.LegacyLocale, tss.LocaleCJK)
tssBytes, _ := enc.Encode(text)
```

## Files

| File                   | Description                      |
| ---------------------- | -------------------------------- |
| `main.go`              | CLI entry point (decode/encode)  |
| `tss/`                 | Core library                     |
| `gen/main.go`          | Test data generator              |
| `cmd/selftest/main.go` | Self-test tool                   |
| `testdata/`            | Generated test fixtures          |
| `TSS-SPEC.md`          | TSS/UTF-T encoding specification |
| `README.md`            | This file                        |
| `README-ZH.md`         | Chinese version                  |
