package businesshours

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"app/models"
)

func TestParseAcceptsValidScheduleAndPreservesStoredFormat(t *testing.T) {
	raw := `{"lunes":" 08:00 - 18:00 ","miercoles":"22:00-02:00","domingo":"09:00-13:00"}`
	schedule, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := models.JSON{
		"lunes":     "08:00-18:00",
		"miercoles": "22:00-02:00",
		"domingo":   "09:00-13:00",
	}
	if !reflect.DeepEqual(schedule, want) {
		t.Fatalf("Parse() = %#v, want %#v", schedule, want)
	}
}

func TestParseAcceptsEmptySchedule(t *testing.T) {
	schedule, err := Parse("   ")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(schedule) != 0 {
		t.Fatalf("Parse() = %#v, want empty object", schedule)
	}
}

func TestParseRejectsInvalidPayloads(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "malformed JSON", raw: `{"lunes":`, want: "objeto JSON válido"},
		{name: "not an object", raw: `["lunes"]`, want: "objeto JSON"},
		{name: "unknown day", raw: `{"feriado":"08:00-18:00"}`, want: "no es válido"},
		{name: "non-string value", raw: `{"lunes":900}`, want: "formato HH:mm-HH:mm"},
		{name: "invalid clock", raw: `{"lunes":"25:00-18:00"}`, want: "horas válidas"},
		{name: "single digit hour", raw: `{"lunes":"8:00-18:00"}`, want: "horas válidas"},
		{name: "equal opening and closing", raw: `{"martes":"08:00-08:00"}`, want: "no puede ser la misma"},
		{name: "missing closing time", raw: `{"miercoles":"08:00"}`, want: "formato HH:mm-HH:mm"},
		{name: "duplicate day", raw: `{"jueves":"08:00-12:00","jueves":"13:00-18:00"}`, want: "repetido"},
		{name: "trailing data", raw: `{"viernes":"08:00-18:00"} extra`, want: "datos adicionales"},
		{name: "too large", raw: `{"lunes":"08:00-18:00"` + strings.Repeat(" ", MaxScheduleBytes) + `}`, want: "demasiado extenso"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.raw)
			if err == nil {
				t.Fatal("Parse() expected an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse() error = %q, want substring %q", err.Error(), tc.want)
			}
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("Parse() error type = %T, want *ValidationError", err)
			}
		})
	}
}

func TestParseAllowsOvernightRange(t *testing.T) {
	schedule, err := Parse(`{"sabado":"22:00-02:00"}`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if schedule["sabado"] != "22:00-02:00" {
		t.Fatalf("sabado = %v", schedule["sabado"])
	}
}

func TestParsePreservesMultipleRangesPerDay(t *testing.T) {
	schedule, err := Parse(`{"lunes":" 08:00 - 12:00 , 14:00 - 18:00 "}`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if schedule["lunes"] != "08:00-12:00,14:00-18:00" {
		t.Fatalf("lunes = %v", schedule["lunes"])
	}
}

func TestParseRejectsInvalidMultiRange(t *testing.T) {
	cases := []string{
		`{"lunes":"08:00-12:00,"}`,
		`{"lunes":"08:00-12:00,14:00"}`,
		`{"lunes":"08:00-12:00,14:00-14:00"}`,
		`{"lunes":"08:00-12:00,25:00-18:00"}`,
	}
	for _, raw := range cases {
		if _, err := Parse(raw); err == nil {
			t.Fatalf("Parse(%s) expected an error", raw)
		}
	}
}

func TestValidateChecksDecodedSchedule(t *testing.T) {
	if err := Validate(models.JSON{"lunes": "08:00-18:00"}); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if err := Validate(models.JSON{"lunes": "08:00-08:00"}); err == nil {
		t.Fatal("Validate() expected an error")
	}
	if err := Validate(models.JSON{"otro": "08:00-18:00"}); err == nil {
		t.Fatal("Validate() expected an unknown day error")
	}
}

func TestDayLabel(t *testing.T) {
	if got := DayLabel("miercoles"); got != "miércoles" {
		t.Fatalf("DayLabel() = %q", got)
	}
	if got := DayLabel("sabado"); got != "sábado" {
		t.Fatalf("DayLabel() = %q", got)
	}
}
