package config

// Пакет config, одно место, где живут настройки приложения.
// Все остальные файлы берут настройки отсюда, а не хардкодят их у себя.

import (
	"fmt" // чтобы собрать строку через Sprintf
	"os"  // чтобы читать переменные окружения
)

// Config: структура с настройками.
// Пути задаются относительно рабочей папки процесса, а при переносе
// на другой компьютер или сервер переопределяются переменными окружения.
type Config struct {
	DBPath    string // путь к файлу базы данных
	Port      string // номер порта, например "8080"
	ExportDir string // куда складывать выгрузки data.json/csv/xml/yaml
	StaticDir string // где лежит собранный фронтенд (frontend/dist)
}

// Load читает настройки из переменных окружения.
// Если переменная не задана, подставляет значение по умолчанию.
//
// Пример: DB_PATH=C:\db\lab1.db PORT=9090 go run ./cmd/server
// Если ничего не задать, будут умолчания: ../database/lab1.db, 8080,
// ../out и ../frontend/dist.
func Load() Config {
	cfg := Config{
		DBPath:    os.Getenv("DB_PATH"),
		Port:      os.Getenv("PORT"),
		ExportDir: os.Getenv("EXPORT_DIR"),
		StaticDir: os.Getenv("STATIC_DIR"),
	}

	// Если DB_PATH пустая, ставим путь по умолчанию.
	// "../database/lab1.db" значит: на уровень выше папки backend, потом в database.
	if cfg.DBPath == "" {
		cfg.DBPath = "../database/lab1.db"
	}

	// Если PORT пустой. 8080.
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	// Папка для выгрузок: по умолчанию out/ в корне проекта.
	if cfg.ExportDir == "" {
		cfg.ExportDir = "../out"
	}

	// Собранный фронтенд: по умолчанию frontend/dist.
	if cfg.StaticDir == "" {
		cfg.StaticDir = "../frontend/dist"
	}

	return cfg
}

// DSN собирает строку подключения к SQLite.
// DSN = Data Source Name, «имя источника данных».
//
// Что внутри:
//
//	file:путь, открыть файл базы
//	?_pragma=foreign_keys(1), включить проверку внешних ключей.
//
// Без этого SQLite разрешит удалить должность, на которой есть сотрудники,
// хотя в init.sql написано ON DELETE RESTRICT.
// Это критично для правила «нельзя удалить занятую должность».
func (c Config) DSN() string {
	return fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", c.DBPath)
}
