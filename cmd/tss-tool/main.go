package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tss-tool/tss"
)

// ============================================================================
// TSS Encode/Decode CLI Tool
// 支持中英文帮助，通过 --lang 标志或 LANG 环境变量切换
// ============================================================================

type lang int

const (
	langZH lang = iota
	langEN
)

var msg = map[lang]map[string]string{
	langZH: {
		"usage": `用法: tss-tool [--lang zh|en] <command> [options] <input...>

命令:
  decode    将 TSS 编码的文件解码为 UTF-8 文本
  encode    将 UTF-8 文本编码为 TSS 格式

选项:
  -o <file>       输出文件路径
  --stats         显示编解码统计信息
  --charset <cs>  解码时的字符集 (默认 windows-1252)
  --mode <mode>   编码模式: unicode (默认) 或 legacy
  --locale <loc>  legacy 模式的区域: latin/greek/cyrillic/cjk
  --lang zh|en    帮助语言 (默认检测 LANG 环境变量)

示例:
  tss-tool decode input.bc -o output.bc --stats
  tss-tool encode input.txt -o output.bc

仓库: https://github.com/Jarman-Qian/tss-tool
`,
		"decode_use":     "用法: tss-tool decode [options] <input...>",
		"encode_use":     "用法: tss-tool encode [options] <input...>",
		"decoding":       "解码: %s -> %s",
		"encoding":       "编码: %s -> %s",
		"done":           "  完成: 输入 %d 字节 -> 输出 %d 字符",
		"file_not_found": "错误: 文件未找到: %s",
		"no_input":       "错误: 请指定输入文件",
		"unknown_cmd":    "错误: 未知命令 '%s'。可用命令: decode, encode",
	},
	langEN: {
		"usage": `Usage: tss-tool [--lang zh|en] <command> [options] <input...>

Commands:
  decode    Decode TSS-encoded file(s) to UTF-8 text
  encode    Encode UTF-8 text to TSS format

Options:
  -o <file>       Output file path
  --stats         Show encode/decode statistics
  --charset <cs>  Charset for decoding (default windows-1252)
  --mode <mode>   Encode mode: unicode (default) or legacy
  --locale <loc>  Locale for legacy mode: latin/greek/cyrillic/cjk
  --lang zh|en    Help language (auto-detected from LANG env var)

Examples:
  tss-tool decode input.bc -o output.bc --stats
  tss-tool encode input.txt -o output.bc

Repo: https://github.com/Jarman-Qian/tss-tool
`,
		"decode_use":     "Usage: tss-tool decode [options] <input...>",
		"encode_use":     "Usage: tss-tool encode [options] <input...>",
		"decoding":       "Decoding: %s -> %s",
		"encoding":       "Encoding: %s -> %s",
		"done":           "  Done: %d bytes in -> %d chars out",
		"file_not_found": "Error: file not found: %s",
		"no_input":       "Error: no input file specified",
		"unknown_cmd":    "Error: unknown command '%s'. Available: decode, encode",
	},
}

func detectLang() lang {
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "--lang=") {
			if strings.Contains(arg, "zh") {
				return langZH
			}
			return langEN
		}
	}
	langEnv := os.Getenv("LANG")
	if strings.HasPrefix(strings.ToLower(langEnv), "zh") {
		return langZH
	}
	// Windows: 通过系统 API 检测用户界面语言
	if osLang := detectOSLang(); osLang == "zh" {
		return langZH
	}
	return langEN
}

func lm(l lang, key string, args ...any) string {
	format := msg[l][key]
	if format == "" {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(format, args...)
	}
	return format
}

func main() {
	lang := detectLang()

	args := os.Args[1:]
	cmdIdx := 0
	skipNext := false
	for i, a := range args {
		if skipNext {
			skipNext = false
			continue
		}
		if a == "--lang" {
			if i+1 < len(args) {
				if strings.Contains(args[i+1], "zh") {
					lang = langZH
				} else {
					lang = langEN
				}
			}
			skipNext = true
			continue
		}
		if strings.HasPrefix(a, "--lang=") {
			if strings.Contains(a, "zh") {
				lang = langZH
			} else {
				lang = langEN
			}
			continue
		}
		if !strings.HasPrefix(a, "-") {
			cmdIdx = i
			break
		}
	}

	if cmdIdx >= len(args) || strings.HasPrefix(args[cmdIdx], "-") {
		fmt.Fprint(os.Stderr, lm(lang, "usage"))
		os.Exit(1)
	}

	command := args[cmdIdx]
	cmdArgs := args[cmdIdx+1:]

	switch command {
	case "decode":
		cmdDecode(lang, cmdArgs)
	case "encode":
		cmdEncode(lang, cmdArgs)
	default:
		fmt.Fprint(os.Stderr, lm(lang, "unknown_cmd", command)+"\n")
		os.Exit(1)
	}
}

