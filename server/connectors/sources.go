package connectors

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const queuedMessage = "S3 sync queued"

type SourceSpec struct {
	Config            S3Config
	Credentials       Credentials
	ScheduleEnabled   bool
	SyncIntervalHours int
	UserMetadata      map[string]any
}

func (s *Service) Credentials(ctx context.Context, db store.DB, source uuid.UUID) (Credentials, error) {
	var access, secret, token []byte
	err := db.QueryRow(ctx,
		`SELECT access_key_id_sealed, secret_access_key_sealed, session_token_sealed
         FROM connector_source_credentials WHERE source_id = $1`, source).Scan(&access, &secret, &token)
	if errors.Is(err, pgx.ErrNoRows) {
		return Credentials{}, &Error{Message: "This S3 source has no credentials."}
	}
	if err != nil {
		return Credentials{}, err
	}
	var creds Credentials
	if creds.AccessKeyID, err = s.core.Vault.OpenString(accessKeyBinding(source), access); err != nil {
		return Credentials{}, err
	}
	if creds.SecretAccessKey, err = s.core.Vault.OpenString(secretKeyBinding(source), secret); err != nil {
		return Credentials{}, err
	}
	if creds.SessionToken, err = s.core.Vault.OpenOptional(sessionTokenBinding(source), token); err != nil {
		return Credentials{}, err
	}
	return creds, nil
}

func (s *Service) saveCredentials(ctx context.Context, tx store.Tx, source uuid.UUID, cfg S3Config, creds Credentials) error {
	now := store.Now()
	_, err := tx.Exec(ctx,
		`INSERT INTO connector_source_credentials (source_id, access_key_id_sealed, secret_access_key_sealed,
                                                   session_token_sealed, region, endpoint_url, force_path_style,
                                                   created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
         ON CONFLICT (source_id) DO UPDATE SET
             access_key_id_sealed = EXCLUDED.access_key_id_sealed,
             secret_access_key_sealed = EXCLUDED.secret_access_key_sealed,
             session_token_sealed = EXCLUDED.session_token_sealed,
             region = EXCLUDED.region,
             endpoint_url = EXCLUDED.endpoint_url,
             force_path_style = EXCLUDED.force_path_style,
             updated_at = EXCLUDED.updated_at`,
		source,
		s.core.Vault.SealString(accessKeyBinding(source), creds.AccessKeyID),
		s.core.Vault.SealString(secretKeyBinding(source), creds.SecretAccessKey),
		s.core.Vault.SealOptional(sessionTokenBinding(source), creds.SessionToken),
		cfg.Region, cfg.EndpointURL, cfg.ForcePathStyle, now)
	return err
}

func tenantOf(collection *catalog.Collection, metadata map[string]any) *string {
	if collection.TenantField == nil || *collection.TenantField == "" {
		return nil
	}
	if tenant, ok := metadata[*collection.TenantField].(string); ok && tenant != "" {
		return &tenant
	}
	return nil
}

func (s *Service) CreateSource(ctx context.Context, tx store.Tx, p Provider, collectionName string, spec SourceSpec, userID *uuid.UUID) (Source, model.ConnectorSyncJob, error) {
	collection, err := catalog.ByName(ctx, tx, collectionName)
	if errors.Is(err, catalog.ErrNotFound) {
		return Source{}, model.ConnectorSyncJob{}, ErrNoCollection
	}
	if err != nil {
		return Source{}, model.ConnectorSyncJob{}, err
	}
	now := store.Now()
	var next *time.Time
	if spec.ScheduleEnabled {
		at := now.Add(time.Duration(spec.SyncIntervalHours) * time.Hour)
		next = &at
	}
	source, err := scanSource(tx.QueryRow(ctx,
		`INSERT INTO connector_sources (id, provider, collection_id, collection_name, tenant_id, root_id, root_name,
                                        source_type, status, schedule_enabled, sync_interval_hours, next_sync_at,
                                        metadata, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, 'prefix', 'idle', $8, $9, $10, $11, $12, $12)
         ON CONFLICT (provider, collection_id, root_id) DO UPDATE SET
             tenant_id = EXCLUDED.tenant_id,
             root_name = EXCLUDED.root_name,
             schedule_enabled = EXCLUDED.schedule_enabled,
             sync_interval_hours = EXCLUDED.sync_interval_hours,
             next_sync_at = EXCLUDED.next_sync_at,
             metadata = EXCLUDED.metadata,
             updated_at = EXCLUDED.updated_at
         RETURNING `+sourceColumns,
		uuid.Must(uuid.NewV7()), string(p.Kind), collection.ID, collection.Name,
		tenantOf(collection, spec.UserMetadata), spec.Config.RootID(), spec.Config.RootName(),
		spec.ScheduleEnabled, spec.SyncIntervalHours, next, spec.Config.metadata(spec.UserMetadata), now))
	if err != nil {
		return Source{}, model.ConnectorSyncJob{}, err
	}
	if err := s.saveCredentials(ctx, tx, source.ID, spec.Config, spec.Credentials); err != nil {
		return Source{}, model.ConnectorSyncJob{}, err
	}
	job, err := s.CreateJob(ctx, tx, &source, model.TriggerInitial, userID)
	if err != nil {
		return Source{}, model.ConnectorSyncJob{}, err
	}
	return source, job, nil
}

