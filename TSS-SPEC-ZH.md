# TSS / UTF-T 编码规范

> 摘录自 Baan/Infor LN 官方文档。本文档描述 TSS（Text Storage System）和 UTF-T 字符编码方案。工具使用说明见 [README-ZH.md](README-ZH.md)。

## 背景

Infor LN/Baan ERP 系统的 3GL 源代码文件（`.bc` 扩展名）使用 TSS 编码存储。直接以 ASCII/UTF-8 方式读取时，非 ASCII 字符会显示为乱码（如 `���؛�־�`），因为：

- ASCII 字符（`0x00`-`0x7F`）直接透传，显示正常
- 中文字符使用四字节 UTF-T 编码，需要特定算法才能正确解码为 Unicode
- 其他非 ASCII 字符可能使用线条绘制、ISO 8859 等单字节编码

---

## TSS 编码规范

### 编码分类总览

```
┌──────────────────────────────────────────────────────────────────┐
│                        TSS Encoding                              │
├───────────────────────┬──────────────────────────────────────────┤
│    单字节 (1 Byte)    │         多字节 (4 Bytes)                  │
│    byte ≠ 0x9B        │          byte[0] = 0x9B                  │
├───────────────────────┼──────────────────────────────────────────┤
│ 0x00-0x7F  ASCII      │ 9B 21 pp qq   日文全角 (JIS X 0208)     │
│ 0x80-0x8A  线条绘制   │ 9B 23 21 pp   日文半角 (JIS X 0201)     │
│ 0x8B-0x9A  代码特性   │ 9B 25 pp qq   简体中文 (GB2312)         │
│ 0x9C-0x9E  保留区间   │ 9B 27 pp qq   繁体中文 (Big5)           │
│ 0x9F       欧元符号   │ 9B 31 pp qq   韩文 Wansung (KS X 1001)  │
│ 0xA0-0xFF  ISO 8859   │ 9B 32 pp qq   韩文 Johab                 │
│                        │ 9B 9C 9D nn   Windows Code Page         │
│                        │ 9B BC-FF pp qq  UTF-T (Unicode)  ★      │
└───────────────────────┴──────────────────────────────────────────┘
```

### Unicode 模式

当系统运行在 Unicode 模式下时，TSS 编码简化为两类：

| 范围 | 编码类型 | 说明 |
|------|----------|------|
| `0x00` - `0x9A` | 单字节 ASCII / 线条绘制 / 代码特性 | ASCII 占绝大多数 |
| `9B BC` - `9B FF` | 四字节 UTF-T | 所有非 ASCII Unicode 字符 |

这消除了编码歧义（ambiguity）和别名（aliasing）问题。

---

## UTF-T 编码算法

UTF-T 是 Infor 私有的 Unicode 编码方案，用于在 TSS 流中编码 Unicode 字符。

### 单字节 UTF-T（U+0000 - U+007F）

ASCII 字符直接用对应字节值表示，无需额外转换：

```
U+0041 ('A') → 0x41
```

### 四字节 UTF-T（U+0080 - U+10FFFF）

Unicode 码点 `U+XXXXXX` 首先加上偏移量 `0x0F0000`，然后将 21 位结果按 7-7-7 分片嵌入四字节：

```
原始码点:    U+XXXXXX  (21 bits: b_20 ... b_0)
加偏移后:    c = U+XXXXXX + 0x0F0000  (21 bits: c_20 ... c_0)

┌─────────┬──────────────┬──────────────┬──────────────┐
│ Byte 1  │   Byte 2     │   Byte 3     │   Byte 4     │
│  0x9B   │ 1 c20..c14   │ 1 c13..c7    │ 1 c6..c0     │
│ 固定值  │ (0xBC-0xFF)  │              │              │
└─────────┴──────────────┴──────────────┴──────────────┘
```

### 解码公式

```
c  = ((b2 & 0x7F) << 14) | ((b3 & 0x7F) << 7) | (b4 & 0x7F)
cp = c - 0x0F0000
```

### 编码公式

```
c  = cp + 0x0F0000
b2 = 0x80 | ((c >> 14) & 0x7F)
b3 = 0x80 | ((c >> 7) & 0x7F)
b4 = 0x80 | (c & 0x7F)
输出: [0x9B, b2, b3, b4]
```

### 解码示例

| 输入 (Hex) | 中间 c 值 | c - 0x0F0000 | 输出 |
|------------|-----------|-------------|------|
| `9B BC 81 E7` | `0x0F00E7` | `U+00E7` | ç |
| `9B BC C1 AC` | `0x0F20AC` | `U+20AC` | € |
| `9B C3 A2 9E` | `0x10D11E` | `U+01D11E` | 𝄞 |
| `9B BD 9D D8` | `0x13ED8` | `U+4ED8` | 付 |
| `9B BD D6 BE` | `0x13B3E` | `U+6B3E` | 款 |

---

## 设计决策

### Unicode 模式优先

`.bc` 文件中的非 ASCII 字符几乎全部使用 UTF-T 编码（`9B BC-FF` 范围），因此解码器优先处理该路径。

### 未知序列使用占位标记

对于无法在当前 locale 下确定含义的序列（如 `9B 9C 9D nn`），输出 `[TSS:...]` 标记而非静默丢弃，确保不丢失信息。

### 本地字符集可配置

单字节 `0xA0-0xFF` 区域依赖 ISO 8859 子集，通过 `--charset` 参数支持不同 locale。

### 内建统计信息

`--stats` 输出每种编码类型的计数，便于验证和调试。

---

## 实际解码案例

### 输入（TSS 编码的 .bc 文件十六进制）

```
00000080: 9b bd 9d d8 9b bd d6 be 9b bd c7 a5 9b bd a7 e3  .付款接口....口.
00000090: 9b bd b2 84 9b bd e8 86 9b be 9f c7 9b be 9a a6  .处理过账....
```

### 输出（解码后 UTF-8 文本）

```
|* apprv8510m000-付款接口处理过账
|* Main table apprv810 批量付款OA接口表头
|**20241014 developer    付款申请单行事务处理金额赋值银行实际付款金额
```

---

## 参考资料

- Baan/Infor LN TSS Encoding Specification
- Baan/Infor LN UTF-T Encoding Specification
- [Unicode BMP (U+0000-U+FFFF)](https://en.wikipedia.org/wiki/Plane_(Unicode)#Basic_Multilingual_Plane)
- [Unicode Supplementary Characters (U+10000-U+10FFFF)](https://en.wikipedia.org/wiki/Plane_(Unicode)#Supplementary_Multilingual_Plane)
