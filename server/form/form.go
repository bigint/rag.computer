package form

import (
	"maps"
	"slices"
	"strings"
)

const Message = "Some fields need attention."

type FieldErrors map[string][]string

func Invalid(field string, message string) FieldErrors {
	return FieldErrors{field: {message}}
}

func (e *FieldErrors) Add(field string, message string) {
	if *e == nil {
		*e = FieldErrors{}
	}
	(*e)[field] = append((*e)[field], message)
}

func (e FieldErrors) Err() error {
	if len(e) == 0 {
		return nil
	}
	return e
}

func (e FieldErrors) Error() string {
	var out strings.Builder
	out.WriteString("validation failed: ")
	first := true
	for _, field := range slices.Sorted(maps.Keys(e)) {
		for _, message := range e[field] {
			if !first {
				out.WriteString("; ")
			}
			first = false
			out.WriteString(field)
			out.WriteString(" ")
			out.WriteString(message)
		}
	}
	return out.String()
}
