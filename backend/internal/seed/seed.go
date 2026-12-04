// Package seed создаёт базу из SQL-скрипта при первом запуске.
//
// Зачем: на чистой машине (или в контейнере) файла lab1.db ещё нет.
// Программа сама создаёт папку, базу и наполняет её таблицами и тестовыми
// данными из вшитой схемы. sqlite3 CLI пользователю не нужен.
package seed

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	"github.com/BlueLamp23/Sotrud/backend/internal/config"
	"github.com/BlueLamp23/Sotrud/backend/internal/repository"
	"github.com/BlueLamp23/Sotrud/backend/internal/web"
)

// Ensure создаёт базу, если её файла нет. Возвращает true, если база создана.
func Ensure(cfg config.Config) (bool, error) {
	if _, err := os.Stat(cfg.DBPath); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}

	script, err := web.SeedSQL()
	if err != nil {
		return false, fmt.Errorf("схема не найдена: %w", err)
	}

	db, err := repository.NewDB(cfg.DSN())
	if err != nil {
		return false, err
	}
	defer db.Close()

	if err := Apply(db, script); err != nil {
		return false, err
	}
	return true, nil
}

// Apply выполняет скрипт по одной команде.
func Apply(db *sql.DB, script string) error {
	for _, statement := range Split(script) {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("команда %q: %w", firstLine(statement), err)
		}
	}
	return nil
}

// Split режет скрипт по точке с запятой в конце строки.
// Строки-комментарии (--) и пустые строки пропускаются.
func Split(script string) []string {
	var statements []string
	var current strings.Builder

	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}

		current.WriteString(line)
		current.WriteString("\n")

		if strings.HasSuffix(trimmed, ";") {
			statements = append(statements, strings.TrimSpace(current.String()))
			current.Reset()
		}
	}

	if rest := strings.TrimSpace(current.String()); rest != "" {
		statements = append(statements, rest)
	}
	return statements
}

func firstLine(text string) string {
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		return text[:index]
	}
	return text
}
