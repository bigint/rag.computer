package accesslog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

type Filter struct {
	Action       string
	ActorID      *uuid.UUID
	Collection   string
	Method       string
	Path         string
	StatusFamily int
	Success      *bool
}

const entryColumns = `id, actor_id, actor_email, api_key_id, api_key_name, auth_method, action, resource_type,
    resource_id, collection_name, method, path, route, status_code, success, round(latency_ms::numeric, 2)::float8,
    request_id, metadata, ip, user_agent, created_at`

type where struct {
	clauses []string
	args    []any
}

func (w *where) add(clause string, args ...any) {
	for _, arg := range args {
		w.args = append(w.args, arg)
		clause = strings.Replace(clause, "?", fmt.Sprintf("$%d", len(w.args)), 1)
	}
	w.clauses = append(w.clauses, clause)
}

func (w *where) sql() string {
	return strings.Join(w.clauses, " AND ")
}

func ragActions(w *where) {
	w.add("action = ANY(?)", Actions)
}

func (f Filter) where() *where {
	w := &where{}
	ragActions(w)
	if f.Action != "" {
		w.add("action = ?", f.Action)
	}
	if f.ActorID != nil {
		w.add("actor_id = ?", *f.ActorID)
	}
	if f.Collection != "" {
		w.add("collection_name = ?", f.Collection)
	}
	if f.Method != "" {
		w.add("method = ?", strings.ToUpper(f.Method))
	}
	if f.Path != "" {
		w.add("path ILIKE ?", "%"+escapeLike(f.Path)+"%")
	}
	if f.StatusFamily >= 1 && f.StatusFamily <= 5 {
		low := f.StatusFamily * 100
		w.add("status_code >= ? AND status_code < ?", low, low+100)
	}
	if f.Success != nil {
		w.add("success = ?", *f.Success)
	}
	return w
}

func escapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(text)
}

func List(ctx context.Context, db store.DB, f Filter, page httpapi.Page) (model.AccessLogList, error) {
	w := f.where()
	out := model.AccessLogList{Entries: []model.AccessLogEntry{}}
	if page.IncludeTotal {
		var total int
		err := db.QueryRow(ctx, "SELECT count(*) FROM access_log WHERE "+w.sql(), w.args...).Scan(&total)
		if err != nil {
			return out, err
		}
		out.Total = &total
	}
	offset := page.Offset
	if page.Cursor != nil {
		w.add("(created_at, id) < (?, ?)", page.Cursor.CreatedAt, page.Cursor.ID)
		offset = 0
	}
	query := fmt.Sprintf("SELECT %s FROM access_log WHERE %s ORDER BY created_at DESC, id DESC LIMIT %d OFFSET %d",
		entryColumns, w.sql(), page.Limit+1, offset)
	rows, err := db.Query(ctx, query, w.args...)
	if err != nil {
		return out, err
	}
	entries, err := pgx.CollectRows(rows, scanEntry)
	if err != nil {
		return out, err
	}
	if len(entries) > page.Limit {
		entries = entries[:page.Limit]
		last := entries[len(entries)-1]
		next := httpapi.EncodeCursor(httpapi.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		out.NextCursor = &next
	}
	out.Entries = entries
	return out, nil
}

func scanEntry(row pgx.CollectableRow) (model.AccessLogEntry, error) {
	var e model.AccessLogEntry
	err := row.Scan(&e.ID, &e.ActorID, &e.ActorEmail, &e.APIKeyID, &e.APIKeyName, &e.AuthMethod, &e.Action,
		&e.ResourceType, &e.ResourceID, &e.CollectionName, &e.Method, &e.Path, &e.Route, &e.StatusCode, &e.Success,
		&e.LatencyMs, &e.RequestID, &e.Metadata, &e.IP, &e.UserAgent, &e.CreatedAt)
	if e.Metadata == nil {
		e.Metadata = map[string]any{}
	}
	return e, err
}

func Overview(ctx context.Context, db store.DB, windowDays int) (model.AccessLogOverview, error) {
	w := &where{}
	ragActions(w)
	w.add("created_at > now() - make_interval(days => ?)", windowDays)
	filter := w.sql()
	out := model.AccessLogOverview{
		WindowDays:      windowDays,
		ByAction:        []model.AccessLogBucket{},
		LatencyByAction: []model.AccessLogBucket{},
		Timeline:        []model.AccessLogTimelinePoint{},
		Recent:          []model.AccessLogEntry{},
	}
	var successes, errors int
	err := db.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE success), count(*) FILTER (WHERE NOT success),
    COALESCE(avg(latency_ms), 0), COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms), 0),
    count(DISTINCT actor_id), count(*) FILTER (WHERE action LIKE 'query.%')
FROM access_log WHERE `+filter, w.args...).Scan(&out.TotalEvents, &successes, &errors, &out.AvgLatencyMs,
		&out.P95LatencyMs, &out.UniqueUsers, &out.QueryEvents)
	if err != nil {
		return out, err
	}
	if out.TotalEvents > 0 {
		out.SuccessRate = roundTo(float64(successes)/float64(out.TotalEvents)*100, 2)
		out.ErrorRate = roundTo(float64(errors)/float64(out.TotalEvents)*100, 2)
	}
	out.AvgLatencyMs = roundTo(out.AvgLatencyMs, 2)
	out.P95LatencyMs = roundTo(out.P95LatencyMs, 2)
	if out.ByAction, err = buckets(ctx, db, w, 8, false); err != nil {
		return out, err
	}
	if out.LatencyByAction, err = buckets(ctx, db, w, 6, true); err != nil {
		return out, err
	}
	if out.Timeline, err = timeline(ctx, db, w, windowDays); err != nil {
		return out, err
	}
	rows, err := db.Query(ctx, fmt.Sprintf("SELECT %s FROM access_log WHERE %s ORDER BY created_at DESC, id DESC LIMIT 12",
		entryColumns, filter), w.args...)
	if err != nil {
		return out, err
	}
	out.Recent, err = pgx.CollectRows(rows, scanEntry)
	return out, err
}

func buckets(ctx context.Context, db store.DB, w *where, limit int, latency bool) ([]model.AccessLogBucket, error) {
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT COALESCE(action, 'unknown') AS label, count(*) AS events,
    COALESCE(avg(latency_ms), 0)
FROM access_log WHERE %s GROUP BY label ORDER BY events DESC, label LIMIT %d`, w.sql(), limit), w.args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.AccessLogBucket, error) {
		var b model.AccessLogBucket
		var average float64
		if err := row.Scan(&b.Label, &b.Count, &average); err != nil {
			return b, err
		}
		if latency {
			rounded := roundTo(average, 2)
			b.AvgLatencyMs = &rounded
		}
		return b, nil
	})
}

func timeline(ctx context.Context, db store.DB, w *where, windowDays int) ([]model.AccessLogTimelinePoint, error) {
	unit := "day"
	if windowDays <= 2 {
		unit = "hour"
	}
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT date_trunc('%s', created_at) AS bucket, count(*),
    count(*) FILTER (WHERE NOT success), COALESCE(avg(latency_ms), 0)
FROM access_log WHERE %s GROUP BY bucket ORDER BY bucket`, unit, w.sql()), w.args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.AccessLogTimelinePoint, error) {
		var p model.AccessLogTimelinePoint
		var bucket time.Time
		err := row.Scan(&bucket, &p.Events, &p.Errors, &p.AvgLatencyMs)
		p.Bucket = bucket.UTC()
		p.AvgLatencyMs = roundTo(p.AvgLatencyMs, 2)
		return p, err
	})
}
