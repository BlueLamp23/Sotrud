package service

// Выгрузка данных (лабораторная работа №5).
//
// Идея: сервис один раз читает строки из базы и превращает их в нейтральное
// дерево Record → Field. Дальше четыре сериализатора (JSON, CSV, XML, YAML)
// обходят это дерево. Чтобы добавить поле в выгрузку, правится только
// Build; чтобы поменять таблицу, только repository.ExportRows.
// Сериализаторы при этом не меняются, требование «код универсален».

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BlueLamp23/Sotrud/backend/internal/repository"
)

// ErrUnsupportedFormat: запрошен формат, которого нет в выгрузке.
var ErrUnsupportedFormat = errors.New("unsupported export format")

// exportFormats задаёт порядок, в котором форматы перечисляются в интерфейсе.
var exportFormats = []string{"json", "csv", "xml", "yaml"}

var exportFileNames = map[string]string{
	"json": "data.json",
	"csv":  "data.csv",
	"xml":  "data.xml",
	"yaml": "data.yaml",
}

var exportContentTypes = map[string]string{
	"json": "application/json; charset=utf-8",
	"csv":  "text/csv; charset=utf-8",
	"xml":  "application/xml; charset=utf-8",
	"yaml": "text/yaml; charset=utf-8",
}

// Kind: тип значения в дереве выгрузки.
// Нужен, чтобы JSON и YAML отдавали числа и булевы значения без кавычек,
// а NULL не превращался в пустую строку.
type Kind int

const (
	KindText Kind = iota
	KindNumber
	KindBool
	KindNull
)

// Field: узел выгрузки: либо простое значение, либо вложенный объект.
type Field struct {
	Key      string
	Kind     Kind
	Value    string
	Children []Field
}

// Record: одна строка выгрузки. Срез, а не map: порядок полей важен для CSV.
type Record []Field

// FileInfo: сведения о созданном файле (уходит в JSON-ответ и в консоль CLI).
type FileInfo struct {
	Name   string `json:"name"`
	Format string `json:"format"`
	Size   int    `json:"size"`
}

// ExportService: выгрузка назначений вместе с сотрудниками и должностями.
type ExportService struct {
	repo *repository.AppointmentRepo
	dir  string
}

func NewExportService(repo *repository.AppointmentRepo, dir string) *ExportService {
	if dir == "" {
		dir = "../out"
	}
	return &ExportService{repo: repo, dir: dir}
}

// Dir: папка, куда складываются файлы.
func (s *ExportService) Dir() string {
	return s.dir
}

// ContentType. MIME-тип для отдачи файла по HTTP.
func (s *ExportService) ContentType(format string) string {
	if value, ok := exportContentTypes[format]; ok {
		return value
	}
	return "application/octet-stream"
}

// Formats: список поддерживаемых форматов.
func (s *ExportService) Formats() []string {
	return append([]string(nil), exportFormats...)
}

// Build собирает строки выгрузки из базы.
// Состав полей задаётся здесь: вложенные объекты employee и position.
func (s *ExportService) Build(ctx context.Context) ([]Record, error) {
	rows, err := s.repo.ExportRows(ctx)
	if err != nil {
		return nil, err
	}

	records := make([]Record, 0, len(rows))
	for _, row := range rows {
		records = append(records, Record{
			{Key: "id", Kind: KindNumber, Value: strconv.FormatInt(row.ID, 10)},
			{Key: "start_date", Kind: KindText, Value: row.StartDate},
			nullField("end_date", row.EndDate),
			{Key: "employee", Children: Record{
				{Key: "id", Kind: KindNumber, Value: strconv.FormatInt(row.EmployeeID, 10)},
				{Key: "full_name", Kind: KindText, Value: row.FullName},
				nullField("phone", row.Phone),
				nullField("email", row.Email),
				{Key: "status", Kind: KindText, Value: row.Status},
			}},
			{Key: "position", Children: Record{
				{Key: "id", Kind: KindNumber, Value: strconv.FormatInt(row.PositionID, 10)},
				{Key: "title", Kind: KindText, Value: row.Title},
				{Key: "is_active", Kind: KindBool, Value: strconv.FormatBool(row.IsActive)},
			}},
		})
	}

	return records, nil
}

