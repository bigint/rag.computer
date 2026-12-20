package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/config"
)

var (
	ErrNotFound   = errors.New("No such staged file.")
	ErrInvalidKey = errors.New("Invalid staged file key.")
)

const SweepMinAge = time.Hour

const (
	KindLocal = "local"
	KindS3    = "s3"
)

type object struct {
	key      string
	modified time.Time
}

type backend interface {
	put(ctx context.Context, key string, r io.Reader) (int64, []byte, error)
	open(ctx context.Context, key string) (io.ReadCloser, error)
	delete(ctx context.Context, key string) error
	deletePrefix(ctx context.Context, prefix string) error
	exists(ctx context.Context, key string) (bool, error)
	localPath(ctx context.Context, key string) (string, func(), error)
	list(ctx context.Context, visit func(object) error) error
}

type Storage struct {
	kind    string
	backend backend
}

func New(cfg config.Config) (*Storage, error) {
	if cfg.Storage.Enabled() {
		remote, err := newS3(context.Background(), cfg.Storage)
		if err != nil {
			return nil, err
		}
		return &Storage{kind: KindS3, backend: remote}, nil
	}
	local, err := newLocal(cfg.UploadDir)
	if err != nil {
		return nil, err
	}
	return &Storage{kind: KindLocal, backend: local}, nil
}

func (s *Storage) Kind() string {
	return s.kind
}

func Key(collectionID, documentID, ext string) string {
	return collectionID + "/" + documentID + strings.ToLower(ext)
}

func CollectionPrefix(collectionID string) string {
	return collectionID + "/"
}

func (s *Storage) Put(ctx context.Context, key string, r io.Reader) (int64, []byte, error) {
	clean, err := cleanKey(key)
	if err != nil {
		return 0, nil, err
	}
	return s.backend.put(ctx, clean, r)
}

func (s *Storage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	clean, err := cleanKey(key)
	if err != nil {
		return nil, err
	}
	return s.backend.open(ctx, clean)
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	clean, err := cleanKey(key)
	if err != nil {
		return err
	}
	return s.backend.delete(ctx, clean)
}

func (s *Storage) DeletePrefix(ctx context.Context, prefix string) error {
	clean, err := cleanKey(prefix)
	if err != nil {
		return err
	}
	if strings.HasSuffix(prefix, "/") {
		clean += "/"
	}
	return s.backend.deletePrefix(ctx, clean)
}

func (s *Storage) Exists(ctx context.Context, key string) (bool, error) {
	clean, err := cleanKey(key)
	if err != nil {
		return false, err
	}
	return s.backend.exists(ctx, clean)
}

func (s *Storage) LocalPath(ctx context.Context, key string) (string, func(), error) {
	clean, err := cleanKey(key)
	if err != nil {
		return "", func() {}, err
	}
	return s.backend.localPath(ctx, clean)
}

func (s *Storage) SweepOrphans(ctx context.Context, keep func(key string) bool) (int, error) {
	cutoff := time.Now().Add(-SweepMinAge)
	var orphans []string
	err := s.backend.list(ctx, func(o object) error {
		if o.modified.Before(cutoff) && !keep(o.key) {
			orphans = append(orphans, o.key)
		}
		return ctx.Err()
	})
	if err != nil {
		return 0, err
	}
	deleted := 0
	for _, key := range orphans {
		if err := s.backend.delete(ctx, key); err != nil {
			return deleted, err
		}
		deleted++
	}
	return deleted, nil
}

func cleanKey(key string) (string, error) {
	clean := strings.Trim(key, "/")
	if clean == "" || strings.ContainsAny(clean, "\\\x00") {
		return "", ErrInvalidKey
	}
	for segment := range strings.SplitSeq(clean, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", ErrInvalidKey
		}
	}
	return clean, nil
}
