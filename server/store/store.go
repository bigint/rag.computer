package store

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxvec "github.com/pgvector/pgvector-go/pgx"

	"github.com/bigint/rag.computer/server/migrations"
)

const readers = 16

const writers = 16

const acquireTimeout = time.Minute

const applicationName = "bigrag"

var writerLimits = [][2]string{
	{"lock_timeout", "30s"},
	{"idle_in_transaction_session_timeout", "60s"},
}

var readerLimits = [][2]string{
	{"default_transaction_read_only", "on"},
	{"statement_timeout", "30s"},
}

const LockNotAvailable = "55P03"

const UniqueViolation = "23505"

const ForeignKeyViolation = "23503"

type Tx = pgx.Tx

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var ErrURL = errors.New("BIGRAG_DATABASE_URL isn't a Postgres URL")

var leadSettings = []string{
	"SET idle_session_timeout = '30s'",
	"SET tcp_keepalives_idle = 10",
	"SET tcp_keepalives_interval = 5",
	"SET tcp_keepalives_count = 3",
}

type Held struct {
	conn *pgx.Conn
}

func (h *Held) Check(ctx context.Context) error {
	_, err := h.conn.Exec(ctx, "SELECT 1")
	return err
}

func (h *Held) Release(ctx context.Context) {
	_ = h.conn.Close(ctx)
}

type Store struct {
	read  *pgxpool.Pool
	write *pgxpool.Pool
}

type About struct {
	Version       string
	VectorVersion string
	Bytes         int64
}

func Open(ctx context.Context, url string) (*Store, error) {
	base, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrURL, err)
	}
	base.ConnConfig.RuntimeParams["client_encoding"] = "UTF8"
	base.ConnConfig.RuntimeParams["TimeZone"] = "UTC"
	base.ConnConfig.RuntimeParams["application_name"] = applicationName

	if err := bootstrap(ctx, base.ConnConfig.Copy()); err != nil {
		return nil, err
	}
	base.AfterConnect = useTypes

	writeConfig := base.Copy()
	writeConfig.MaxConns = writers
	addOptions(writeConfig, writerLimits)
	write, err := pgxpool.NewWithConfig(ctx, writeConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to Postgres: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	err = write.Ping(pingCtx)
	cancel()
	if err != nil {
		write.Close()
		return nil, fmt.Errorf("connect to Postgres: %w", err)
	}

	readConfig := base.Copy()
	readConfig.MaxConns = readers
	addOptions(readConfig, readerLimits)
	read, err := pgxpool.NewWithConfig(ctx, readConfig)
	if err != nil {
		write.Close()
		return nil, fmt.Errorf("connect to Postgres: %w", err)
	}
	return &Store{read: read, write: write}, nil
}

func bootstrap(ctx context.Context, config *pgx.ConnConfig) error {
	connectCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	conn, err := pgx.ConnectConfig(connectCtx, config)
	cancel()
	if err != nil {
		return fmt.Errorf("connect to Postgres: %w", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	if err := migrate(ctx, conn, migrations.Files); err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}
	return nil
}

func addOptions(config *pgxpool.Config, settings [][2]string) {
	options := config.ConnConfig.RuntimeParams["options"]
	for _, setting := range settings {
		if options != "" {
			options += " "
		}
		options += "-c " + setting[0] + "=" + setting[1]
	}
	config.ConnConfig.RuntimeParams["options"] = options
}

func useTypes(ctx context.Context, conn *pgx.Conn) error {
	types := conn.TypeMap()
	types.RegisterType(&pgtype.Type{
		Name:  "timestamptz",
		OID:   pgtype.TimestamptzOID,
		Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC},
	})
	types.RegisterType(&pgtype.Type{
		Name:  "jsonb",
		OID:   pgtype.JSONBOID,
		Codec: &pgtype.JSONBCodec{Marshal: marshalJSON, Unmarshal: unmarshalJSON},
	})
	return pgxvec.RegisterTypes(ctx, conn)
}

func marshalJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}

func unmarshalJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func (s *Store) Read() *pgxpool.Pool {
	return s.read
}

func (s *Store) WritePool() *pgxpool.Pool {
	return s.write
}

func (s *Store) Write(ctx context.Context) (Tx, error) {
	acquireCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	return s.write.Begin(acquireCtx)
}

func (s *Store) detached(ctx context.Context) (*pgx.Conn, error) {
	acquireCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := s.write.Acquire(acquireCtx)
	if err != nil {
		return nil, err
	}
	return conn.Hijack(), nil
}

func (s *Store) TryLead(ctx context.Context, key int64) (*Held, error) {
	conn, err := s.detached(ctx)
	if err != nil {
		return nil, err
	}
	for _, setting := range leadSettings {
		if _, err := conn.Exec(ctx, setting); err != nil {
			_ = conn.Close(context.Background())
			return nil, err
		}
	}
	var held bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", key).Scan(&held); err != nil {
		_ = conn.Close(context.Background())
		return nil, err
	}
	if !held {
		_ = conn.Close(context.Background())
		return nil, nil
	}
	return &Held{conn: conn}, nil
}

func (s *Store) Notify(ctx context.Context, channel string, payload string) error {
	_, err := s.write.Exec(ctx, "SELECT pg_notify($1, $2)", channel, payload)
	return err
}

func (s *Store) Ping(ctx context.Context) error {
	_, err := s.read.Exec(ctx, "SELECT 1")
	return err
}

func (s *Store) About(ctx context.Context) (About, error) {
	var about About
	var vector *string
	err := s.read.QueryRow(ctx,
		`SELECT current_setting('server_version'), pg_database_size(current_database()),
                (SELECT extversion FROM pg_extension WHERE extname = 'vector')`,
	).Scan(&about.Version, &about.Bytes, &vector)
	if err != nil {
		return About{}, err
	}
	about.Version, _, _ = strings.Cut(about.Version, " ")
	if vector != nil {
		about.VectorVersion = *vector
	}
	return about, nil
}

func (s *Store) Close() {
	s.read.Close()
	s.write.Close()
}

func Now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

func IsUnique(err error) bool {
	return hasCode(err, UniqueViolation)
}

func IsForeignKey(err error) bool {
	return hasCode(err, ForeignKeyViolation)
}

func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
