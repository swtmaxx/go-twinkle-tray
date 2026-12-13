//go:build windows

package i18n

import "golang.org/x/sys/windows"

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGetUserDefaultUILang = kernel32.NewProc("GetUserDefaultUILanguage")
)

func detectSystemLang() Lang {
	r, _, _ := procGetUserDefaultUILang.Call()
	primary := uint16(r) & 0x03FF
	if primary == 0x04 { // LANG_CHINESE
		return LangZH
	}
	if primary == 0x09 { // LANG_ENGLISH
		return LangEN
	}
	return detectEnvLang()
}
