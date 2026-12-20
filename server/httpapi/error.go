package httpapi

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/store"
)

const RequestIDHeader = "X-Request-ID"

const MsgSomethingWrong = "Something went wrong."

const msgBusy = "bigRAG is busy; try again in a moment."

type Error struct {
	Status     int
	Code       string
	Message    string
	RetryAfter time.Duration
	Err        error
}

type errorBody struct {
	Error string `json:"error"`
	Code  string `json:"code,omitzero"`
}

type fieldsBody struct {
	Error  string           `json:"error"`
	Errors form.FieldErrors `json:"errors"`
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (e *Error) Respond(w http.ResponseWriter) {
	if e.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(e.RetryAfter/time.Second)))
	}
	_ = WriteJSON(w, e.Status, errorBody{Error: e.Message, Code: e.Code})
}

var (
	ErrUnreadable    = &Error{Status: http.StatusBadRequest, Message: "That request couldn't be read."}
	ErrNotSignedIn   = &Error{Status: http.StatusUnauthorized, Message: "Not signed in."}
	ErrNotAllowed    = &Error{Status: http.StatusForbidden, Message: "You can't do that."}
	ErrRouteNotFound = &Error{Status: http.StatusNotFound, Message: "Not found."}
	ErrWrongMethod   = &Error{Status: http.StatusMethodNotAllowed, Message: "That method isn't allowed here."}
	ErrTooLarge      = &Error{Status: http.StatusRequestEntityTooLarge, Message: "That request is too large."}
	ErrBusy          = &Error{Status: http.StatusTooManyRequests, Message: msgBusy, RetryAfter: 5 * time.Second}
	errLocked        = &Error{Status: http.StatusServiceUnavailable, Message: msgBusy, RetryAfter: 5 * time.Second}
)

func ErrNotFound(kind string) *Error {
	return ErrMessage(http.StatusNotFound, fmt.Sprintf("No such %s.", kind))
}

func ErrMessage(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

func ErrCode(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func ErrUnavailable(message string) *Error {
	return ErrMessage(http.StatusServiceUnavailable, message)
}

func ErrInternal(err error) *Error {
	return &Error{Status: http.StatusInternalServerError, Message: MsgSomethingWrong, Err: err}
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		e      *Error
		fields form.FieldErrors
		pgErr  *pgconn.PgError
	)
	switch {
	case errors.As(err, &e):
	case errors.As(err, &fields):
		_ = WriteJSON(w, http.StatusUnprocessableEntity, fieldsBody{Error: form.Message, Errors: fields})
		return
	case errors.As(err, &pgErr) && pgErr.Code == store.LockNotAvailable:
		slog.Warn("waited too long for a lock", "error", err.Error())
		e = errLocked
	default:
		e = ErrInternal(err)
	}
	if e.Status == http.StatusInternalServerError {
		slog.Error("request failed",
			"request_id", r.Header.Get(RequestIDHeader),
			"method", r.Method,
			"path", r.URL.Path,
			"error", e.Error(),
		)
	}
	e.Respond(w)
}

func WriteJSON(w http.ResponseWriter, status int, v any) error {
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return ErrInternal(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
	return nil
}

func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}
