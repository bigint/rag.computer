package model

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

func Typescript() string {
	decls := declarations()
	names := make(map[reflect.Type]string, len(decls))
	for _, d := range decls {
		if _, taken := names[d.typ]; taken && d.literal == "" {
			panic("types: " + d.typ.String() + " is declared twice")
		}
		names[d.typ] = d.name
	}
	slices.SortFunc(decls, func(a, b declaration) int { return strings.Compare(a.name, b.name) })
	var out strings.Builder
	out.WriteString("// Made by `bigrag types`; do not edit.\n")
	for _, d := range decls {
		fmt.Fprintf(&out, "\nexport type %s = %s;\n", d.name, d.body(names))
	}
	return out.String()
}

type declaration struct {
	name    string
	typ     reflect.Type
	values  []any
	literal string
}

func typeOf(v any) declaration {
	t := reflect.TypeOf(v)
	return declaration{name: exported(t.Name()), typ: t}
}

func typeAs(name string, v any) declaration {
	return declaration{name: name, typ: reflect.TypeOf(v)}
}

func enumOf(values ...any) declaration {
	t := reflect.TypeOf(values[0])
	return declaration{name: exported(t.Name()), typ: t, values: values}
}

func enumAs(name string, values ...any) declaration {
	return declaration{name: name, typ: reflect.TypeOf(values[0]), values: values}
}

func exported(name string) string {
	r, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r)) + name[size:]
}

const jsonValue = "number | string | boolean | Array<JsonValue> | { [key in string]: JsonValue } | null"

func declarations() []declaration {
	return slices.Concat(
		commonDeclarations(),
		authDeclarations(),
		usersDeclarations(),
		apikeysDeclarations(),
		mcpserversDeclarations(),
		preferencesDeclarations(),
		settingsDeclarations(),
		accessDeclarations(),
		auditDeclarations(),
		presetsDeclarations(),
		collectionsDeclarations(),
		statsDeclarations(),
		documentsDeclarations(),
		uploadsDeclarations(),
		queryDeclarations(),
		vectorsDeclarations(),
		evaluationDeclarations(),
		chatDeclarations(),
		webhooksDeclarations(),
		connectorsDeclarations(),
		healthDeclarations(),
	)
}

func (d declaration) body(names map[reflect.Type]string) string {
	switch {
	case d.literal != "":
		return d.literal
	case d.values != nil:
		return tsUnion(d.values)
	case d.typ.Kind() == reflect.Struct:
		return "{ " + strings.Join(tsFields(d.typ, names), ", ") + ", }"
	case d.typ.Kind() == reflect.Map:
		return "{ [key in string]: " + tsType(d.typ.Elem(), names) + " }"
	}
	panic("types: no TypeScript for " + d.name)
}

func tsUnion(values []any) string {
	words := make([]string, 0, len(values))
	for _, value := range values {
		word, err := json.Marshal(value)
		if err != nil {
			panic(fmt.Sprintf("types: write %v: %v", value, err))
		}
		words = append(words, string(word))
	}
	return strings.Join(words, " | ")
}

func tsFields(t reflect.Type, names map[reflect.Type]string) []string {
	var own, embedded []string
	for f := range t.Fields() {
		tag := f.Tag.Get("json")
		if !f.IsExported() || tag == "-" {
			continue
		}
		name, options, _ := strings.Cut(tag, ",")
		opts := strings.Split(options, ",")
		if slices.Contains(opts, "embed") || (f.Anonymous && name == "") {
			inner := f.Type
			if inner.Kind() == reflect.Pointer {
				inner = inner.Elem()
			}
			embedded = append(embedded, tsFields(inner, names)...)
			continue
		}
		if name == "" {
			name = f.Name
		}
		var optional, nullable bool
		switch f.Tag.Get("ts") {
		case "optional":
			optional = true
		case "nullable":
			optional, nullable = true, true
		case "":
			optional = slices.Contains(opts, "omitzero") || slices.Contains(opts, "omitempty")
		default:
			panic("types: unknown ts tag on " + t.Name() + "." + f.Name)
		}
		ft := f.Type
		if optional && !nullable && ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if optional {
			name += "?"
		}
		own = append(own, name+": "+tsType(ft, names))
	}
	return append(own, embedded...)
}

func tsType(t reflect.Type, names map[reflect.Type]string) string {
	if name, ok := names[t]; ok {
		return name
	}
	switch t {
	case reflect.TypeFor[jsontext.Value]():
		return "JsonValue"
	case reflect.TypeFor[time.Time](), reflect.TypeFor[uuid.UUID]():
		return "string"
	}
	switch t.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "number"
	case reflect.String:
		return "string"
	case reflect.Pointer:
		return tsType(t.Elem(), names) + " | null"
	case reflect.Slice, reflect.Array:
		return "Array<" + tsType(t.Elem(), names) + ">"
	case reflect.Map:
		return "{ [key in string]: " + tsType(t.Elem(), names) + " }"
	case reflect.Interface:
		return "JsonValue"
	}
	panic("types: no TypeScript for " + t.String())
}
