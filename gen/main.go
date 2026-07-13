package main

import (
	"fmt"
	"os"
	"path/filepath"

	"tss-tool/tss"
)

// 多语言测试数据样本
var testSamples = map[string][]string{
	"ascii.txt": {
		"The quick brown fox jumps over the lazy dog.",
		"0123456789 !@#$%^&*()_+-=[]{}|;:',.<>?/",
		"Hello World from TSS Decoder!",
	},
	"chinese.txt": {
		"付款接口处理过账",
		"批量付款OA接口表头",
		"这是一段简体中文测试文本。",
		"付款申请单行事务处理金额赋值银行实际付款金额",
		"你好世界",
	},
	"japanese.txt": {
		"こんにちは世界",
		"これは日本語のテストテキストです。",
		"コンピュータプログラミング",
		"ひらがなカタカナ漢字",
	},
	"korean.txt": {
		"안녕하세요 세계",
		"이것은 한국어 테스트 텍스트입니다.",
		"컴퓨터 프로그래밍",
	},
	"european.txt": {
		"C'est un texte de test avec des accents: éàèùâêîôûëïüç",
		"Grüße aus Deutschland! ÄÖÜ äöü ß",
		"Esto es un texto de prueba: áéíóúñ¿¡",
		"Português: coração, não, café",
		"Ελληνικά: Καλημέρα κόσμε",
		"Русский: Привет мир!",
	},
	"supplementary.txt": {
		"Musical G Clef: \U0001D11E",
		"Emoji: \U0001F600 \U0001F60E \U0001F389",
		"Gothic Letter Ahsa: \U00010348",
	},
	"mixed.txt": {
		"|* apprv8510m000-付款接口处理过账",
		"|* Main table apprv810 批量付款OA接口表头, Form Type 4",
		"|**20241014 developer    付款申请单行事务处理",
		"|**表 example101.amnt :apprv11.ban3",
		"|**関数:update.example101.approved()",
		"",
		"declaration:",
		"	#include <bic_dam>",
		"	table   tapprv810 |* 批量付款OA接口表头",
		"	extern  domain  tfgld.btno  btno.f",
	},
}

func main() {
	outputDir := "testdata"
	if len(os.Args) > 1 {
		outputDir = os.Args[1]
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建目录失败: %v\n", err)
		os.Exit(1)
	}

	enc := tss.NewEncoder()

	for filename, samples := range testSamples {
		// 生成 UTF-8 源文件
		utf8Path := filepath.Join(outputDir, filename)
		utf8Content := joinLines(samples)

		if err := os.WriteFile(utf8Path, []byte(utf8Content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "写入 %s 失败: %v\n", utf8Path, err)
			continue
		}

		// 生成 TSS 编码文件
		tssPath := filepath.Join(outputDir, filename+".tss")
		tssBytes, err := enc.Encode(utf8Content)
		if err != nil {
			fmt.Fprintf(os.Stderr, "编码 %s 失败: %v\n", filename, err)
			continue
		}
		if err := os.WriteFile(tssPath, tssBytes, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "写入 %s 失败: %v\n", tssPath, err)
			continue
		}

		fmt.Printf("  %-25s -> %s, %s.tss\n", filename, utf8Path, filepath.Join(outputDir, filename))
	}

	fmt.Println("\n测试数据生成完成！")
	fmt.Printf("输出目录: %s/\n", outputDir)
	fmt.Println("每个测试用例生成两个文件: <name>.txt (UTF-8源) 和 <name>.txt.tss (TSS编码)")
}

func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}
