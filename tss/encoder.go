package tss

import (
	"fmt"
	"strings"
)

// ============================================================================
// TSS 编码器
//
// 将 UTF-8 字符串编码为 TSS 字节流。
// ============================================================================

// EncodeMode 定义编码模式。
type EncodeMode int

const (
	// UnicodeMode: 非 ASCII 字符一律使用 UTF-T 编码。
	UnicodeMode EncodeMode = iota

	// LegacyLocale: 根据 locale 优先使用区域特定编码。
	LegacyLocale
)

// Locale 定义 legacy 编码模式的区域。
type Locale string

const (
	LocaleNone     Locale = ""
	LocaleCJK      Locale = "cjk"
	LocaleLatin    Locale = "latin"
	LocaleGreek    Locale = "greek"
	LocaleCyrillic Locale = "cyrillic"
	LocaleArabic   Locale = "arabic"
)

// Encoder 将 UTF-8 文本编码为 TSS 字节流。
type Encoder struct {
	Mode   EncodeMode
	Locale Locale
	Stats  Stats
}

// NewEncoder 创建一个使用 UnicodeMode 的新 Encoder 实例。
func NewEncoder() *Encoder {
	return &Encoder{
		Mode:   UnicodeMode,
		Locale: LocaleNone,
	}
}

// SetMode 设置编码模式和 locale。
func (e *Encoder) SetMode(mode EncodeMode, locale Locale) {
	e.Mode = mode
	e.Locale = locale
}

// Encode 将 UTF-8 字符串编码为 TSS 字节流。
func (e *Encoder) Encode(text string) ([]byte, error) {
	buf := make([]byte, 0, len(text)*2)

	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		switch {
		case r <= 0x007F:
			// ASCII 单字节
			buf = append(buf, byte(r))
			e.Stats.ASCII++

		case r == EuroSign:
			if e.Mode == LegacyLocale && e.Locale == LocaleCyrillic {
				buf = append(buf, TSSEuro)
				e.Stats.ISOSingle++
			} else {
				seq := EncodeUTFT(r)
				buf = append(buf, seq[:]...)
				e.incUTFTStat(r)
			}

		default:
			encoded := false

			// 尝试线条绘制反向映射
			if ldByte, ok := GetLineDrawingByte(r); ok {
				buf = append(buf, ldByte)
				e.Stats.LineDrawing++
				encoded = true
			}

			// Legacy 模式: 尝试 locale 编码
			if !encoded && e.Mode == LegacyLocale {
				encoded = e.tryLegacyEncode(&buf, r)
			}

			// 默认: UTF-T 编码
			if !encoded {
				seq := EncodeUTFT(r)
				if seq == [4]byte{} {
					return nil, fmt.Errorf("cannot encode U+%04X", r)
				}
				buf = append(buf, seq[:]...)
				e.incUTFTStat(r)
			}
		}
	}

	return buf, nil
}

func (e *Encoder) incUTFTStat(r rune) {
	if r <= 0xFFFF {
		e.Stats.UTFTBMP++
	} else {
		e.Stats.UTFTSupp++
	}
}

// tryLegacyEncode 尝试使用 legacy locale 特定编码。
func (e *Encoder) tryLegacyEncode(buf *[]byte, r rune) bool {
	charset := localeToCharset(e.Locale)

	// ISO 8859 单字节编码
	if e.Locale == LocaleLatin || e.Locale == LocaleGreek || e.Locale == LocaleCyrillic || e.Locale == LocaleArabic {
		if b, ok := encodeToSingleByte(r, charset); ok {
			*buf = append(*buf, b)
			e.Stats.ISOSingle++
			return true
		}
	}

	// CJK 编码
	if e.Locale == LocaleCJK {
		if b, ok := tryEncodeGB2312(r); ok {
			*buf = append(*buf, 0x9B, 0x25, b[0], b[1])
			e.Stats.GB2312++
			return true
		}
		if b, ok := tryEncodeBig5(r); ok {
			*buf = append(*buf, 0x9B, 0x27, b[0], b[1])
			e.Stats.Big5++
			return true
		}
		if b, ok := tryEncodeEUCJP(r); ok {
			*buf = append(*buf, 0x9B, 0x21, b[0], b[1])
			e.Stats.JISX0208++
			return true
		}
		if b, ok := tryEncodeEUCKR(r); ok {
			*buf = append(*buf, 0x9B, 0x31, b[0], b[1])
			e.Stats.Wansung++
			return true
		}
	}

	return false
}

func localeToCharset(locale Locale) string {
	switch locale {
	case LocaleLatin:
		return "windows-1252"
	case LocaleGreek:
		return "iso-8859-7"
	case LocaleCyrillic:
		return "iso-8859-5"
	case LocaleArabic:
		return "iso-8859-6"
	default:
		return "windows-1252"
	}
}

// Report 返回统计信息的多行文本报告。
func (s *Stats) Report() string {
	var sb strings.Builder

	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString("TSS Encode/Decode Statistics\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	fmt.Fprintf(&sb, "  Total chars processed:  %8d\n", s.Total())
	sb.WriteString("\n")
	sb.WriteString("  Single-byte:\n")
	fmt.Fprintf(&sb, "    ASCII (0x00-0x7F):     %8d\n", s.ASCII)
	fmt.Fprintf(&sb, "    Line Drawing (0x80-0x8A):%8d\n", s.LineDrawing)
	fmt.Fprintf(&sb, "    Code Feature (0x8B-0x9A):%8d\n", s.CodeFeature)
	fmt.Fprintf(&sb, "    Reserved (0x9C-0x9E):   %8d\n", s.Reserved)
	fmt.Fprintf(&sb, "    ISO 8859  (0xA0-0xFF):  %8d\n", s.ISOSingle)
	sb.WriteString("\n")
	sb.WriteString("  Multi-byte (UTF-T):\n")
	fmt.Fprintf(&sb, "    BMP  (9B BC-BF):       %8d\n", s.UTFTBMP)
	fmt.Fprintf(&sb, "    Supplementary (9B C0-FF):%8d\n", s.UTFTSupp)
	sb.WriteString("\n")
	sb.WriteString("  Multi-byte (Other):\n")
	fmt.Fprintf(&sb, "    GB2312 (9B 25):         %8d\n", s.GB2312)
	fmt.Fprintf(&sb, "    Big5 (9B 27):           %8d\n", s.Big5)
	fmt.Fprintf(&sb, "    JIS X 0208 (9B 21):     %8d\n", s.JISX0208)
	fmt.Fprintf(&sb, "    JIS X 0201 (9B 23 21):  %8d\n", s.JISX0201)
	fmt.Fprintf(&sb, "    Wansung (9B 31):        %8d\n", s.Wansung)
	fmt.Fprintf(&sb, "    Johab (9B 32):          %8d\n", s.Johab)
	fmt.Fprintf(&sb, "    Win CP (9B 9C 9D):      %8d\n", s.WinCP)
	fmt.Fprintf(&sb, "    Other/Unknown:          %8d\n", s.OtherMulti)
	sb.WriteString("\n")
	fmt.Fprintf(&sb, "  Incomplete seqs:         %8d\n", s.Incomplete)
	sb.WriteString(strings.Repeat("=", 60) + "\n")

	return sb.String()
}
