package web

import (
	"compress/gzip"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/andybalholm/brotli"
)

const policy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

const immutable = "public, max-age=31536000, immutable"
const noCache = "no-cache"

const compressAbove = 32

type Files struct {
	Dir string
}

func (f *Files) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		notFound(w)
		return
	}
	asset := strings.HasPrefix(r.URL.Path, "/assets/")
	file, info, ok := f.open(r.URL.Path)
	if !ok {
		if asset {
			notFound(w)
			return
		}
		file, info, ok = f.open("/index.html")
		if !ok {
			w.Header().Set("Cache-Control", noCache)
			w.Header().Set("Content-Security-Policy", policy)
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}
	defer file.Close()
	out := &response{ResponseWriter: w, Request: r, Asset: asset}
	defer out.Finish()
	if contentType := mime.TypeByExtension(path.Ext(info.Name())); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	http.ServeContent(out, r, info.Name(), info.ModTime(), file)
}

func (f *Files) open(urlPath string) (*os.File, os.FileInfo, bool) {
	name := strings.TrimPrefix(urlPath, "/")
	if name == "" || strings.HasSuffix(name, "/") {
		return nil, nil, false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." || strings.Contains(part, "\\") {
			return nil, nil, false
		}
	}
	file, err := os.OpenInRoot(f.Dir, name)
	if err != nil {
		return nil, nil, false
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, nil, false
	}
	return file, info, true
}

func notFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Security-Policy", policy)
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("Not found"))
}

type response struct {
	http.ResponseWriter
	Request *http.Request
	Asset   bool
	Wrote   bool
	Encoder io.WriteCloser
}

func (o *response) WriteHeader(status int) {
	if o.Wrote {
		return
	}
	o.Wrote = true
	header := o.Header()
	if o.Asset && status >= 200 && status < 300 {
		header.Set("Cache-Control", immutable)
	} else {
		header.Set("Cache-Control", noCache)
	}
	header.Set("Content-Security-Policy", policy)
	o.compress(status, header)
	o.ResponseWriter.WriteHeader(status)
}

func (o *response) compress(status int, header http.Header) {
	if status != http.StatusOK {
		return
	}
	size, err := strconv.ParseInt(header.Get("Content-Length"), 10, 64)
	if err == nil && size < compressAbove {
		return
	}
	contentType := header.Get("Content-Type")
	if strings.HasPrefix(contentType, "image/") && !strings.HasPrefix(contentType, "image/svg+xml") {
		return
	}
	encoding := encoding(o.Request.Header.Values("Accept-Encoding"))
	if encoding == "" {
		return
	}
	header.Del("Content-Length")
	header.Del("Accept-Ranges")
	header.Set("Content-Encoding", encoding)
	header.Add("Vary", "accept-encoding")
	if o.Request.Method == http.MethodHead {
		return
	}
	if encoding == "br" {
		o.Encoder = brotli.NewWriterLevel(o.ResponseWriter, 4)
		return
	}
	o.Encoder = gzip.NewWriter(o.ResponseWriter)
}

func (o *response) Write(data []byte) (int, error) {
	if !o.Wrote {
		o.WriteHeader(http.StatusOK)
	}
	if o.Encoder != nil {
		return o.Encoder.Write(data)
	}
	return o.ResponseWriter.Write(data)
}

func (o *response) Finish() {
	if o.Encoder != nil {
		_ = o.Encoder.Close()
	}
}

func encoding(accepts []string) string {
	best := ""
	bestWeight := 0.0
	for _, accept := range accepts {
		for _, part := range strings.Split(accept, ",") {
			name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
			name = strings.ToLower(strings.TrimSpace(name))
			if name != "br" && name != "gzip" {
				continue
			}
			weight := 1.0
			if q, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(q), 64)
				if err != nil || parsed < 0 || parsed > 1 {
					continue
				}
				weight = parsed
			}
			if weight > 0 && weight >= bestWeight {
				best, bestWeight = name, weight
			}
		}
	}
	return best
}
