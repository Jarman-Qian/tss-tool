# TSS 编码/解码工具

[![en](https://img.shields.io/badge/README-English-blue)](README.md)

Infor LN/Baan 3GL `.bc` 源文件的 TSS 编码与 UTF-8 文本之间的双向转换工具。参考 Infor ES Programmers Guide 开发。

TSS/UTF-T 编码规范详见 [TSS-SPEC.md](TSS-SPEC.md)。

## 适用场景

如果你从 Infor LN 导出的 `.bc` 源码或日志文件显示为乱码，可能是 TSS 编码导致的。使用 `decode` 命令即可将其还原为可读的 UTF-8 文本。

## 安装

```bash
git clone <repo>
cd 002-LN-TSS-Decode
go build -o tss-tool .
```

需要 Go 1.21+。

## 使用

### 解码（TSS → UTF-8）

```bash
# 基本用法
tss-tool decode input.bc -o output.bc

# 显示统计信息
tss-tool decode input.bc -o output.bc --stats

# 指定 ISO 8859 单字节区域的字符集
tss-tool decode input.bc --charset iso-8859-7
```

### 编码（UTF-8 → TSS）

```bash
# 基本用法（Unicode 模式 —— 非 ASCII 统一使用 UTF-T）
tss-tool encode input.txt -o output.bc

# Legacy 模式（优先使用区域特定编码）
tss-tool encode input.txt --mode legacy --locale cjk
```

### 选项

| 标志             | 说明                                             | 默认值                       |
| ---------------- | ------------------------------------------------ | ---------------------------- |
| `-o <file>`      | 输出文件路径                                     | `<input>.bc` / `<input>.tss` |
| `--stats`        | 显示编解码统计                                   | `false`                      |
| `--charset <cs>` | ISO 8859 区域的字符集（解码）                    | `windows-1252`               |
| `--mode`         | 编码模式：`unicode` 或 `legacy`                  | `unicode`                    |
| `--locale`       | Legacy 区域：`latin`、`greek`、`cyrillic`、`cjk` | `latin`                      |
| `--lang zh\|en`  | 帮助语言                                         | 自动检测操作系统语言         |

### 语言切换

```bash
# 中文帮助
tss-tool --lang zh

# 英文帮助
tss-tool --lang en
```

自动检测操作系统语言：Unix/Linux 读取 `LANG` 环境变量，Windows 读取系统显示语言。手动指定 `--lang zh|en` 优先。

## 测试数据生成

```bash
go run ./gen/ ./testdata/
```

生成 7 组测试文件对（`*.txt` + `*.txt.tss`），覆盖：ASCII、简体中文、日文、韩文、欧洲语言、补充平面 Unicode 和混合内容。

## 自检

```bash
go run ./cmd/selftest/
```

运行 UTF-T 编解码验证，包括已知测试向量和往返测试。

## 库调用

`tss/` 包可作为独立的 Go 库使用：

```go
import "tss-tool/tss"

// 解码
dec := tss.NewDecoder()
text, _ := dec.Decode(tssBytes)

// 编码
enc := tss.NewEncoder()
tssBytes, _ := enc.Encode(text)

// Legacy CJK 编码
enc.SetMode(tss.LegacyLocale, tss.LocaleCJK)
tssBytes, _ := enc.Encode(text)
```

## 文件说明

| 文件                   | 说明                      |
| ---------------------- | ------------------------- |
| `main.go`              | CLI 入口（decode/encode） |
| `tss/`                 | 核心库                    |
| `gen/main.go`          | 测试数据生成器            |
| `cmd/selftest/main.go` | 自检工具                  |
| `testdata/`            | 生成的测试数据            |
| `TSS-SPEC.md`          | TSS/UTF-T 编码规范        |
| `README.md`            | 英文文档                  |
| `README-ZH.md`         | 本文件（中文）            |