func (s *Service) PlanUpdate(ctx context.Context, source Source, in model.ConnectorSourceUpdate, endpointSet, tokenSet bool) (SourceSpec, error) {
	current := source.Config()
	next := current
	if in.Bucket != nil {
		next.Bucket = strings.TrimSpace(*in.Bucket)
	}
	if in.Prefix != nil {
		next.Prefix = CleanPrefix(*in.Prefix)
	}
	if endpointSet {
		next.EndpointURL = CleanOptional(in.EndpointURL)
	}
	region := current.Region
	if in.Region != nil && *in.Region != "" {
		region = *in.Region
	}
	next.Region = NormalizeRegion(region, next.EndpointURL)
	if in.ForcePathStyle != nil {
		next.ForcePathStyle = *in.ForcePathStyle
	}
	if next.Bucket == "" {
		return SourceSpec{}, ErrBucket
	}
	rotating := in.AccessKeyID != nil || in.SecretAccessKey != nil
	if (deref(in.AccessKeyID) == "") != (deref(in.SecretAccessKey) == "") {
		return SourceSpec{}, ErrCredentials
	}
	existing, err := s.Credentials(ctx, s.core.Store.Read(), source.ID)
	if err != nil {
		return SourceSpec{}, err
	}
	creds := existing
	if deref(in.AccessKeyID) != "" {
		creds.AccessKeyID = strings.TrimSpace(*in.AccessKeyID)
		creds.SecretAccessKey = strings.TrimSpace(*in.SecretAccessKey)
	}
	switch {
	case tokenSet:
		creds.SessionToken = deref(CleanOptional(in.SessionToken))
	case rotating:
		creds.SessionToken = ""
	}
	spec := SourceSpec{
		Config:            next,
		Credentials:       creds,
		ScheduleEnabled:   source.ScheduleEnabled,
		SyncIntervalHours: source.SyncIntervalHours,
		UserMetadata:      userMetadata(source.Metadata),
	}
	if in.ScheduleEnabled != nil {
		spec.ScheduleEnabled = *in.ScheduleEnabled
	}
	if in.SyncIntervalHours != nil {
		spec.SyncIntervalHours = *in.SyncIntervalHours
	}
	if in.Metadata != nil {
		spec.UserMetadata = in.Metadata
	}
	return spec, nil
}

func (s *Service) ApplyUpdate(ctx context.Context, tx store.Tx, source Source, spec SourceSpec) (Source, error) {
	planned := source
	planned.ScheduleEnabled = spec.ScheduleEnabled
	planned.SyncIntervalHours = spec.SyncIntervalHours
	updated, err := scanSource(tx.QueryRow(ctx,
		`UPDATE connector_sources SET root_id = $2, root_name = $3, metadata = $4, schedule_enabled = $5,
                                      sync_interval_hours = $6, next_sync_at = $7, updated_at = $8
         WHERE id = $1
         RETURNING `+sourceColumns,
		source.ID, spec.Config.RootID(), spec.Config.RootName(), spec.Config.metadata(spec.UserMetadata),
		spec.ScheduleEnabled, spec.SyncIntervalHours, planned.nextSync(nil), store.Now()))
	if err != nil {
		return Source{}, err
	}
	if err := s.saveCredentials(ctx, tx, source.ID, spec.Config, spec.Credentials); err != nil {
		return Source{}, err
	}
	return updated, nil
}

func (s *Service) DeleteSource(ctx context.Context, tx store.Tx, source Source) ([]string, error) {
	rows, err := tx.Query(ctx,
		`DELETE FROM documents
         WHERE id IN (SELECT document_id FROM connector_documents WHERE source_id = $1)
         RETURNING file_path`, source.ID)
	if err != nil {
		return nil, err
	}
	paths, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM connector_sources WHERE id = $1", source.ID); err != nil {
		return nil, err
	}
	if err := recount(ctx, tx, source.CollectionID); err != nil {
		return nil, err
	}
	return paths, nil
}

func (s *Service) RemoveFiles(ctx context.Context, paths []string) {
	for _, path := range paths {
		s.removeFile(ctx, path)
	}
}

func (s *Service) CreateJob(ctx context.Context, tx store.Tx, source *Source, trigger model.ConnectorSyncTrigger, userID *uuid.UUID) (model.ConnectorSyncJob, error) {
	var locked bool
	err := tx.QueryRow(ctx,
		"SELECT true FROM connector_sources WHERE id = $1 AND status <> 'syncing' FOR UPDATE", source.ID).Scan(&locked)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return model.ConnectorSyncJob{}, err
	}
	existing, err := scanJob(tx.QueryRow(ctx,
		`SELECT `+jobColumns+` FROM connector_sync_jobs
         WHERE source_id = $1 AND status IN ('pending', 'running')
         ORDER BY created_at DESC, id DESC LIMIT 1`, source.ID))
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.ConnectorSyncJob{}, err
	}
	if !locked {
		return model.ConnectorSyncJob{}, ErrAlreadySyncing
	}
	now := store.Now()
	if _, err := tx.Exec(ctx,
		"UPDATE connector_sources SET status = 'syncing', last_error = NULL, updated_at = $2 WHERE id = $1",
		source.ID, now); err != nil {
		return model.ConnectorSyncJob{}, err
	}
	source.Status = string(model.SourceSyncing)
	source.LastError = nil
	details := map[string]any{"errors": []any{}, "progress": progressDetails("queued", queuedMessage, counters{}, 0, 0)}
	job, err := scanJob(tx.QueryRow(ctx,
		`INSERT INTO connector_sync_jobs (provider, source_id, trigger, status, started_by, details, created_at, updated_at)
         VALUES ($1, $2, $3, 'pending', $4, $5, $6, $6)
         RETURNING `+jobColumns,
		source.Provider, source.ID, string(trigger), userID, details, now))
	if err != nil {
		return model.ConnectorSyncJob{}, err
	}
	if _, err := tx.Exec(ctx, "SELECT pg_notify($1, $2)", Channel, job.ID.String()); err != nil {
		return model.ConnectorSyncJob{}, err
	}
	return job, nil
}

func deref(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}