// nullField: поле из *string: nil превращается в NULL, а не в пустую строку.
func nullField(key string, value *string) Field {
	if value == nil {
		return Field{Key: key, Kind: KindNull}
	}
	return Field{Key: key, Kind: KindText, Value: *value}
}

// WriteAll создаёт все четыре файла в папке выгрузки.
func (s *ExportService) WriteAll(ctx context.Context) ([]FileInfo, error) {
	_, infos, err := s.renderAll(ctx)
	return infos, err
}

// File создаёт все четыре файла и возвращает данные того формата, который просили.
// Так любое скачивание из интерфейса оставляет в out/ полный комплект.
func (s *ExportService) File(ctx context.Context, format string) (FileInfo, []byte, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if _, ok := exportFileNames[format]; !ok {
		return FileInfo{}, nil, ErrUnsupportedFormat
	}

	data, infos, err := s.renderAll(ctx)
	if err != nil {
		return FileInfo{}, nil, err
	}

	for _, info := range infos {
		if info.Format == format {
			return info, data[format], nil
		}
	}

	return FileInfo{}, nil, ErrUnsupportedFormat
}

// renderAll: общий путь: собрать, сериализовать, записать на диск.
func (s *ExportService) renderAll(ctx context.Context) (map[string][]byte, []FileInfo, error) {
	records, err := s.Build(ctx)
	if err != nil {
		return nil, nil, err
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create export dir %q: %w", s.dir, err)
	}

	data := make(map[string][]byte, len(exportFormats))
	infos := make([]FileInfo, 0, len(exportFormats))

	for _, format := range exportFormats {
		payload, err := serialize(format, records)
		if err != nil {
			return nil, nil, fmt.Errorf("serialize %s: %w", format, err)
		}

		name := exportFileNames[format]
		path := filepath.Join(s.dir, name)
		if err := os.WriteFile(path, payload, 0o644); err != nil {
			return nil, nil, fmt.Errorf("write %s: %w", path, err)
		}

		data[format] = payload
		infos = append(infos, FileInfo{Name: name, Format: format, Size: len(payload)})
	}

	return data, infos, nil
}

func serialize(format string, records []Record) ([]byte, error) {
	switch format {
	case "json":
		return toJSON(records)
	case "csv":
		return toCSV(records)
	case "xml":
		return toXML(records)
	case "yaml":
		return toYAML(records), nil
	default:
		return nil, ErrUnsupportedFormat
	}
}

// JSON

func toJSON(records []Record) ([]byte, error) {
	list := make([]map[string]any, 0, len(records))
	for _, record := range records {
		list = append(list, recordToMap(record))
	}

	payload, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return nil, err
	}

	return append(payload, '\n'), nil
}

func recordToMap(record Record) map[string]any {
	result := make(map[string]any, len(record))
	for _, field := range record {
		if field.Children != nil {
			result[field.Key] = recordToMap(field.Children)
			continue
		}

		switch field.Kind {
		case KindNumber:
			if number, err := strconv.ParseInt(field.Value, 10, 64); err == nil {
				result[field.Key] = number
				continue
			}
			result[field.Key] = field.Value
		case KindBool:
			result[field.Key] = field.Value == "true"
		case KindNull:
			result[field.Key] = nil
		default:
			result[field.Key] = field.Value
		}
	}
	return result
}

// CSV

