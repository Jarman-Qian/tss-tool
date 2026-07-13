# TSS / UTF-T Encoding Specification

> Extracted from Baan/Infor LN official documentation. This document describes the TSS (Text Storage System) and UTF-T character encoding schemes. For the tool usage guide, see [README.md](README.md).

## Background

Source code files (`.bc` extension) from Infor LN/Baan ERP systems are stored in TSS encoding. When these files are read directly as ASCII/UTF-8, non-ASCII characters appear as garbage text (e.g. `���؛�־�`) because:

- ASCII characters (`0x00`-`0x7F`) pass through directly and display normally
- Chinese characters use a four-byte UTF-T encoding that requires a specific algorithm to decode correctly into Unicode
- Other non-ASCII characters may use single-byte encodings such as line drawing or ISO 8859

---

## TSS Encoding Specification

### Encoding Classification Overview

```
┌──────────────────────────────────────────────────────────────────┐
│                        TSS Encoding                              │
├───────────────────────┬──────────────────────────────────────────┤
│  Single-byte (1 Byte) │        Multi-byte (4 Bytes)              │
│    byte ≠ 0x9B        │          byte[0] = 0x9B                  │
├───────────────────────┼──────────────────────────────────────────┤
│ 0x00-0x7F  ASCII      │ 9B 21 pp qq   JPN Fullwidth (JIS X 0208)│
│ 0x80-0x8A  Line Draw  │ 9B 23 21 pp   JPN Halfwidth (JIS X 0201)│
│ 0x8B-0x9A  Code Feat. │ 9B 25 pp qq   Simplified Chinese (GB)   │
│ 0x9C-0x9E  Reserved   │ 9B 27 pp qq   Traditional Chinese (Big5)│
│ 0x9F       Euro Sign  │ 9B 31 pp qq   Korean Wansung (KS X 1001)│
│ 0xA0-0xFF  ISO 8859   │ 9B 32 pp qq   Korean Johab               │
│                        │ 9B 9C 9D nn   Windows Code Page         │
│                        │ 9B BC-FF pp qq  UTF-T (Unicode)  ★      │
└───────────────────────┴──────────────────────────────────────────┘
```

### Unicode Mode

When the system is running in Unicode mode, TSS encoding is simplified to two categories:

| Range | Encoding Type | Notes |
|------|---------------|-------|
| `0x00` - `0x9A` | Single-byte ASCII / Line Drawing / Code Features | ASCII is the vast majority |
| `9B BC` - `9B FF` | Four-byte UTF-T | All non-ASCII Unicode characters |

This eliminates encoding ambiguity and aliasing issues.

---

## UTF-T Encoding Algorithm

UTF-T is Infor's proprietary Unicode encoding scheme used to represent Unicode characters within a TSS stream.

### Single-byte UTF-T (U+0000 - U+007F)

ASCII characters are represented directly by their corresponding byte value — no conversion needed:

```
U+0041 ('A') → 0x41
```

### Four-byte UTF-T (U+0080 - U+10FFFF)

The Unicode code point `U+XXXXXX` is first offset by `0x0F0000`, then the resulting 21 bits are split into 7-7-7 groups and embedded into four bytes:

```
Original code point:    U+XXXXXX  (21 bits: b_20 ... b_0)
After offset:           c = U+XXXXXX + 0x0F0000  (21 bits: c_20 ... c_0)

┌─────────┬──────────────┬──────────────┬──────────────┐
│ Byte 1  │   Byte 2     │   Byte 3     │   Byte 4     │
│  0x9B   │ 1 c20..c14   │ 1 c13..c7    │ 1 c6..c0     │
│ Fixed   │ (0xBC-0xFF)  │              │              │
└─────────┴──────────────┴──────────────┴──────────────┘
```

### Decoding Formula

```
c  = ((b2 & 0x7F) << 14) | ((b3 & 0x7F) << 7) | (b4 & 0x7F)
cp = c - 0x0F0000
```

### Encoding Formula

```
c  = cp + 0x0F0000
b2 = 0x80 | ((c >> 14) & 0x7F)
b3 = 0x80 | ((c >> 7) & 0x7F)
b4 = 0x80 | (c & 0x7F)
output: [0x9B, b2, b3, b4]
```

### Decoding Examples

| Input (Hex) | Intermediate c | c - 0x0F0000 | Output |
|-------------|----------------|--------------|--------|
| `9B BC 81 E7` | `0x0F00E7` | `U+00E7` | ç |
| `9B BC C1 AC` | `0x0F20AC` | `U+20AC` | € |
| `9B C3 A2 9E` | `0x10D11E` | `U+01D11E` | 𝄞 |
| `9B BD 9D D8` | `0x13ED8` | `U+4ED8` | 付 |
| `9B BD D6 BE` | `0x13B3E` | `U+6B3E` | 款 |

---

## Design Decisions

### Unicode mode as default

Virtually all non-ASCII characters in `.bc` files use UTF-T encoding (range `9B BC-FF`), so the decoder prioritizes that path.

### Placeholder markers for unknown sequences

When a sequence cannot be resolved under the current locale (e.g. `9B 9C 9D nn`), the tool outputs a `[TSS:...]` marker rather than silently discarding bytes — no information loss.

### Configurable locale charset

The single-byte `0xA0-0xFF` range depends on the ISO 8859 subset; `--charset` supports different locale configurations.

### Built-in statistics

`--stats` outputs per-encoding-type counts for verification and debugging.

---

## Real-world Decoding Example

### Input (TSS-encoded .bc file hex dump)

```
00000080: 9b bd 9d d8 9b bd d6 be 9b bd c7 a5 9b bd a7 e3  .付款接口....口.
00000090: 9b bd b2 84 9b bd e8 86 9b be 9f c7 9b be 9a a6  .处理过账....
```

### Output (decoded UTF-8 text)

```
|* apprv8510m000-付款接口处理过账
|* Main table apprv810 批量付款OA接口表头
|**20241014 developer    付款申请单行事务处理金额赋值银行实际付款金额
```

---

## References

- Baan/Infor LN TSS Encoding Specification
- Baan/Infor LN UTF-T Encoding Specification
- [Unicode BMP (U+0000-U+FFFF)](https://en.wikipedia.org/wiki/Plane_(Unicode)#Basic_Multilingual_Plane)
- [Unicode Supplementary Characters (U+10000-U+10FFFF)](https://en.wikipedia.org/wiki/Plane_(Unicode)#Supplementary_Multilingual_Plane)
