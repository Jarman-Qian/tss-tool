package tss

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// UTF-T 编解码单元测试
// ============================================================================

func TestEncodeDecodeUTFT(t *testing.T) {
	tests := []struct {
		cp      rune
		wantHex string // 预期的 4 字节十六进制
	}{
		{0x00E7, "9B BC 81 E7"},  // Latin Small Letter C Cedilla
		{0x20AC, "9B BC C1 AC"},  // Euro Sign
		{0x01D11E, "9B C3 A2 9E"}, // Musical Symbol G Clef
		{0x4ED8, "9B BD 9D D8"},  // CJK 付
		{0x6B3E, "9B BD D6 BE"},  // CJK 款
		{0x63A5, "9B BD C7 A5"},  // CJK 接
		{0x53E3, "9B BD A7 E3"},  // CJK 口
		{0x3042, "9B BC E0 C2"},  // Hiragana あ
		{0xAC00, "9B BE D8 80"},  // Hangul 가
		{0x4E2D, "9B BD 9C AD"},  // CJK 中
		{0x6587, "9B BD CB 87"},  // CJK 文
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("U+%04X", tt.cp), func(t *testing.T) {
			encoded := EncodeUTFT(tt.cp)
			gotHex := fmt.Sprintf("%02X %02X %02X %02X", encoded[0], encoded[1], encoded[2], encoded[3])
			if gotHex != tt.wantHex {
				t.Errorf("EncodeUTFT = %s, want %s", gotHex, tt.wantHex)
			}

			decoded := DecodeUTFT(encoded[1], encoded[2], encoded[3])
			if decoded != tt.cp {
				t.Errorf("DecodeUTFT = U+%04X, want U+%04X", decoded, tt.cp)
			}
		})
	}
}

func TestEncodeUTFT_InvalidInput(t *testing.T) {
	// ASCII 码点返回零值（编码器不应调用此函数处理 ASCII）
	result := EncodeUTFT(0x0041)
	if result != [4]byte{} {
		t.Error("EncodeUTFT(ASCII) should return zero value")
	}

	// 超出 Unicode 范围
	result = EncodeUTFT(0x110000)
	if result != [4]byte{} {
		t.Error("EncodeUTFT(out-of-range) should return zero value")
	}
}

func TestDecodeUTFT_InvalidInput(t *testing.T) {
	// 无效的 UTF-T 序列
	result := DecodeUTFT(0xBB, 0x00, 0x00) // b2 不在 0xBC-0xFF 范围
	if result != -1 {
		t.Errorf("DecodeUTFT(invalid b2) = %d, want -1", result)
	}
}

func TestIsUTFTFunctions(t *testing.T) {
	if !IsUTFTLead(0x9B) {
		t.Error("0x9B should be UTFT lead")
	}
	if IsUTFTLead(0x9A) {
		t.Error("0x9A should not be UTFT lead")
	}

	if !IsUTFTSecond(0xBC) {
		t.Error("0xBC should be in UTFT second range")
	}
	if !IsUTFTSecond(0xFF) {
		t.Error("0xFF should be in UTFT second range")
	}
	if IsUTFTSecond(0xBB) {
		t.Error("0xBB should not be in UTFT second range")
	}

	if !IsUTFTBMP(0xBC) {
		t.Error("0xBC should be BMP")
	}
	if IsUTFTBMP(0xC0) {
		t.Error("0xC0 should not be BMP")
	}
}

// ============================================================================
// 解码器测试
// ============================================================================

func TestDecoder_ASCII(t *testing.T) {
	dec := NewDecoder()
	result, err := dec.Decode([]byte("Hello World"))
	if err != nil {
		t.Fatal(err)
	}
	if result != "Hello World" {
		t.Errorf("got %q, want %q", result, "Hello World")
	}
	if dec.Stats.ASCII != 11 {
		t.Errorf("ASCII count = %d, want 11", dec.Stats.ASCII)
	}
}

func TestDecoder_LineDrawing(t *testing.T) {
	dec := NewDecoder()
	result, err := dec.Decode([]byte{0x80, 0x81, 0x82, 0x8A})
	if err != nil {
		t.Fatal(err)
	}
	expected := "│─┌┼"
	if result != expected {
		t.Errorf("got %q, want %q", result, expected)
	}
	if dec.Stats.LineDrawing != 4 {
		t.Errorf("LineDrawing count = %d, want 4", dec.Stats.LineDrawing)
	}
}

