package httpapi

import (
	"bytes"
	"encoding"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/google/uuid"
)

const MaxJSONBody = 1 << 20

var errBodyTooLarge = errors.New("the body is too large")

func ReadBody(r *http.Request, limit int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r.Body, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errBodyTooLarge
	}
	return data, nil
}

func ReadJSON[T any](r *http.Request) (T, error) {
	return ReadJSONLimit[T](r, MaxJSONBody)
}

func ReadJSONLimit[T any](r *http.Request, maxBytes int) (T, error) {
	var v T
	body, err := ReadBody(r, maxBytes)
	if errors.Is(err, errBodyTooLarge) {
		return v, ErrTooLarge
	}
	if err != nil || hasNul(body) {
		return v, ErrUnreadable
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return v, ErrUnreadable
	}
	return v, nil
}

func hasNul(text []byte) bool {
	rest := text
	for {
		at := bytes.IndexByte(rest, '\\')
		if at < 0 || at+1 >= len(rest) {
			return false
		}
		escape := rest[at+1:]
		if bytes.HasPrefix(escape, []byte("u0000")) {
			return true
		}
		rest = escape[1:]
	}
}

func PathUUID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		return uuid.UUID{}, ErrUnreadable
	}
	return id, nil
}

func QueryUUID(query url.Values, name string) (*uuid.UUID, error) {
	if !query.Has(name) {
		return nil, nil
	}
	id, err := uuid.Parse(query.Get(name))
	if err != nil {
		return nil, ErrUnreadable
	}
	return &id, nil
}

func QueryText(query url.Values, name string, v encoding.TextUnmarshaler) (bool, error) {
	if !query.Has(name) {
		return false, nil
	}
	if err := v.UnmarshalText([]byte(query.Get(name))); err != nil {
		return true, ErrUnreadable
	}
	return true, nil
}

func QueryRequired(query url.Values, name string, v encoding.TextUnmarshaler) error {
	found, err := QueryText(query, name, v)
	if err == nil && !found {
		return ErrUnreadable
	}
	return err
}

func QueryInt(query url.Values, name string, fallback int) (int, bool) {
	raw := query.Get(name)
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return n, true
}

func QueryBool(query url.Values, name string, fallback bool) (bool, bool) {
	raw := query.Get(name)
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, false
	}
	return value, true
}
