//go:build !windows

package main

// detectOSLang 非 Windows 平台直接返回空，由 LANG 环境变量覆盖。
func detectOSLang() string {
	return ""
}
