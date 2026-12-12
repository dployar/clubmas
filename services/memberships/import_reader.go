package memberships

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/web"
)

const (
	maxImportBytes = 16 << 20
	maxImportRows  = 5000
)

// ImportRow es una fila leída del archivo, antes de validarse.
type ImportRow struct {
	Line  int
	Email string
	Name  string
	// Phone es el WhatsApp opcional del empleado.
	Phone string
}

// ReadBeneficiaries lee un CSV o XLSX con las columnas email y nombre.
func ReadBeneficiaries(file *web.Upload) ([]ImportRow, []string, error) {
	records, err := readTable(file)
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, []string{"el archivo está vacío"}, nil
	}

	columns, problems := headerColumns(records[0], map[string]bool{
		"email": true, "nombre": true, "documento": false,
		"telefono": false, "whatsapp": false, "celular": false,
	})
	if len(problems) > 0 {
		return nil, problems, nil
	}

	rows := make([]ImportRow, 0, len(records)-1)
	for index, record := range records[1:] {
		email := strings.ToLower(strings.TrimSpace(valueAt(record, columns["email"])))
		name := strings.TrimSpace(valueAt(record, columns["nombre"]))
		if email == "" && name == "" {
			continue
		}

		rows = append(rows, ImportRow{Line: index + 2, Email: email, Name: name, Phone: phoneColumn(record, columns)})
		if len(rows) > maxImportRows {
			return nil, []string{"el archivo supera el máximo de 5000 filas"}, nil
		}
	}

	return rows, nil, nil
}

// ReadEmails lee la columna email para bajas masivas.
func ReadEmails(file *web.Upload) ([]string, error) {
	records, err := readTable(file)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, errors.New("el archivo está vacío")
	}

	columns, problems := headerColumns(records[0], map[string]bool{"email": true, "nombre": false, "documento": false})
	if len(problems) > 0 {
		return nil, errors.New(strings.Join(problems, "; "))
	}

	seen := map[string]bool{}
	emails := []string{}
	for _, record := range records[1:] {
		email := strings.ToLower(strings.TrimSpace(valueAt(record, columns["email"])))
		if email == "" || seen[email] {
			continue
		}
		seen[email] = true
		emails = append(emails, email)
	}

	return emails, nil
}

// phoneColumn devuelve el teléfono de la fila desde cualquiera de sus columnas.
func phoneColumn(record []string, columns map[string]int) string {
	for _, name := range []string{"telefono", "whatsapp", "celular"} {
		if index, ok := columns[name]; ok {
			if value := strings.TrimSpace(valueAt(record, index)); value != "" {
				return value
			}
		}
	}

	return ""
}

func readTable(file *web.Upload) ([][]string, error) {
	if file == nil {
		return nil, errors.New("falta el archivo")
	}
	if file.Size > maxImportBytes {
		return nil, errors.New("el archivo supera los 16 MiB")
	}

	switch strings.ToLower(filepath.Ext(file.Name)) {
	case ".csv":
		return readCSV(file)
	case ".xlsx":
		return readXLSX(file)
	default:
		return nil, errors.New("el archivo debe ser CSV o XLSX")
	}
}

func readCSV(file *web.Upload) ([][]string, error) {
	opened, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()

	data, err := io.ReadAll(io.LimitReader(opened, maxImportBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImportBytes {
		return nil, errors.New("el archivo supera los 16 MiB")
	}

	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	delimiter := ','
	if lineEnd := bytes.IndexByte(data, '\n'); lineEnd >= 0 {
		header := data[:lineEnd]
		if bytes.Contains(header, []byte(";")) && !bytes.Contains(header, []byte(",")) {
			delimiter = ';'
		}
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	return reader.ReadAll()
}

func readXLSX(file *web.Upload) ([][]string, error) {
	book, err := excelize.OpenFile(file.Path())
	if err != nil {
		return nil, err
	}
	defer book.Close()

	sheets := book.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("el archivo no tiene hojas")
	}

	return book.GetRows(sheets[0])
}

func headerColumns(header []string, allowed map[string]bool) (map[string]int, []string) {
	columns := map[string]int{}
	problems := []string{}

	for index, raw := range header {
		name := normalizeHeader(raw)
		if name == "" {
			continue
		}
		if _, ok := allowed[name]; !ok {
			problems = append(problems, "columna desconocida: "+raw)
			continue
		}
		columns[name] = index
	}

	for name, required := range allowed {
		if required {
			if _, ok := columns[name]; !ok {
				problems = append(problems, "falta la columna obligatoria: "+name)
			}
		}
	}

	return columns, problems
}

func normalizeHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n", "ü", "u")
	return replacer.Replace(value)
}

func valueAt(record []string, index int) string {
	if index < 0 || index >= len(record) {
		return ""
	}

	return record[index]
}