// reorderArgs 将标志参数移到位置参数前面，解决 Go flag 包遇到非标志参数就停止解析的问题。
func reorderArgs(args []string) []string {
	flags := make([]string, 0)
	positional := make([]string, 0)
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") {
			flags = append(flags, args[i])
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
		} else {
			positional = append(positional, args[i])
		}
	}
	return append(flags, positional...)
}

// ============================================================================
// decode 子命令
// ============================================================================

func cmdDecode(lang lang, args []string) {
	args = reorderArgs(args)

	fs := flag.NewFlagSet("decode", flag.ExitOnError)
	output := fs.String("o", "", "")
	stats := fs.Bool("stats", false, "")
	charset := fs.String("charset", "windows-1252", "")

	fs.Usage = func() {
		fmt.Fprint(os.Stderr, lm(lang, "decode_use")+"\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	inputs := fs.Args()
	if len(inputs) == 0 {
		fmt.Fprintln(os.Stderr, lm(lang, "no_input"))
		os.Exit(1)
	}

	dec := tss.NewDecoder()
	dec.SetCharset(*charset)

	for _, input := range inputs {
		if _, err := os.Stat(input); os.IsNotExist(err) {
			fmt.Fprint(os.Stderr, lm(lang, "file_not_found", input)+"\n")
			continue
		}

		outPath := *output
		if outPath == "" {
			ext := filepath.Ext(input)
			if ext != "" {
				base := strings.TrimSuffix(input, ext)
				outPath = base + "-decoded" + ext
			} else {
				outPath = input + "-decoded"
			}
		}

		data, err := os.ReadFile(input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read error: %v\n", err)
			continue
		}

		result, err := dec.Decode(data)
		if err != nil {
			fmt.Fprintf(os.Stderr, "decode error: %v\n", err)
			continue
		}

		os.MkdirAll(filepath.Dir(outPath), 0755)

		if err := os.WriteFile(outPath, []byte(result), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "write error: %v\n", err)
			continue
		}

		fmt.Print(lm(lang, "decoding", input, outPath)+"\n")
		fmt.Print(lm(lang, "done", len(data), len([]rune(result)))+"\n")

		if *stats {
			fmt.Print(dec.Stats.Report())
		}
	}
}

// ============================================================================
// encode 子命令
// ============================================================================

func cmdEncode(lang lang, args []string) {
	args = reorderArgs(args)

	fs := flag.NewFlagSet("encode", flag.ExitOnError)
	output := fs.String("o", "", "")
	stats := fs.Bool("stats", false, "")
	modeStr := fs.String("mode", "unicode", "")
	localeStr := fs.String("locale", "", "")

	fs.Usage = func() {
		fmt.Fprint(os.Stderr, lm(lang, "encode_use")+"\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	inputs := fs.Args()
	if len(inputs) == 0 {
		fmt.Fprintln(os.Stderr, lm(lang, "no_input"))
		os.Exit(1)
	}

	enc := tss.NewEncoder()

	if *modeStr == "legacy" {
		var loc tss.Locale
		switch *localeStr {
		case "latin":
			loc = tss.LocaleLatin
		case "greek":
			loc = tss.LocaleGreek
		case "cyrillic":
			loc = tss.LocaleCyrillic
		case "cjk":
			loc = tss.LocaleCJK
		default:
			loc = tss.LocaleLatin
		}
		enc.SetMode(tss.LegacyLocale, loc)
	}

	for _, input := range inputs {
		if _, err := os.Stat(input); os.IsNotExist(err) {
			fmt.Fprint(os.Stderr, lm(lang, "file_not_found", input)+"\n")
			continue
		}

		outPath := *output
		if outPath == "" {
			outPath = input + ".tss"
		}

		text, err := os.ReadFile(input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read error: %v\n", err)
			continue
		}

		result, err := enc.Encode(string(text))
		if err != nil {
			fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
			continue
		}

		os.MkdirAll(filepath.Dir(outPath), 0755)

		if err := os.WriteFile(outPath, result, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "write error: %v\n", err)
			continue
		}

		fmt.Print(lm(lang, "encoding", input, outPath)+"\n")
		fmt.Print(lm(lang, "done", len([]rune(string(text))), len(result))+"\n")

		if *stats {
			fmt.Print(enc.Stats.Report())
		}
	}
}
