package main

import (
	"fmt"
	"os"
	"strings"

	"tss-decode/tss"
)

func main() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("UTF-T Encode/Decode Self-Test")
	fmt.Println(strings.Repeat("=", 60))

	testCases := []struct {
		cp   rune
		name string
	}{
		{0x00E7, "LATIN SMALL LETTER C CEDILLA"},
		{0x20AC, "EURO SIGN"},
		{0x01D11E, "MUSICAL SYMBOL G CLEF"},
		{0x4ED8, "CJK UNIFIED IDEOGRAPH-4ED8 (付)"},
		{0x6B3E, "CJK UNIFIED IDEOGRAPH-6B3E (款)"},
		{0x63A5, "CJK UNIFIED IDEOGRAPH-63A5 (接)"},
		{0x53E3, "CJK UNIFIED IDEOGRAPH-53E3 (口)"},
		{0x3042, "HIRAGANA LETTER A (あ)"},
		{0xAC00, "HANGUL SYLLABLE GA (가)"},
	}

	allPassed := true

	for _, tc := range testCases {
		encoded := tss.EncodeUTFT(tc.cp)
		encodedHex := fmt.Sprintf("%02X %02X %02X", encoded[1], encoded[2], encoded[3])
		decoded := tss.DecodeUTFT(encoded[1], encoded[2], encoded[3])

		status := "PASS"
		if decoded != tc.cp {
			status = "FAIL"
			allPassed = false
		}

		fmt.Printf("  [%s] U+%04X (%s): 9B %s -> U+%04X\n",
			status, tc.cp, tc.name, encodedHex, decoded)
	}

	// 往返测试
	fmt.Println()
	fmt.Println("  Round-trip test:")

	dec := tss.NewDecoder()
	enc := tss.NewEncoder()

	roundTripTexts := []string{
		"Hello World",
		"付款接口处理过账",
		"こんにちは",
		"안녕하세요",
		"Café résumé naïve",
		"\U0001D11E Musical G Clef",
	}

	for _, text := range roundTripTexts {
		encoded, _ := enc.Encode(text)
		decoded, err := dec.Decode(encoded)
		if err != nil || decoded != text {
			fmt.Printf("  [FAIL] round-trip: %q\n", text)
			allPassed = false
		} else {
			fmt.Printf("  [PASS] round-trip: %q\n", text)
		}
	}

	fmt.Println()
	if allPassed {
		fmt.Println("All tests passed!")
	} else {
		fmt.Println("Some tests FAILED!")
		fmt.Println()
		os.Exit(1)
	}
}
