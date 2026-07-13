package tss

import (
	"fmt"
	"strings"
)

// ============================================================================
// TSS 解码器
//
// 将 TSS 编码的字节流解码为 UTF-8 字符串。
// ============================================================================

// Decoder 将 TSS 编码字节解码为 UTF-8 字符串。
type Decoder struct {
	Charset string // ISO 8859 字符集名称，默认 "windows-1252"
	Stats   Stats  // 解码统计
}

// NewDecoder 创建一个新的 Decoder 实例。
func NewDecoder() *Decoder {
	return &Decoder{
		Charset: "windows-1252",
	}
}

// SetCharset 设置解码 ISO 8859 单字节区域时使用的字符集。
func (d *Decoder) SetCharset(charset string) {
	d.Charset = charset
}

// Decode 将 TSS 编码的字节数据解码为 UTF-8 字符串。
func (d *Decoder) Decode(data []byte) (string, error) {
	var buf strings.Builder
	buf.Grow(len(data))

	i := 0
	n := len(data)

	for i < n {
		b := data[i]

		switch {
		case IsASCII(b):
			buf.WriteByte(b)
			d.Stats.ASCII++
			i++

		case IsLineDrawing(b):
			if r, ok := GetLineDrawingUnicode(b); ok {
				buf.WriteRune(r)
			} else {
				buf.WriteString(fmt.Sprintf("[LD:%02X]", b))
			}
			d.Stats.LineDrawing++
			i++

		case IsCodeFeature(b):
			buf.WriteString(fmt.Sprintf("[CF:%02X]", b))
			d.Stats.CodeFeature++
			i++

		case b == TSSLeadByte:
			if i+3 < n {
				b2, b3, b4 := data[i+1], data[i+2], data[i+3]
				d.decodeMultibyte(&buf, b2, b3, b4)
				i += 4
			} else {
				buf.WriteString(fmt.Sprintf("\\x%02X", b))
				d.Stats.Incomplete++
				i++
			}

		case IsReserved(b):
			buf.WriteString(fmt.Sprintf("[RES:%02X]", b))
			d.Stats.Reserved++
			i++

		case IsEuro(b):
			buf.WriteRune(EuroSign)
			d.Stats.ISOSingle++
			i++

		case IsISO8859Single(b):
			r := decodeISO8859(b, d.Charset)
			buf.WriteRune(r)
			d.Stats.ISOSingle++
			i++

		default:
			buf.WriteString(fmt.Sprintf("\\x%02X", b))
			i++
		}
	}

	return buf.String(), nil
}

// decodeMultibyte 解码四字节 TSS 序列。
func (d *Decoder) decodeMultibyte(buf *strings.Builder, b2, b3, b4 byte) {
	seq := fmt.Sprintf("9B %02X %02X %02X", b2, b3, b4)

	// UTF-T: 第二字节在 0xBC-0xFF 范围
	if IsUTFTSecond(b2) {
		cp := DecodeUTFT(b2, b3, b4)
		if cp >= 0 {
			buf.WriteRune(cp)
		} else {
			buf.WriteString(fmt.Sprintf("[UTFT:INVALID:%s]", seq))
		}
		if IsUTFTBMP(b2) {
			d.Stats.UTFTBMP++
		} else {
			d.Stats.UTFTSupp++
		}
		return
	}

	switch b2 {
	case 0x21: // 日文全角 JIS X 0208
		r := decodeJISX0208(b3, b4)
		buf.WriteRune(r)
		d.Stats.JISX0208++

	case 0x23: // 日文半角 JIS X 0201
		r := decodeJISX0201(b4)
		buf.WriteRune(r)
		d.Stats.JISX0201++

	case 0x25: // 简体中文 GB2312
		if r, ok := decodeGB2312(b3, b4); ok {
			buf.WriteRune(r)
			d.Stats.GB2312++
		} else {
			buf.WriteString(fmt.Sprintf("[GB:%02X%02X]", b3, b4))
			d.Stats.OtherMulti++
		}

	case 0x27: // 繁体中文 Big5
		if r, ok := decodeBig5(b3, b4); ok {
			buf.WriteRune(r)
			d.Stats.Big5++
		} else {
			buf.WriteString(fmt.Sprintf("[BIG5:%02X%02X]", b3, b4))
			d.Stats.OtherMulti++
		}

	case 0x31: // 韩文 Wansung KS X 1001
		r := decodeWansung(b3, b4)
		buf.WriteRune(r)
		d.Stats.Wansung++

	case 0x32: // 韩文 Johab
		r := decodeJohab(b3, b4)
		buf.WriteRune(r)
		d.Stats.Johab++

	case 0x9C: // Windows Code Page
		if b3 == 0x9D {
			buf.WriteString(fmt.Sprintf("[CP-CHAR:%02X]", b4+0x40))
			d.Stats.WinCP++
		} else {
			buf.WriteString(fmt.Sprintf("[TSS:%s]", seq))
			d.Stats.OtherMulti++
		}

	default:
		buf.WriteString(fmt.Sprintf("[TSS:%s]", seq))
		d.Stats.OtherMulti++
	}
}

// decodeISO8859 将 ISO 8859 单字节解码为 Unicode。
func decodeISO8859(b byte, charset string) rune {
	decoded := decodeSingleByte(b, charset)
	if decoded >= 0 {
		return decoded
	}
	return rune(b)
}
