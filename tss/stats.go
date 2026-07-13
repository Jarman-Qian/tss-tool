package tss

// ============================================================================
// 编解码统计信息
// ============================================================================

// Stats 记录编解码过程中的统计信息。
type Stats struct {
	ASCII       int // ASCII 字符 (0x00-0x7F)
	LineDrawing int // 线条绘制字符 (0x80-0x8A)
	CodeFeature int // 代码特性标记 (0x8B-0x9A)
	UTFTBMP     int // UTF-T BMP 字符 (9B BC-BF)
	UTFTSupp    int // UTF-T 补充字符 (9B C0-FF)
	GB2312      int // 简体中文 (9B 25)
	Big5        int // 繁体中文 (9B 27)
	JISX0208    int // 日文全角 (9B 21)
	JISX0201    int // 日文半角 (9B 23 21)
	Wansung     int // 韩文 Wansung (9B 31)
	Johab       int // 韩文 Johab (9B 32)
	WinCP       int // Windows Code Page (9B 9C 9D)
	ISOSingle   int // ISO 8859 单字节 (0xA0-0xFF)
	Reserved    int // 保留字节 (0x9C-0x9E)
	OtherMulti  int // 其他多字节序列
	Incomplete  int // 不完整序列
}

// Total 返回处理的总字符数。
func (s *Stats) Total() int {
	return s.ASCII + s.LineDrawing + s.CodeFeature + s.UTFTBMP +
		s.UTFTSupp + s.GB2312 + s.Big5 + s.JISX0208 + s.JISX0201 +
		s.Wansung + s.Johab + s.WinCP + s.ISOSingle + s.Reserved +
		s.OtherMulti + s.Incomplete
}

// Merge 合并另一个统计信息到此统计。
func (s *Stats) Merge(other *Stats) {
	s.ASCII += other.ASCII
	s.LineDrawing += other.LineDrawing
	s.CodeFeature += other.CodeFeature
	s.UTFTBMP += other.UTFTBMP
	s.UTFTSupp += other.UTFTSupp
	s.GB2312 += other.GB2312
	s.Big5 += other.Big5
	s.JISX0208 += other.JISX0208
	s.JISX0201 += other.JISX0201
	s.Wansung += other.Wansung
	s.Johab += other.Johab
	s.WinCP += other.WinCP
	s.ISOSingle += other.ISOSingle
	s.Reserved += other.Reserved
	s.OtherMulti += other.OtherMulti
	s.Incomplete += other.Incomplete
}
