//go:build !windows

package main

// На не-Windows консолях UTF-8 обычно уже включён, ничего не делаем.
func init() {}
