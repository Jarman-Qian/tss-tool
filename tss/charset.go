package tss

// ============================================================================
// TSS 特殊字符映射表
//
// 包含:
//   - 线条绘制字符 (0x80-0x8A) ↔ Unicode Box Drawing
//   - 代码特性标记 (0x8B-0x9A)
//   - 欧元符号 (0x9F)
//   - ISO 8859 单字节区域 (0xA0-0xFF)
// ============================================================================

// LineDrawingToUnicode 将 TSS 线条绘制字节映射到 Unicode Box Drawing 字符。
// TSS 0x80-0x8A 对应 Baan/Infor LN 终端中使用的线条绘制字符。
var LineDrawingToUnicode = map[byte]rune{
	0x80: '│', // │ BOX DRAWINGS LIGHT VERTICAL
	0x81: '─', // ─ BOX DRAWINGS LIGHT HORIZONTAL
	0x82: '┌', // ┌ BOX DRAWINGS LIGHT DOWN AND RIGHT
	0x83: '┐', // ┐ BOX DRAWINGS LIGHT DOWN AND LEFT
	0x84: '└', // └ BOX DRAWINGS LIGHT UP AND RIGHT
	0x85: '┘', // ┘ BOX DRAWINGS LIGHT UP AND LEFT
	0x86: '├', // ├ BOX DRAWINGS LIGHT VERTICAL AND RIGHT
	0x87: '┤', // ┤ BOX DRAWINGS LIGHT VERTICAL AND LEFT
	0x88: '┬', // ┬ BOX DRAWINGS LIGHT DOWN AND HORIZONTAL
	0x89: '┴', // ┴ BOX DRAWINGS LIGHT UP AND HORIZONTAL
	0x8A: '┼', // ┼ BOX DRAWINGS LIGHT VERTICAL AND HORIZONTAL
}

// UnicodeToLineDrawing 将 Unicode Box Drawing 字符映射回 TSS 线条绘制字节。
// 在 init() 中由 LineDrawingToUnicode 自动生成。
var UnicodeToLineDrawing map[rune]byte

// 单字节 TSS 范围常量
const (
	TSSMinASCII       = 0x00 // ASCII 范围起始
	TSSMaxASCII       = 0x7F // ASCII 范围结束
	TSSMinLineDraw    = 0x80 // 线条绘制起始
	TSSMaxLineDraw    = 0x8A // 线条绘制结束
	TSSMinCodeFeature = 0x8B // 代码特性起始
	TSSMaxCodeFeature = 0x9A // 代码特性结束
	TSSLeadByte       = 0x9B // 四字节序列引导字节
	TSSMinReserved    = 0x9C // 保留区间起始
	TSSMaxReserved    = 0x9E // 保留区间结束
	TSSEuro           = 0x9F // 欧元符号 (西里尔语境)
	TSSMinISO8859     = 0xA0 // ISO 8859 单字节起始
	TSSMaxISO8859     = 0xFF // ISO 8859 单字节结束
)

// EuroSign 欧元符号的 Unicode 表示。
const EuroSign = '€'

// IsASCII 判断字节是否为 ASCII 范围 (0x00-0x7F)。
func IsASCII(b byte) bool {
	return b <= TSSMaxASCII
}

// IsLineDrawing 判断字节是否为线条绘制字符 (0x80-0x8A)。
func IsLineDrawing(b byte) bool {
	return b >= TSSMinLineDraw && b <= TSSMaxLineDraw
}

// IsCodeFeature 判断字节是否为代码特性标记 (0x8B-0x9A)。
func IsCodeFeature(b byte) bool {
	return b >= TSSMinCodeFeature && b <= TSSMaxCodeFeature
}

// IsReserved 判断字节是否在保留区间 (0x9C-0x9E)。
func IsReserved(b byte) bool {
	return b >= TSSMinReserved && b <= TSSMaxReserved
}

// IsEuro 判断字节是否为欧元符号 (0x9F)。
func IsEuro(b byte) bool {
	return b == TSSEuro
}

// IsISO8859Single 判断字节是否为 ISO 8859 单字节 (0xA0-0xFF)。
func IsISO8859Single(b byte) bool {
	return b >= TSSMinISO8859 && b <= TSSMaxISO8859
}

// GetLineDrawingUnicode 获取线条绘制字节对应的 Unicode 字符。
// 如果字节不是有效的线条绘制字符，返回 (0, false)。
func GetLineDrawingUnicode(b byte) (rune, bool) {
	r, ok := LineDrawingToUnicode[b]
	return r, ok
}

// GetLineDrawingByte 获取 Unicode Box Drawing 字符对应的 TSS 字节。
// 如果字符无对应映射，返回 (0, false)。
func GetLineDrawingByte(r rune) (byte, bool) {
	b, ok := UnicodeToLineDrawing[r]
	return b, ok
}

func init() {
	// 生成反向映射: Unicode → TSS 线条绘制字节
	UnicodeToLineDrawing = make(map[rune]byte, len(LineDrawingToUnicode))
	for b, r := range LineDrawingToUnicode {
		UnicodeToLineDrawing[r] = b
	}
}
