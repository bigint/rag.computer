package model

import (
	"reflect"

	"github.com/google/uuid"
)

type Created struct {
	ID uuid.UUID `json:"id"`
}

type Status struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func commonDeclarations() []declaration {
	return []declaration{
		typeOf(Created{}),
		typeOf(Status{}),
		{name: "JsonValue", typ: reflect.TypeFor[any](), literal: jsonValue},
	}
}