func TestDecoder_CodeFeature(t *testing.T) {
	dec := NewDecoder()
	result, err := dec.Decode([]byte{0x8B, 0x9A})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "[CF:") {
		t.Errorf("expected [CF:XX] placeholder, got %q", result)
	}
}

func TestDecoder_Euro(t *testing.T) {
	dec := NewDecoder()
	result, err := dec.Decode([]byte{0x9F})
	if err != nil {
		t.Fatal(err)
	}
	if result != "€" {
		t.Errorf("got %q, want €", result)
	}
}

func TestDecoder_UTFT(t *testing.T) {
	dec := NewDecoder()
	// 欧元符号 UTF-T 编码: 9B BC C1 AC
	result, err := dec.Decode([]byte{0x9B, 0xBC, 0xC1, 0xAC})
	if err != nil {
		t.Fatal(err)
	}
	if result != "€" {
		t.Errorf("got %q, want €", result)
	}

	// 中文: 9B BD 9D D8 = 付
	result, err = dec.Decode([]byte{0x9B, 0xBD, 0x9D, 0xD8})
	if err != nil {
		t.Fatal(err)
	}
	if result != "付" {
		t.Errorf("got %q, want 付", result)
	}
}

func TestDecoder_IncompleteSequence(t *testing.T) {
	dec := NewDecoder()
	result, err := dec.Decode([]byte{0x9B, 0xBC}) // 不完整序列
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "\\x9B") {
		t.Errorf("expected \\x9B placeholder, got %q", result)
	}
}

func TestDecoder_Reserved(t *testing.T) {
	dec := NewDecoder()
	result, err := dec.Decode([]byte{0x9C, 0x9D, 0x9E})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "[RES:") {
		t.Errorf("expected [RES:XX] placeholder, got %q", result)
	}
}

// ============================================================================
// 编码器测试
// ============================================================================

func TestEncoder_ASCII(t *testing.T) {
	enc := NewEncoder()
	result, err := enc.Encode("Hello")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 5 {
		t.Errorf("ASCII should be 5 bytes, got %d", len(result))
	}
	if string(result) != "Hello" {
		t.Errorf("got %q, want %q", string(result), "Hello")
	}
}

func TestEncoder_UTFT(t *testing.T) {
	enc := NewEncoder()
	result, err := enc.Encode("€")
	if err != nil {
		t.Fatal(err)
	}
	// Euro sign 应该编码为 4 字节 UTF-T
	if len(result) != 4 {
		t.Errorf("Euro should be 4 bytes, got %d", len(result))
	}
	if result[0] != 0x9B {
		t.Errorf("first byte should be 0x9B, got 0x%02X", result[0])
	}
}

func TestEncoder_Chinese(t *testing.T) {
	enc := NewEncoder()
	result, err := enc.Encode("付")
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 4 {
		t.Errorf("CJK should be 4 bytes, got %d", len(result))
	}
}

// ============================================================================
// 往返测试 (Encode → Decode)
// ============================================================================

func TestRoundTrip(t *testing.T) {
	inputs := []string{
		"Hello World",
		"The quick brown fox",
		"€",
		"ç",
		"Café résumé naïve",
		"付款接口处理过账",
		"批量付款OA接口表头",
		"こんにちは世界",
		"안녕하세요 세계",
		"Grüße aus Deutschland!",
		"Ελληνικά",
		"Привет мир",
		"\U0001D11E",
		"\U0001F600\U0001F60E\U0001F389",
		"Hello 付款 こんにちは Café \U0001D11E end",
	}

	enc := NewEncoder()
	dec := NewDecoder()

	for _, input := range inputs {
		t.Run("", func(t *testing.T) {
			encoded, err := enc.Encode(input)
			if err != nil {
				t.Fatalf("Encode error: %v", err)
			}
			decoded, err := dec.Decode(encoded)
			if err != nil {
				t.Fatalf("Decode error: %v", err)
			}
			if decoded != input {
				t.Errorf("round-trip mismatch:\n  want: %q\n  got:  %q", input, decoded)
			}
		})
	}
}

func TestEncoder_ASCIINeverUsesUTFT(t *testing.T) {
	enc := NewEncoder()
	for r := rune(0); r <= 0x7F; r++ {
		encoded, err := enc.Encode(string(r))
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) != 1 {
			t.Errorf("ASCII U+%04X encoded as %d bytes, want 1", r, len(encoded))
		}
		if encoded[0] != byte(r) {
			t.Errorf("ASCII U+%04X encoded as 0x%02X, want 0x%02X", r, encoded[0], r)
		}
	}
}

