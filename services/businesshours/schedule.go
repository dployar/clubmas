// Package businesshours validates and parses the weekly schedule JSON shared by
// merchant branches and benefits.
package businesshours

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"app/models"
)

// MaxScheduleBytes limits the accepted JSON payload size.
const MaxScheduleBytes = 4096

// ValidationError is a user-facing validation failure.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

var allowedDays = map[string]struct{}{
	"lunes":     {},
	"martes":    {},
	"miercoles": {},
	"jueves":    {},
	"viernes":   {},
	"sabado":    {},
	"domingo":   {},
}

var dayLabels = map[string]string{
	"lunes":     "lunes",
	"martes":    "martes",
	"miercoles": "miércoles",
	"jueves":    "jueves",
	"viernes":   "viernes",
	"sabado":    "sábado",
	"domingo":   "domingo",
}

// DayLabel returns the Spanish label for a day key.
func DayLabel(day string) string {
	if label, ok := dayLabels[day]; ok {
		return label
	}
	return day
}

// Parse validates a weekly schedule JSON payload and returns the normalized
// stored object. The stored format remains {"lunes":"08:00-18:00", ...}; each
// day may contain one or more comma-separated ranges.
func Parse(raw string) (models.JSON, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return models.JSON{}, nil
	}
	if len(trimmed) > MaxScheduleBytes {
		return nil, invalid("El horario es demasiado extenso.")
	}

	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()

	token, err := decoder.Token()
	if err != nil {
		return nil, invalid("El horario debe ser un objeto JSON válido.")
	}
	delim, ok := token.(json.Delim)
	if !ok || delim != '{' {
		return nil, invalid("El horario debe ser un objeto JSON con días como claves.")
	}

	schedule := models.JSON{}
	seen := map[string]bool{}
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, invalid("El horario debe ser un objeto JSON válido.")
		}
		day, ok := keyToken.(string)
		if !ok {
			return nil, invalid("El horario debe ser un objeto JSON válido.")
		}
		if seen[day] {
			return nil, invalid(fmt.Sprintf("El día %q está repetido en el horario.", day))
		}
		seen[day] = true

		if _, ok := allowedDays[day]; !ok {
			return nil, invalid(fmt.Sprintf("El día %q no es válido. Usá lunes a domingo en minúsculas.", day))
		}

		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, invalid("El horario debe ser un objeto JSON válido.")
		}
		text, ok := value.(string)
		if !ok {
			return nil, invalid(fmt.Sprintf("El horario de %s debe tener formato HH:mm-HH:mm.", DayLabel(day)))
		}
		normalized, err := validateRange(day, text)
		if err != nil {
			return nil, err
		}
		schedule[day] = normalized
	}

	closing, err := decoder.Token()
	if err != nil {
		return nil, invalid("El horario debe ser un objeto JSON válido.")
	}
	if closingDelim, ok := closing.(json.Delim); !ok || closingDelim != '}' {
		return nil, invalid("El horario debe ser un objeto JSON válido.")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, invalid("El horario contiene datos adicionales después del objeto JSON.")
	}

	return schedule, nil
}

// Validate validates an already decoded weekly schedule object.
func Validate(schedule models.JSON) error {
	for day, value := range schedule {
		if _, ok := allowedDays[day]; !ok {
			return invalid(fmt.Sprintf("El día %q no es válido. Usá lunes a domingo en minúsculas.", day))
		}
		text, ok := value.(string)
		if !ok {
			return invalid(fmt.Sprintf("El horario de %s debe tener formato HH:mm-HH:mm.", DayLabel(day)))
		}
		if _, err := validateRange(day, text); err != nil {
			return err
		}
	}
	return nil
}

func validateRange(day, value string) (string, error) {
	label := DayLabel(day)
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", invalid(fmt.Sprintf("El horario de %s debe tener formato HH:mm-HH:mm.", label))
	}
	segments := strings.Split(trimmed, ",")
	normalized := make([]string, 0, len(segments))
	for _, segment := range segments {
		parts := strings.Split(strings.TrimSpace(segment), "-")
		if len(parts) != 2 {
			return "", invalid(fmt.Sprintf("El horario de %s debe tener formato HH:mm-HH:mm.", label))
		}
		from := strings.TrimSpace(parts[0])
		to := strings.TrimSpace(parts[1])
		if !validClock(from) || !validClock(to) {
			return "", invalid(fmt.Sprintf("El horario de %s debe usar horas válidas en formato HH:mm (00:00 a 23:59).", label))
		}
		if from == to {
			return "", invalid(fmt.Sprintf("La hora de apertura y cierre de %s no puede ser la misma.", label))
		}
		normalized = append(normalized, from+"-"+to)
	}
	return strings.Join(normalized, ","), nil
}

func validClock(value string) bool {
	if len(value) != 5 || value[2] != ':' {
		return false
	}
	for i, character := range value {
		if i == 2 {
			continue
		}
		if character < '0' || character > '9' {
			return false
		}
	}
	hour := int(value[0]-'0')*10 + int(value[1]-'0')
	minute := int(value[3]-'0')*10 + int(value[4]-'0')
	return hour <= 23 && minute <= 59
}

func invalid(message string) error {
	return &ValidationError{Message: message}
}
