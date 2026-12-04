// Package web хранит встроенную копию фронтенда и SQL-схемы.
//
// Зачем: чтобы собранный бинарник был полностью самодостаточным, один файл,
// который на чистой машине запускается двойным кликом. Ни Node, ни Go,
// ни папки frontend/dist рядом не нужно.
//
// Содержимое assets/dist и assets/init.sql заполняет скрипт
// scripts/build-portable.ps1 перед сборкой. В репозитории лежат заглушки,
// чтобы `go build ./...` работал и без сборки.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:assets
var assets embed.FS

// FS возвращает файлы собранного фронтенда (index.html + assets/...).
// Если сборка не выполнялась, вернёт nil, вызывающий отдаст статику с диска.
func FS() fs.FS {
	sub, err := fs.Sub(assets, "assets/dist")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}

// SeedSQL возвращает SQL-скрипт создания таблиц и тестовых данных.
func SeedSQL() (string, error) {
	data, err := assets.ReadFile("assets/init.sql")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
