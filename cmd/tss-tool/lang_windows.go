//go:build windows

package main

import (
	"strings"

	"golang.org/x/sys/windows"
)

// detectOSLang 通过 Windows API 获取用户首选界面语言。
// 返回 "zh"、"ja"、"ko" 或空字符串（无法检测时）。
func detectOSLang() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return ""
	}
	// 取首选语言的前两位作为语言代码
	primary := strings.ToLower(langs[0])
	if len(primary) >= 2 {
		return primary[:2]
	}
	return ""
}
