package tss

import (
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// ============================================================================
// 多字节 TSS 序列解码/编码（非 UTF-T）
//
// TSS 中存储的字节对 (pp, qq) 需要或上 0x80 形成标准 EUC 编码字节，
// 然后使用对应的字符编码器进行转换。
// ============================================================================

// ---------------------------------------------------------------------------
// 简体中文 GBK (9B 25 pp qq)
// GBK 是 GB2312 的超集，兼容所有 GB2312 码点。
// ---------------------------------------------------------------------------

func decodeGB2312(b3, b4 byte) (rune, bool) {
	dec := simplifiedchinese.GBK.NewDecoder()
	src := []byte{b3 | 0x80, b4 | 0x80}
	result, err := dec.Bytes(src)
	if err != nil || len(result) == 0 {
		return 0, false
	}
	r, _ := utf8.DecodeRune(result)
	if r == utf8.RuneError {
		return 0, false
	}
	return r, true
}

func tryEncodeGB2312(r rune) ([2]byte, bool) {
	enc := simplifiedchinese.GBK.NewEncoder()
	src := []byte(string(r))
	result, err := enc.Bytes(src)
	if err != nil || len(result) < 2 {
		return [2]byte{}, false
	}
	return [2]byte{result[0] & 0x7F, result[1] & 0x7F}, true
}

// ---------------------------------------------------------------------------
// 繁体中文 Big5 (9B 27 pp qq)
// ---------------------------------------------------------------------------

func decodeBig5(b3, b4 byte) (rune, bool) {
	dec := traditionalchinese.Big5.NewDecoder()
	src := []byte{b3 | 0x80, b4 | 0x80}
	result, err := dec.Bytes(src)
	if err != nil || len(result) == 0 {
		return 0, false
	}
	r, _ := utf8.DecodeRune(result)
	if r == utf8.RuneError {
		return 0, false
	}
	return r, true
}

func tryEncodeBig5(r rune) ([2]byte, bool) {
	enc := traditionalchinese.Big5.NewEncoder()
	src := []byte(string(r))
	result, err := enc.Bytes(src)
	if err != nil || len(result) < 2 {
		return [2]byte{}, false
	}
	return [2]byte{result[0] & 0x7F, result[1] & 0x7F}, true
}

// ---------------------------------------------------------------------------
// 日文全角 JIS X 0208 / EUC-JP (9B 21 pp qq)
// ---------------------------------------------------------------------------

func decodeJISX0208(b3, b4 byte) rune {
	dec := japanese.EUCJP.NewDecoder()
	src := []byte{b3 | 0x80, b4 | 0x80}
	result, err := dec.Bytes(src)
	if err != nil || len(result) == 0 {
		return utf8.RuneError
	}
	r, _ := utf8.DecodeRune(result)
	return r
}

func tryEncodeEUCJP(r rune) ([2]byte, bool) {
	enc := japanese.EUCJP.NewEncoder()
	src := []byte(string(r))
	result, err := enc.Bytes(src)
	if err != nil || len(result) < 2 {
		return [2]byte{}, false
	}
	return [2]byte{result[0] & 0x7F, result[1] & 0x7F}, true
}

// ---------------------------------------------------------------------------
// 日文半角 JIS X 0201 (9B 23 21 pp)
// ---------------------------------------------------------------------------

func decodeJISX0201(b4 byte) rune {
	jisByte := b4 | 0x80
	if jisByte < 0xA1 || jisByte > 0xDF {
		return utf8.RuneError
	}
	dec := japanese.EUCJP.NewDecoder()
	src := []byte{jisByte}
	result, err := dec.Bytes(src)
	if err != nil || len(result) == 0 {
		return utf8.RuneError
	}
	r, _ := utf8.DecodeRune(result)
	return r
}

// ---------------------------------------------------------------------------
// 韩文 Wansung KS X 1001 / EUC-KR (9B 31 pp qq)
// ---------------------------------------------------------------------------

func decodeWansung(b3, b4 byte) rune {
	dec := korean.EUCKR.NewDecoder()
	src := []byte{b3 | 0x80, b4 | 0x80}
	result, err := dec.Bytes(src)
	if err != nil || len(result) == 0 {
		return utf8.RuneError
	}
	r, _ := utf8.DecodeRune(result)
	return r
}

func tryEncodeEUCKR(r rune) ([2]byte, bool) {
	enc := korean.EUCKR.NewEncoder()
	src := []byte(string(r))
	result, err := enc.Bytes(src)
	if err != nil || len(result) < 2 {
		return [2]byte{}, false
	}
	return [2]byte{result[0] & 0x7F, result[1] & 0x7F}, true
}

// ---------------------------------------------------------------------------
// 韩文 Johab (9B 32 pp qq)
// ---------------------------------------------------------------------------

func decodeJohab(b3, b4 byte) rune {
	// golang.org/x/text 不直接支持 Johab，使用 EUC-KR 作为近似
	dec := korean.EUCKR.NewDecoder()
	src := []byte{b3 | 0x80, b4 | 0x80}
	result, err := dec.Bytes(src)
	if err != nil || len(result) == 0 {
		return utf8.RuneError
	}
	r, _ := utf8.DecodeRune(result)
	return r
}

// ---------------------------------------------------------------------------
// ISO 8859 单字节编解码
// ---------------------------------------------------------------------------

// decodeSingleByte 将单字节从指定字符集解码为 Unicode。
// ISO 8859-1 的前 256 个码点与 Unicode 一致，直接映射。
func decodeSingleByte(b byte, charset string) rune {
	if b >= 0xA0 {
		return rune(b)
	}
	return rune(b)
}

// encodeToSingleByte 将 Unicode 码点编码为单字节。
// 仅处理 Latin-1 补充区 (0xA0-0xFF)。
func encodeToSingleByte(r rune, charset string) (byte, bool) {
	if r >= 0xA0 && r <= 0xFF {
		return byte(r), true
	}
	return 0, false
}
