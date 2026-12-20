package storage

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bigint/rag.computer/server/config"
)

type fakeBucket struct {
	mu      sync.Mutex
	objects map[string][]byte
	paths   []string
}

func (f *fakeBucket) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.paths = append(f.paths, r.Method+" "+r.URL.Path)
	bucket, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if bucket != "staging" {
		http.Error(w, "wrong bucket", http.StatusBadRequest)
		return
	}
	switch {
	case r.Method == http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		f.objects[key] = body
	case r.Method == http.MethodGet && key == "":
		prefix := r.URL.Query().Get("prefix")
		var keys []string
		for k := range f.objects {
			if strings.HasPrefix(k, prefix) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		fmt.Fprint(w, `<ListBucketResult><IsTruncated>false</IsTruncated>`)
		for _, k := range keys {
			fmt.Fprintf(w, `<Contents><Key>%s</Key><LastModified>2020-01-01T00:00:00.000Z</LastModified><Size>%d</Size></Contents>`, k, len(f.objects[k]))
		}
		fmt.Fprintf(w, `<KeyCount>%d</KeyCount></ListBucketResult>`, len(keys))
	case r.Method == http.MethodPost && r.URL.Query().Has("delete"):
		var request struct {
			Objects []struct {
				Key string `xml:"Key"`
			} `xml:"Object"`
		}
		xml.NewDecoder(r.Body).Decode(&request)
		for _, o := range request.Objects {
			delete(f.objects, o.Key)
		}
		fmt.Fprint(w, `<DeleteResult></DeleteResult>`)
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		body, ok := f.objects[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			if r.Method == http.MethodGet {
				fmt.Fprint(w, `<Error><Code>NoSuchKey</Code><Message>missing</Message></Error>`)
			}
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		w.Header().Set("Last-Modified", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).Format(http.TimeFormat))
		if r.Method == http.MethodGet {
			w.Write(body)
		}
	case r.Method == http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "unexpected", http.StatusMethodNotAllowed)
	}
}

func TestS3BackendUsesPathStyleAndThePrefix(t *testing.T) {
	fake := &fakeBucket{objects: map[string][]byte{}}
	server := httptest.NewServer(fake)
	defer server.Close()
	s, err := New(config.Config{Storage: config.S3{
		Bucket: "staging", Endpoint: server.URL, Region: "auto", Prefix: "/bigrag/",
		AccessKeyID: "test", SecretAccessKey: "test", ForcePathStyle: true,
	}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	size, sum, err := s.Put(ctx, "c1/d1.pdf", strings.NewReader("%PDF-1.7 body"))
	if err != nil || size != 13 || len(sum) != 32 {
		t.Fatalf("got size %d sum %x err %v", size, sum, err)
	}
	if _, ok := fake.objects["bigrag/c1/d1.pdf"]; !ok {
		t.Fatalf("got objects %v, want the prefixed key", fake.paths)
	}
	if ok, err := s.Exists(ctx, "c1/d1.pdf"); !ok || err != nil {
		t.Errorf("got exists=%v err=%v", ok, err)
	}
	if ok, err := s.Exists(ctx, "c1/none.pdf"); ok || err != nil {
		t.Errorf("got exists=%v err=%v for a missing key", ok, err)
	}
	if _, err := s.Open(ctx, "c1/none.pdf"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
	path, cleanup, err := s.LocalPath(ctx, "c1/d1.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if body, _ := os.ReadFile(path); string(body) != "%PDF-1.7 body" || !strings.HasSuffix(path, ".pdf") {
		t.Errorf("got %q at %s", body, path)
	}
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("got temp file left after cleanup")
	}
	s.Put(ctx, "c1/d2.txt", strings.NewReader("two"))
	s.Put(ctx, "c2/d3.txt", strings.NewReader("three"))
	deleted, err := s.SweepOrphans(ctx, func(key string) bool { return key != "c2/d3.txt" })
	if err != nil || deleted != 1 {
		t.Errorf("got %d swept err %v, want 1", deleted, err)
	}
	if err := s.DeletePrefix(ctx, CollectionPrefix("c1")); err != nil {
		t.Fatal(err)
	}
	if len(fake.objects) != 0 {
		t.Errorf("got objects left %v", fake.objects)
	}
}
