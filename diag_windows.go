//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	diagUser32      = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW = diagUser32.NewProc("MessageBoxW")
)

func showErrorBox(title, text string) {
	tPtr, _ := windows.UTF16PtrFromString(title)
	bPtr, _ := windows.UTF16PtrFromString(text)
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(bPtr)), uintptr(unsafe.Pointer(tPtr)), 0x10)
}
