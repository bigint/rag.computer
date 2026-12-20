package storage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const tempMarker = ".tmp-"

type local struct {
	base string
	root *os.Root
}

func newLocal(dir string) (*local, error) {
	base, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(base, 0o750); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	return &local{base: base, root: root}, nil
}

func (l *local) put(ctx context.Context, key string, r io.Reader) (int64, []byte, error) {
	if dir := path.Dir(key); dir != "." {
		if err := l.root.MkdirAll(dir, 0o750); err != nil {
			return 0, nil, err
		}
	}
	temp := key + tempMarker + randomSuffix()
	file, err := l.root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return 0, nil, err
	}
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, hash), contextReader{ctx: ctx, r: r})
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = l.root.Rename(temp, key)
	}
	if err != nil {
		l.root.Remove(temp)
		return 0, nil, err
	}
	return written, hash.Sum(nil), nil
}

func (l *local) open(ctx context.Context, key string) (io.ReadCloser, error) {
	file, err := l.root.Open(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if info, err := file.Stat(); err != nil || info.IsDir() {
		file.Close()
		return nil, ErrNotFound
	}
	return file, nil
}

func (l *local) delete(ctx context.Context, key string) error {
	err := l.root.Remove(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (l *local) deletePrefix(ctx context.Context, prefix string) error {
	trimmed := strings.TrimSuffix(prefix, "/")
	if info, err := l.root.Stat(trimmed); err == nil && info.IsDir() {
		return l.root.RemoveAll(trimmed)
	}
	if strings.HasSuffix(prefix, "/") {
		return nil
	}
	dir := path.Dir(trimmed)
	entries, err := fs.ReadDir(l.root.FS(), dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := path.Join(dir, entry.Name())
		if dir == "." {
			name = entry.Name()
		}
		if !strings.HasPrefix(name, trimmed) {
			continue
		}
		if err := l.root.RemoveAll(name); err != nil {
			return err
		}
	}
	return nil
}

func (l *local) exists(ctx context.Context, key string) (bool, error) {
	info, err := l.root.Stat(key)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !info.IsDir(), nil
}

func (l *local) localPath(ctx context.Context, key string) (string, func(), error) {
	info, err := l.root.Lstat(key)
	if errors.Is(err, fs.ErrNotExist) {
		return "", func() {}, ErrNotFound
	}
	if err != nil {
		return "", func() {}, err
	}
	if !info.Mode().IsRegular() {
		return "", func() {}, ErrInvalidKey
	}
	return filepath.Join(l.base, filepath.FromSlash(key)), func() {}, nil
}

func (l *local) list(ctx context.Context, visit func(object) error) error {
	return fs.WalkDir(l.root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		return visit(object{key: name, modified: info.ModTime()})
	})
}

func randomSuffix() string {
	buf := make([]byte, 8)
	rand.Read(buf)
	return hex.EncodeToString(buf)
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (c contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}
