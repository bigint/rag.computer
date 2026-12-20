package httpapi

import (
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/form"
)

const MaxOffset = 10000

var ErrBadCursor = &Error{Status: http.StatusBadRequest, Message: "That cursor is invalid."}

type Cursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uuid.UUID `json:"id"`
}

type Page struct {
	Limit        int
	Offset       int
	Cursor       *Cursor
	IncludeTotal bool
}

func ReadPage(r *http.Request, defaultLimit, maxLimit int) (Page, error) {
	query := r.URL.Query()
	var invalid form.FieldErrors
	limit, ok := QueryInt(query, "limit", defaultLimit)
	if !ok || limit < 1 || limit > maxLimit {
		invalid.Add("limit", fmt.Sprintf("must be a whole number from 1 to %d", maxLimit))
	}
	offset, ok := QueryInt(query, "offset", 0)
	if !ok || offset < 0 || offset > MaxOffset {
		invalid.Add("offset", fmt.Sprintf("must be a whole number from 0 to %d", MaxOffset))
	}
	includeTotal, ok := QueryBool(query, "include_total", false)
	if !ok {
		invalid.Add("include_total", "must be true or false")
	}
	if err := invalid.Err(); err != nil {
		return Page{}, err
	}
	page := Page{Limit: limit, Offset: offset, IncludeTotal: includeTotal}
	if raw := query.Get("cursor"); raw != "" {
		cursor, err := DecodeCursor(raw)
		if err != nil {
			return Page{}, err
		}
		page.Cursor = &cursor
	}
	return page, nil
}

func EncodeCursor(c Cursor) string {
	body, _ := json.Marshal(cursorText{CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339Nano), ID: c.ID.String()})
	return base64.RawURLEncoding.EncodeToString(body)
}

func DecodeCursor(raw string) (Cursor, error) {
	body, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return Cursor{}, ErrBadCursor
	}
	var text cursorText
	if err := json.Unmarshal(body, &text); err != nil {
		return Cursor{}, ErrBadCursor
	}
	createdAt, err := time.Parse(time.RFC3339Nano, text.CreatedAt)
	if err != nil {
		return Cursor{}, ErrBadCursor
	}
	id, err := uuid.Parse(text.ID)
	if err != nil {
		return Cursor{}, ErrBadCursor
	}
	return Cursor{CreatedAt: createdAt.UTC(), ID: id}, nil
}

type cursorText struct {
	CreatedAt string `json:"created_at"`
	ID        string `json:"id"`
}
