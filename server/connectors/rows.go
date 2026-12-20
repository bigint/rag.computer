package connectors

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

type Source struct {
	ID                uuid.UUID
	Provider          string
	CollectionID      uuid.UUID
	CollectionName    string
	TenantID          *string
	RootID            string
	RootName          string
	SourceType        string
	Status            string
	ScheduleEnabled   bool
	SyncIntervalHours int
	LastSyncAt        *time.Time
	NextSyncAt        *time.Time
	LastError         *string
	Metadata          map[string]any
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

const sourceColumns = `id, provider, collection_id, collection_name, tenant_id, root_id, root_name, source_type,
status, schedule_enabled, sync_interval_hours, last_sync_at, next_sync_at, last_error, metadata, created_at,
updated_at`

const jobColumns = `id, provider, source_id, trigger, status, total_found, total_created, total_updated,
total_skipped, total_deleted, total_failed, error_message, details, started_at, completed_at, created_at, updated_at`

func scanSource(row pgx.Row) (Source, error) {
	var s Source
	err := row.Scan(&s.ID, &s.Provider, &s.CollectionID, &s.CollectionName, &s.TenantID, &s.RootID, &s.RootName,
		&s.SourceType, &s.Status, &s.ScheduleEnabled, &s.SyncIntervalHours, &s.LastSyncAt, &s.NextSyncAt,
		&s.LastError, &s.Metadata, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNoSource
	}
	if s.Metadata == nil {
		s.Metadata = map[string]any{}
	}
	return s, err
}

func scanJob(row pgx.Row) (model.ConnectorSyncJob, error) {
	var j model.ConnectorSyncJob
	err := row.Scan(&j.ID, &j.Provider, &j.SourceID, &j.Trigger, &j.Status, &j.TotalFound, &j.TotalCreated,
		&j.TotalUpdated, &j.TotalSkipped, &j.TotalDeleted, &j.TotalFailed, &j.ErrorMessage, &j.Details,
		&j.StartedAt, &j.CompletedAt, &j.CreatedAt, &j.UpdatedAt)
	if j.Details == nil {
		j.Details = map[string]any{}
	}
	return j, err
}

func (s Source) Config() S3Config {
	config, _ := configFrom(s.Metadata)
	return config
}

func (s Source) Public() model.ConnectorSource {
	raw, _ := s.Metadata["s3"].(map[string]any)
	text := func(key string) string {
		value, _ := raw[key].(string)
		return value
	}
	region := text("region")
	if region == "" {
		region = defaultRegion
	}
	var endpoint *string
	if value := text("endpoint_url"); value != "" {
		endpoint = &value
	}
	hasCredentials, _ := raw["has_credentials"].(bool)
	return model.ConnectorSource{
		ID:                s.ID,
		Provider:          model.ConnectorProvider(s.Provider),
		CollectionName:    s.CollectionName,
		Bucket:            text("bucket"),
		Prefix:            text("prefix"),
		Region:            region,
		EndpointURL:       endpoint,
		ForcePathStyle:    raw["force_path_style"] == true,
		HasCredentials:    hasCredentials,
		RootID:            s.RootID,
		RootName:          s.RootName,
		SourceType:        model.ConnectorSourceType(s.SourceType),
		Status:            model.ConnectorSourceStatus(s.Status),
		ScheduleEnabled:   s.ScheduleEnabled,
		SyncIntervalHours: s.SyncIntervalHours,
		LastSyncAt:        s.LastSyncAt,
		NextSyncAt:        s.NextSyncAt,
		LastError:         s.LastError,
		Metadata:          userMetadata(s.Metadata),
		CreatedAt:         s.CreatedAt,
		UpdatedAt:         s.UpdatedAt,
	}
}

func (s Source) nextSync(from *time.Time) *time.Time {
	if !s.ScheduleEnabled {
		return nil
	}
	interval := time.Duration(max(1, s.SyncIntervalHours)) * time.Hour
	now := store.Now()
	base := now
	switch {
	case from != nil:
		base = *from
	case s.NextSyncAt != nil && s.NextSyncAt.Before(now):
		base = *s.NextSyncAt
	}
	next := base.Add(interval)
	return &next
}

func LoadSource(ctx context.Context, db store.DB, p Provider, id uuid.UUID) (Source, error) {
	return scanSource(db.QueryRow(ctx,
		"SELECT "+sourceColumns+" FROM connector_sources WHERE id = $1 AND provider = $2", id, string(p.Kind)))
}

func ListSources(ctx context.Context, db store.DB, p Provider, collection string) ([]model.ConnectorSource, error) {
	rows, err := db.Query(ctx,
		`SELECT `+sourceColumns+` FROM connector_sources
         WHERE provider = $1 AND ($2 = '' OR collection_name = $2)
         ORDER BY created_at DESC, id DESC`, string(p.Kind), collection)
	if err != nil {
		return nil, err
	}
	sources, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Source, error) { return scanSource(row) })
	if err != nil {
		return nil, err
	}
	out := make([]model.ConnectorSource, 0, len(sources))
	for _, source := range sources {
		out = append(out, source.Public())
	}
	return out, nil
}

func ListJobs(ctx context.Context, db store.DB, p Provider, collection string, sourceID *uuid.UUID, limit int) ([]model.ConnectorSyncJob, int, error) {
	const filter = ` FROM connector_sync_jobs j
         WHERE j.provider = $1 AND ($3::uuid IS NULL OR j.source_id = $3)
           AND EXISTS (SELECT 1 FROM connector_sources s
                       WHERE s.id = j.source_id AND ($2 = '' OR s.collection_name = $2))`
	rows, err := db.Query(ctx, "SELECT "+jobColumns+filter+" ORDER BY j.created_at DESC, j.id DESC LIMIT $4",
		string(p.Kind), collection, sourceID, limit)
	if err != nil {
		return nil, 0, err
	}
	jobs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.ConnectorSyncJob, error) {
		return scanJob(row)
	})
	if err != nil {
		return nil, 0, err
	}
	if jobs == nil {
		jobs = []model.ConnectorSyncJob{}
	}
	var total int
	err = db.QueryRow(ctx, "SELECT count(*)"+filter, string(p.Kind), collection, sourceID).Scan(&total)
	return jobs, total, err
}

func LoadJob(ctx context.Context, db store.DB, id uuid.UUID) (model.ConnectorSyncJob, error) {
	return scanJob(db.QueryRow(ctx, "SELECT "+jobColumns+" FROM connector_sync_jobs WHERE id = $1", id))
}

func recount(ctx context.Context, db store.DB, collectionID uuid.UUID) error {
	_, err := db.Exec(ctx,
		`UPDATE collections SET document_count = (SELECT count(*) FROM documents WHERE collection_id = $1)
         WHERE id = $1`, collectionID)
	return err
}
