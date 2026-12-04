//go:build windows

package main

import "syscall"

// init переключает кодовую страницу консоли на UTF-8,
// иначе русские сообщения в окне выглядят как «РЎР°Р№С‚».
func init() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	if setCP := kernel32.NewProc("SetConsoleOutputCP"); setCP.Find() == nil {
		_, _, _ = setCP.Call(65001)
	}
}