// toCSV делает плоскую таблицу: вложенные объекты разворачиваются
// в колонки вида employee_full_name, так связанные данные попадают
// в одну строку, как требует задание.
func toCSV(records []Record) ([]byte, error) {
	var buffer bytes.Buffer

	// BOM: без него Excel открывает UTF-8 как «кракозябры».
	buffer.WriteString("\xEF\xBB\xBF")

	writer := csv.NewWriter(&buffer)

	columns := csvColumns(records)
	if err := writer.Write(columns); err != nil {
		return nil, err
	}

	for _, record := range records {
		values := make(map[string]string, len(columns))
		flattenRecord(record, "", values)

		row := make([]string, 0, len(columns))
		for _, column := range columns {
			row = append(row, values[column])
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// csvColumns собирает список колонок в порядке первого появления.
func csvColumns(records []Record) []string {
	seen := make(map[string]bool)
	var columns []string

	for _, record := range records {
		for _, field := range record {
			for _, key := range fieldKeys(field, "") {
				if !seen[key] {
					seen[key] = true
					columns = append(columns, key)
				}
			}
		}
	}

	return columns
}

func fieldKeys(field Field, prefix string) []string {
	key := field.Key
	if prefix != "" {
		key = prefix + "_" + field.Key
	}
	if field.Children == nil {
		return []string{key}
	}

	var keys []string
	for _, child := range field.Children {
		keys = append(keys, fieldKeys(child, key)...)
	}
	return keys
}

func flattenRecord(record Record, prefix string, into map[string]string) {
	for _, field := range record {
		key := field.Key
		if prefix != "" {
			key = prefix + "_" + field.Key
		}

		if field.Children != nil {
			flattenRecord(field.Children, key, into)
			continue
		}

		if field.Kind == KindNull {
			into[key] = ""
			continue
		}
		into[key] = field.Value
	}
}

// XML

func toXML(records []Record) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString(xml.Header)

	encoder := xml.NewEncoder(&buffer)
	encoder.Indent("", "  ")

	root := xml.StartElement{Name: xml.Name{Local: "appointments"}}
	if err := encoder.EncodeToken(root); err != nil {
		return nil, err
	}

	item := xml.StartElement{Name: xml.Name{Local: "appointment"}}
	for _, record := range records {
		if err := encoder.EncodeToken(item); err != nil {
			return nil, err
		}
		if err := encodeXMLRecord(encoder, record); err != nil {
			return nil, err
		}
		if err := encoder.EncodeToken(item.End()); err != nil {
			return nil, err
		}
	}

	if err := encoder.EncodeToken(root.End()); err != nil {
		return nil, err
	}
	if err := encoder.Flush(); err != nil {
		return nil, err
	}

	buffer.WriteByte('\n')
	return buffer.Bytes(), nil
}

func encodeXMLRecord(encoder *xml.Encoder, record Record) error {
	for _, field := range record {
		element := xml.StartElement{Name: xml.Name{Local: field.Key}}

		if err := encoder.EncodeToken(element); err != nil {
			return err
		}

		if field.Children != nil {
			if err := encodeXMLRecord(encoder, field.Children); err != nil {
				return err
			}
		} else if field.Kind != KindNull {
			if err := encoder.EncodeToken(xml.CharData(field.Value)); err != nil {
				return err
			}
		}

		if err := encoder.EncodeToken(element.End()); err != nil {
			return err
		}
	}
	return nil
}

// YAML

// toYAML пишет YAML вручную: структура простая (список объектов с одним
// уровнем вложенности), а внешняя библиотека потянула бы лишнюю зависимость.
// Строки всегда в двойных кавычках, числа и булевы, без кавычек.
func toYAML(records []Record) []byte {
	var buffer strings.Builder

	for _, record := range records {
		for index, field := range record {
			prefix := "  "
			if index == 0 {
				prefix = "- "
			}

			if field.Children != nil {
				buffer.WriteString(prefix + field.Key + ":\n")
				emitYAMLFields(&buffer, field.Children, "    ")
				continue
			}

			buffer.WriteString(prefix + field.Key + ": " + yamlScalar(field) + "\n")
		}
	}

	return []byte(buffer.String())
}

func emitYAMLFields(buffer *strings.Builder, record Record, indent string) {
	for _, field := range record {
		if field.Children != nil {
			buffer.WriteString(indent + field.Key + ":\n")
			emitYAMLFields(buffer, field.Children, indent+"  ")
			continue
		}
		buffer.WriteString(indent + field.Key + ": " + yamlScalar(field) + "\n")
	}
}

func yamlScalar(field Field) string {
	switch field.Kind {
	case KindNull:
		return "null"
	case KindNumber:
		return field.Value
	case KindBool:
		if field.Value == "true" {
			return "true"
		}
		return "false"
	default:
		// strconv.Quote даёт корректные двойные кавычки с экранированием.
		return strconv.Quote(field.Value)
	}
}
