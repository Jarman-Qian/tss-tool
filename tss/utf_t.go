package tss

// ============================================================================
// UTF-T 编解码核心算法
//
// UTF-T 是 Infor 私有的 Unicode 编码方案，用于在 TSS 流中编码 Unicode 字符。
//
// 解码公式:
//
//	c  = ((b2 & 0x7F) << 14) | ((b3 & 0x7F) << 7) | (b4 & 0x7F)
//	cp = c - 0x0F0000
//
// 编码公式:
//
//	c  = cp + 0x0F0000
//	b2 = 0x80 | ((c >> 14) & 0x7F)
//	b3 = 0x80 | ((c >> 7) & 0x7F)
//	b4 = 0x80 | (c & 0x7F)
//
// 参考: UTF-T-Encoding.txt
// ============================================================================

const (
	utftOffset   = 0x0F0000 // Unicode 码点偏移量
	utftLeadByte = 0x9B     // 四字节序列的引导字节
	utftSecondMin = 0xBC    // 第二字节最小值 (BMP 非 ASCII)
	utftSecondMax = 0xFF    // 第二字节最大值
	utftBMPMax    = 0xBF    // BMP 范围的第二字节最大值
)

// DecodeUTFT 将 4 字节 UTF-T 序列的后三个字节解码为 Unicode 码点。
//
// 参数:
//   - b2: 第二字节 (0xBC-0xFF)
//   - b3: 第三字节
//   - b4: 第四字节
//
// 返回 Unicode 码点 (0x0080-0x10FFFF)，无效输入返回 -1。
func DecodeUTFT(b2, b3, b4 byte) rune {
	// 提取各自的 7 位 c 组
	c14 := int(b2) & 0x7F // c_20..c_14 (7 bits)
	c7 := int(b3) & 0x7F  // c_13..c_7  (7 bits)
	c0 := int(b4) & 0x7F  // c_6..c_0   (7 bits)

	// 组合 21 位 c 值
	c := (c14 << 14) | (c7 << 7) | c0

	// 减去偏移量得到 Unicode 码点
	cp := c - utftOffset

	if cp < 0x0080 || cp > 0x10FFFF {
		return -1
	}

	return rune(cp)
}

// EncodeUTFT 将 Unicode 码点编码为 4 字节 UTF-T 序列。
//
// ASCII 码点 (0x0000-0x007F) 不应调用此函数 —— 编码器应输出单字节。
//
// 参数:
//   - cp: Unicode 码点 (0x0080-0x10FFFF)
//
// 返回 [0x9B, b2, b3, b4]，无效输入返回零值。
func EncodeUTFT(cp rune) [4]byte {
	if cp < 0x0080 || cp > 0x10FFFF {
		return [4]byte{}
	}

	// 加上偏移量
	c := int(cp) + utftOffset

	b2 := byte(0x80 | ((c >> 14) & 0x7F))
	b3 := byte(0x80 | ((c >> 7) & 0x7F))
	b4 := byte(0x80 | (c & 0x7F))

	return [4]byte{utftLeadByte, b2, b3, b4}
}

// IsUTFTLead 判断字节是否为 UTF-T 引导字节 (0x9B)。
func IsUTFTLead(b byte) bool {
	return b == utftLeadByte
}

// IsUTFTSecond 判断第二字节是否在 UTF-T 范围内 (0xBC-0xFF)。
func IsUTFTSecond(b2 byte) bool {
	return b2 >= utftSecondMin && b2 <= utftSecondMax
}

// IsUTFTBMP 判断第二字节是否在 BMP 范围内 (0xBC-0xBF)。
func IsUTFTBMP(b2 byte) bool {
	return b2 >= utftSecondMin && b2 <= utftBMPMax
}
