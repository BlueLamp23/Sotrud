package handler

// HTTP-обёртки выгрузки (лабораторная работа №5).

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/BlueLamp23/Sotrud/backend/internal/service"
)

// ExportHandler. «приёмщик экспорта».
type ExportHandler struct {
	svc *service.ExportService
}

func NewExportHandler(svc *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc}
}

// Export. GET /api/export.
//
// Без параметров: создаёт все четыре файла в out/ и возвращает их список.
//
//	{"files":[{"name":"data.json","format":"json","size":1234}, ...]}
//
// С параметром ?format=json|csv|xml|yaml: создаёт те же четыре файла
// и отдаёт запрошенный как скачиваемый файл.
func (h *ExportHandler) Export(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")

	if format == "" {
		infos, err := h.svc.WriteAll(r.Context())
		if err != nil {
			writeServiceError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"dir":   h.svc.Dir(),
			"files": infos,
		})
		return
	}

	info, data, err := h.svc.File(r.Context(), format)
	if err != nil {
		if errors.Is(err, service.ErrUnsupportedFormat) {
			writeError(w, http.StatusBadRequest, "unsupported format")
			return
		}
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", h.svc.ContentType(info.Format))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", info.Name))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		// Клиент мог оборвать соединение, писать уже некуда.
		return
	}
}