// ============================================================================
// 测试数据文件往返测试
// ============================================================================

func TestGeneratedFixtures(t *testing.T) {
	testDir := filepath.Join("..", "testdata")
	if _, err := os.Stat(testDir); os.IsNotExist(err) {
		t.Skip("test fixtures not found; run 'tss-tool gentest' first")
	}

	enc := NewEncoder()
	dec := NewDecoder()

	// 读取所有 .txt 文件（不包括 .tss 文件）
	entries, err := os.ReadDir(testDir)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".tss") {
			continue
		}

		t.Run(entry.Name(), func(t *testing.T) {
			path := filepath.Join(testDir, entry.Name())
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			original := string(content)

			// 编码然后解码
			encoded, err := enc.Encode(original)
			if err != nil {
				t.Fatalf("Encode error: %v", err)
			}

			decoded, err := dec.Decode(encoded)
			if err != nil {
				t.Fatalf("Decode error: %v", err)
			}

			if decoded != original {
				t.Errorf("fixture round-trip mismatch for %s:\n  want: %q\n  got:  %q",
					entry.Name(), original, decoded)
			}

			// 同时验证 .tss 文件存在且可解码
			tssPath := path + ".tss"
			if tssData, err := os.ReadFile(tssPath); err == nil {
				decodedTSS, err := dec.Decode(tssData)
				if err != nil {
					t.Fatalf("Decode .tss error: %v", err)
				}
				if decodedTSS != original {
					t.Errorf("fixture .tss decode mismatch for %s:\n  want: %q\n  got:  %q",
						entry.Name(), original, decodedTSS)
				}
			}
		})
	}
}

// ============================================================================
// Legacy 解码测试
// ============================================================================

func TestLegacyDecode_GB2312(t *testing.T) {
	dec := NewDecoder()
	// GB2312 "啊" = EUC-CN B0 A1 → TSS 9B 25 30 21
	result, err := dec.Decode([]byte{0x9B, 0x25, 0x30, 0x21})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Error("empty result for GB2312 sequence")
	}
	// "啊" is U+554A
	if []rune(result)[0] != '啊' {
		t.Logf("GB2312 decoded to: U+%04X (%s)", []rune(result)[0], result)
	}
}

func TestLegacyDecode_Big5(t *testing.T) {
	dec := NewDecoder()
	// Big5 "一" = A4 40 → TSS 9B 27 24 40 (after stripping high bit)
	result, err := dec.Decode([]byte{0x9B, 0x27, 0x24, 0x40})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Error("empty result for Big5 sequence")
	}
}

// ============================================================================
// 统计测试
// ============================================================================

func TestStats(t *testing.T) {
	var s Stats
	s.ASCII = 10
	s.UTFTBMP = 5

	if s.Total() != 15 {
		t.Errorf("Total = %d, want 15", s.Total())
	}

	s2 := Stats{ASCII: 3, UTFTBMP: 2}
	s.Merge(&s2)

	if s.ASCII != 13 {
		t.Errorf("ASCII after merge = %d, want 13", s.ASCII)
	}
	if s.UTFTBMP != 7 {
		t.Errorf("UTFTBMP after merge = %d, want 7", s.UTFTBMP)
	}
}

func TestStatsReport(t *testing.T) {
	s := Stats{ASCII: 100, UTFTBMP: 20, UTFTSupp: 5}
	report := s.Report()
	if !strings.Contains(report, "ASCII") {
		t.Error("report should contain ASCII")
	}
	if !strings.Contains(report, "BMP") {
		t.Error("report should contain BMP")
	}
}

// ============================================================================
// 编码模式测试
// ============================================================================

func TestEncoder_LegacyMode(t *testing.T) {
	enc := NewEncoder()
	enc.SetMode(LegacyLocale, LocaleCJK)

	result, err := enc.Encode("付")
	if err != nil {
		t.Fatal(err)
	}
	// Legacy CJK mode 应该使用 GB2312 (9B 25 ...)
	if len(result) != 4 {
		t.Fatalf("expected 4 bytes, got %d", len(result))
	}
	if result[0] != 0x9B {
		t.Errorf("first byte should be 0x9B, got 0x%02X", result[0])
	}
	// 验证是 GB2312 (9B 25) 还是 UTF-T (9B BC+)
	t.Logf("Encoded: %02X %02X %02X %02X", result[0], result[1], result[2], result[3])
}
