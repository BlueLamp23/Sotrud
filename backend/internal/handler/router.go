package handler

// Router единственное место, где перечислены все адреса.

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/BlueLamp23/Sotrud/backend/internal/service"
)

// chain: применить несколько middleware к одному handler.
// Порядок: последний в списке срабатывает ПЕРВЫМ.
// Пример: chain(h, RequireAuth, RequireRole("admin")) → запрос: RequireAuth → RequireRole → h
func chain(h http.HandlerFunc, mws ...func(http.Handler) http.Handler) http.Handler {
	var result http.Handler = h
	// Идём с конца, чтобы первый в списке оказался внешним.
	for i := len(mws) - 1; i >= 0; i-- {
		result = mws[i](result)
	}
	return result
}

// NewRouter собирает все адреса.
// Принимает все handler'ы + AuthService (нужен для middleware RequireAuth).
func NewRouter(
	authH *AuthHandler,
	posH *PositionHandler,
	empH *EmployeeHandler,
	appH *AppointmentHandler,
	exportH *ExportHandler,
	authSvc *service.AuthService,
	staticDir string,
	staticFS fs.FS,
) http.Handler {
	mux := http.NewServeMux()

	// Публичные адреса
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Вход, единственный публичный рабочий endpoint.
	mux.HandleFunc("POST /api/login", authH.Login)

	// Защищённые адреса

	requireAuth := RequireAuth(authSvc)
	requireAdmin := RequireRole("admin")

	// Выход, нужен токен (чтобы было что удалять), но роль не важна.
	mux.Handle("POST /api/logout", chain(authH.Logout, requireAuth))

	// Текущий пользователь: логин и роль (для восстановления сессии на фронте).
	mux.Handle("GET /api/me", chain(authH.Me, requireAuth))

	// Создание пользователя, только админ (регистрация не публичная).
	mux.Handle("POST /api/register",
		chain(authH.CreateUser, requireAuth, requireAdmin))

	// Должности

	// Просмотр, любой авторизованный (и админ, и менеджер).
	mux.Handle("GET /api/positions",
		chain(posH.List, requireAuth))

	// Создание/изменение/удаление, только админ.
	mux.Handle("POST /api/positions",
		chain(posH.Create, requireAuth, requireAdmin))
	mux.Handle("PUT /api/positions/{id}",
		chain(posH.Update, requireAuth, requireAdmin))
	mux.Handle("DELETE /api/positions/{id}",
		chain(posH.Delete, requireAuth, requireAdmin))

	// Сотрудники

	// Просмотр, любой авторизованный.
	mux.Handle("GET /api/employees",
		chain(empH.List, requireAuth))
	mux.Handle("GET /api/employees/{id}",
		chain(empH.Get, requireAuth))

	// Изменения, только админ.
	mux.Handle("POST /api/employees",
		chain(empH.Create, requireAuth, requireAdmin))
	mux.Handle("PUT /api/employees/{id}",
		chain(empH.Update, requireAuth, requireAdmin))
	mux.Handle("DELETE /api/employees/{id}",
		chain(empH.Delete, requireAuth, requireAdmin))

	// Назначения

	// История, любой авторизованный (менеджер тоже смотрит).
	mux.Handle("GET /api/employees/{employee_id}/history",
		chain(appH.History, requireAuth))

	// Назначить / снять, только админ.
	mux.Handle("POST /api/appointments",
		chain(appH.Assign, requireAuth, requireAdmin))
	mux.Handle("POST /api/appointments/{employee_id}/unassign",
		chain(appH.Unassign, requireAuth, requireAdmin))

	// Выгрузка (лабораторная работа №5)
	// Чтение данных: доступно и администратору, и менеджеру.
	mux.Handle("GET /api/export", chain(exportH.Export, requireAuth))

	// Статика: всё, что не /api/...
	// Фронт использует history-роутинг (адреса вида /employees), поэтому
	// незнакомый путь отдаёт index.html: страницу рисует Vue, а не сервер.
	// Иначе обновление страницы на /employees давало бы 404.
	// Источник статики: папка на диске, а если её нет, вшитая в бинарник копия.
	mux.Handle("GET /", spaHandler(staticDir, staticFS))

	// Обёртка middleware на ВСЁ
	// CORS: первым: он должен отвечать на OPTIONS раньше, чем mux
	// увидит запрос (у mux нет OPTIONS-маршрутов, вернёт 405).
	return Recoverer(Logger(CORS(mux)))
}

// spaHandler отдаёт файлы фронтенда, а если файла нет. index.html.
// Источники по приоритету: папка на диске, затем вшитая копия (fs.FS).
// Неизвестный адрес внутри /api/, это ошибка API, а не страница:
// фронтенд ждёт JSON, поэтому HTML туда не отдаём.
func spaHandler(dist string, staticFS fs.FS) http.Handler {
	disk := http.FileServer(http.Dir(dist))

	diskReady := func() bool {
		if dist == "" {
			return false
		}
		_, err := os.Stat(filepath.Join(dist, "index.html"))
		return err == nil
	}()

	fsReady := func() bool {
		if staticFS == nil {
			return false
		}
		_, err := fs.Stat(staticFS, "index.html")
		return err == nil
	}()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}

		// Относительный путь без «..», защита от выхода из папки.
		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

		if diskReady {
			if rel != "" {
				if info, err := os.Stat(filepath.Join(dist, filepath.FromSlash(rel))); err == nil && !info.IsDir() {
					disk.ServeHTTP(w, r)
					return
				}
			}
			http.ServeFile(w, r, filepath.Join(dist, "index.html"))
			return
		}

		if fsReady {
			if rel != "" {
				if file, err := staticFS.Open(rel); err == nil {
					file.Close()
					http.ServeFileFS(w, r, staticFS, rel)
					return
				}
			}
			http.ServeFileFS(w, r, staticFS, "index.html")
			return
		}

		// Фронт не собран и не вшит, честный 404.
		http.NotFound(w, r)
	})
}
