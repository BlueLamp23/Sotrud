// Package app собирает приложение из слоёв и запускает HTTP-сервер.
// Один и тот же код используется двумя точками входа:
// - cmd/server, обычный запуск из папки backend (статика с диска);
// - cmd/app, автономный бинарник для «двойного клика» (статика вшита).
package app

import (
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/BlueLamp23/Sotrud/backend/internal/config"
	"github.com/BlueLamp23/Sotrud/backend/internal/handler"
	"github.com/BlueLamp23/Sotrud/backend/internal/repository"
	"github.com/BlueLamp23/Sotrud/backend/internal/service"
)

// Options: источники статики. Достаточно одного из двух.
type Options struct {
	// StaticDir: папка с собранным фронтендом на диске.
	StaticDir string
	// StaticFS: фронтенд, вшитый в бинарник.
	StaticFS fs.FS
}

// Run поднимает сервер и блокируется до ошибки или остановки процесса.
func Run(cfg config.Config, opts Options) error {
	db, err := repository.NewDB(cfg.DSN())
	if err != nil {
		return err
	}
	defer db.Close()
	log.Println("DB connected:", cfg.DBPath)

	userRepo := repository.NewUserRepo(db)
	positionRepo := repository.NewPositionRepo(db)
	employeeRepo := repository.NewEmployeeRepo(db)
	appointmentRepo := repository.NewAppointmentRepo(db)

	authSvc := service.NewAuthService(userRepo)
	positionSvc := service.NewPositionService(positionRepo)
	employeeSvc := service.NewEmployeeService(employeeRepo)
	appointmentSvc := service.NewAppointmentService(appointmentRepo, employeeRepo, positionRepo)
	exportSvc := service.NewExportService(appointmentRepo, cfg.ExportDir)

	authH := handler.NewAuthHandler(authSvc)
	positionH := handler.NewPositionHandler(positionSvc)
	employeeH := handler.NewEmployeeHandler(employeeSvc)
	appointmentH := handler.NewAppointmentHandler(appointmentSvc)
	exportH := handler.NewExportHandler(exportSvc)

	router := handler.NewRouter(
		authH, positionH, employeeH, appointmentH, exportH,
		authSvc, opts.StaticDir, opts.StaticFS,
	)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Server started: http://localhost:%s", cfg.Port)
	return server.ListenAndServe()
}
