package main

// Автономная версия для «двойного клика» (Windows/Linux/macOS).
//
// Что делает при запуске:
// 1, рядом с собой создаёт папку sotrud-data (база и выгрузки);
// 2, если базы нет, создаёт её из вшитой в бинарник SQL-схемы;
// 3, поднимает сервер на свободном порту (по умолчанию 8080);
// 4, открывает страницу в браузере.
//
// Статику фронтенда и SQL-схему в бинарник вшивает scripts/build-portable.ps1.
// Ни Go, ни Node, ни SQLite на машине не нужны.

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/BlueLamp23/Sotrud/backend/internal/app"
	"github.com/BlueLamp23/Sotrud/backend/internal/config"
	"github.com/BlueLamp23/Sotrud/backend/internal/seed"
	"github.com/BlueLamp23/Sotrud/backend/internal/web"
)

func main() {
	fmt.Println("=== Учёт сотрудников и должностей ===")

	staticFS := web.FS()
	if staticFS == nil {
		fmt.Println("Ошибка: в бинарник не вшит фронтенд.")
		fmt.Println("Пересоберите его скриптом scripts/build-portable.ps1")
		waitEnter()
		return
	}

	exePath, err := os.Executable()
	if err != nil {
		log.Fatalf("не удалось определить путь к программе: %v", err)
	}
	baseDir := filepath.Dir(exePath)
	dataDir := filepath.Join(baseDir, "sotrud-data")

	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("не удалось создать папку данных %q: %v", dataDir, err)
	}

	cfg := config.Load()
	if os.Getenv("DB_PATH") == "" {
		cfg.DBPath = filepath.Join(dataDir, "lab1.db")
	}
	if os.Getenv("EXPORT_DIR") == "" {
		cfg.ExportDir = filepath.Join(dataDir, "out")
	}
	cfg.StaticDir = "" // статику берём из бинарника

	if err := os.MkdirAll(cfg.ExportDir, 0o755); err != nil {
		log.Fatalf("не удалось создать папку выгрузок %q: %v", cfg.ExportDir, err)
	}

	if created, err := seed.Ensure(cfg); err != nil {
		log.Fatalf("не удалось создать базу: %v", err)
	} else if created {
		fmt.Println("Первый запуск: база создана по вшитой схеме.")
	}

	if os.Getenv("PORT") == "" {
		cfg.Port = pickPort(8080)
	}

	go func() {
		if err := app.Run(cfg, app.Options{StaticFS: staticFS}); err != nil {
			log.Fatalf("сервер остановился: %v", err)
		}
	}()

	url := "http://localhost:" + cfg.Port
	if !waitServer(url, 10*time.Second) {
		fmt.Println("Сервер не поднялся за 10 секунд. Смотрите сообщения выше.")
		waitEnter()
		return
	}

	fmt.Println()
	fmt.Println("Сайт открыт:", url)
	fmt.Println("Вход: admin / admin")
	fmt.Println("Данные хранятся в:", dataDir)
	fmt.Println()
	fmt.Println("Чтобы остановить программу, закройте это окно.")

	if os.Getenv("SOTRUD_NO_BROWSER") == "" {
		openBrowser(url)
	}

	select {}
}

// pickPort ищет свободный порт начиная с указанного.
func pickPort(start int) string {
	for port := start; port < start+20; port++ {
		listener, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err == nil {
			listener.Close()
			return strconv.Itoa(port)
		}
	}
	return strconv.Itoa(start)
}

// waitServer ждёт, пока сервер начнёт принимать соединения.
func waitServer(url string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 500 * time.Millisecond}

	for time.Now().Before(deadline) {
		response, err := client.Get(url + "/api/health")
		if err == nil {
			response.Body.Close()
			return true
		}
		time.Sleep(150 * time.Millisecond)
	}
	return false
}

// openBrowser открывает ссылку в браузере по умолчанию.
func openBrowser(url string) {
	var command *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		command = exec.Command("open", url)
	default:
		command = exec.Command("xdg-open", url)
	}

	if err := command.Start(); err != nil {
		fmt.Println("Не удалось открыть браузер автоматически. Откройте вручную:", url)
	}
}

func waitEnter() {
	fmt.Println("Нажмите Enter, чтобы закрыть окно...")
	fmt.Scanln()
}
