package storage

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bigint/rag.computer/server/config"
)

func newLocalStorage(t *testing.T) (*Storage, string) {
	dir := t.TempDir()
	s, err := New(config.Config{UploadDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if s.Kind() != KindLocal {
		t.Fatalf("got kind %q, want local", s.Kind())
	}
	return s, dir
}

func TestLocalPutHashesAndRoundTrips(t *testing.T) {
	s, dir := newLocalStorage(t)
	ctx := context.Background()
	body := "hello staged world"
	key := Key("col", "doc", ".PDF")
	size, sum, err := s.Put(ctx, key, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256([]byte(body))
	if size != int64(len(body)) || string(sum) != string(want[:]) {
		t.Errorf("got size %d sum %x, want %d %x", size, sum, len(body), want)
	}
	reader, err := s.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	read, _ := io.ReadAll(reader)
	reader.Close()
	if string(read) != body {
		t.Errorf("got %q back", read)
	}
	path, cleanup, err := s.LocalPath(ctx, key)
	defer cleanup()
	if err != nil || path != filepath.Join(dir, "col", "doc.pdf") {
		t.Errorf("got path %q err %v", path, err)
	}
	if ok, _ := s.Exists(ctx, key); !ok {
		t.Errorf("got missing after put")
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.Exists(ctx, key); ok {
		t.Errorf("got present after delete")
	}
	if _, err := s.Open(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Errorf("got %v deleting a missing key, want nil", err)
	}
}

func TestKeysCannotEscapeTheUploadDir(t *testing.T) {
	s, _ := newLocalStorage(t)
	ctx := context.Background()
	for _, key := range []string{"../escape.txt", "col/../../x", "a//b", "", "/", `col\..\x`, "col/./x"} {
		if _, _, err := s.Put(ctx, key, strings.NewReader("x")); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("%q: got %v, want ErrInvalidKey", key, err)
		}
	}
}

func TestSymlinksOutsideTheRootAreRefused(t *testing.T) {
	s, dir := newLocalStorage(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o600)
	os.Symlink(outside, filepath.Join(dir, "col"))
	if _, err := s.Open(context.Background(), "col/secret.txt"); err == nil {
		t.Errorf("got no error reading through a symlink out of the root")
	}
}

func TestDeletePrefixRemovesACollectionOrADocument(t *testing.T) {
	s, _ := newLocalStorage(t)
	ctx := context.Background()
	for _, key := range []string{"c1/d1.pdf", "c1/d2.txt", "c2/d3.md"} {
		if _, _, err := s.Put(ctx, key, strings.NewReader(key)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeletePrefix(ctx, "c1/d1"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.Exists(ctx, "c1/d1.pdf"); ok {
		t.Errorf("got c1/d1.pdf kept")
	}
	if ok, _ := s.Exists(ctx, "c1/d2.txt"); !ok {
		t.Errorf("got c1/d2.txt removed")
	}
	if err := s.DeletePrefix(ctx, CollectionPrefix("c1")); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.Exists(ctx, "c1/d2.txt"); ok {
		t.Errorf("got c1/d2.txt kept after deleting the collection")
	}
	if ok, _ := s.Exists(ctx, "c2/d3.md"); !ok {
		t.Errorf("got another collection removed")
	}
}

func TestSweepOrphansSparesKeptAndRecentFiles(t *testing.T) {
	s, dir := newLocalStorage(t)
	ctx := context.Background()
	old := time.Now().Add(-2 * SweepMinAge)
	for _, key := range []string{"c/kept.pdf", "c/orphan.pdf", "c/fresh.pdf"} {
		s.Put(ctx, key, strings.NewReader(key))
	}
	for _, key := range []string{"c/kept.pdf", "c/orphan.pdf"} {
		os.Chtimes(filepath.Join(dir, filepath.FromSlash(key)), old, old)
	}
	deleted, err := s.SweepOrphans(ctx, func(key string) bool { return key == "c/kept.pdf" })
	if err != nil || deleted != 1 {
		t.Fatalf("got %d deleted, err %v, want 1", deleted, err)
	}
	for key, want := range map[string]bool{"c/kept.pdf": true, "c/orphan.pdf": false, "c/fresh.pdf": true} {
		if ok, _ := s.Exists(ctx, key); ok != want {
			t.Errorf("%s: got exists=%v, want %v", key, ok, want)
		}
	}
}
