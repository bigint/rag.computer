package api

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"

	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/httpapi"
)

const (
	uploadFieldLimit = 1 << 20
	uploadSlack      = 1 << 20
	uploadMegabyte   = 1024 * 1024
)

type uploadStaged struct {
	Filename string
	Ext      string
	Path     string
	Size     int64
	Hash     string
	head     []byte
	Problem  string
}

type uploadLimits struct {
	fileField   string
	maxFileMB   int
	maxFiles    int
	batchMB     int
	batch       bool
	keepProblem bool
}

type uploadForm struct {
	files  []*uploadStaged
	fields map[string]string
}

func (f *uploadForm) cleanup() {
	for _, file := range f.files {
		if file.Path != "" {
			_ = os.Remove(file.Path)
		}
	}
}

func (f *uploadForm) field(name string) string {
	return f.fields[name]
}

func uploadFileTooLarge(maxMB int) string {
	return fmt.Sprintf("File too large. Max size: %dMB.", maxMB)
}

func uploadBatchTooLarge(maxMB int) *httpapi.Error {
	return httpapi.ErrMessage(http.StatusRequestEntityTooLarge, fmt.Sprintf("Batch upload too large. Max size: %dMB.", maxMB))
}

func uploadUnsupported(ext, filename string, batch bool) string {
	supported := strings.Join(convert.Extensions(), ", ")
	if batch {
		return fmt.Sprintf("Unsupported file type '%s' for file '%s'. Supported: %s.", ext, filename, supported)
	}
	return fmt.Sprintf("Unsupported file type '%s'. Supported: %s.", ext, supported)
}

func uploadBatchMessage(filename, message string, batch bool) string {
	if !batch {
		return message
	}
	return fmt.Sprintf("File '%s': %s", filename, message)
}

func uploadReadForm(w http.ResponseWriter, r *http.Request, limits uploadLimits) (*uploadForm, error) {
	bodyLimit := int64(limits.maxFileMB)*uploadMegabyte + uploadSlack
	if limits.batch {
		bodyLimit = int64(limits.batchMB)*uploadMegabyte + uploadSlack
	}
	if r.ContentLength > bodyLimit-uploadSlack {
		if limits.batch {
			return nil, uploadBatchTooLarge(limits.batchMB)
		}
		if !limits.keepProblem {
			return nil, httpapi.ErrMessage(http.StatusRequestEntityTooLarge, uploadFileTooLarge(limits.maxFileMB))
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, bodyLimit)
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, httpapi.ErrMessage(http.StatusBadRequest, "Send the upload as multipart/form-data.")
	}
	form := &uploadForm{fields: map[string]string{}}
	var used int64
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			form.cleanup()
			return nil, uploadReadError(err)
		}
		if part.FormName() != limits.fileField || part.FileName() == "" && part.Header.Get("Content-Type") == "" {
			value, err := io.ReadAll(io.LimitReader(part, uploadFieldLimit))
			part.Close()
			if err != nil {
				form.cleanup()
				return nil, uploadReadError(err)
			}
			form.fields[part.FormName()] = string(value)
			continue
		}
		if len(form.files) >= limits.maxFiles {
			part.Close()
			form.cleanup()
			return nil, httpapi.ErrMessage(http.StatusBadRequest,
				fmt.Sprintf("Maximum %d files per batch upload.", limits.maxFiles))
		}
		staged, err := uploadStagePart(part, limits, &used)
		part.Close()
		if staged != nil {
			form.files = append(form.files, staged)
		}
		if err != nil {
			form.cleanup()
			return nil, err
		}
	}
	return form, nil
}

func uploadReadError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return httpapi.ErrTooLarge
	}
	var known *httpapi.Error
	if errors.As(err, &known) {
		return known
	}
	return httpapi.ErrUnreadable
}

func uploadStagePart(part *multipart.Part, limits uploadLimits, used *int64) (*uploadStaged, error) {
	filename := part.FileName()
	if filename == "" {
		filename = "document"
	}
	staged := &uploadStaged{Filename: filename, Ext: convert.Extension(filename)}
	if !convert.Supported(filename) {
		staged.Problem = uploadUnsupported(staged.Ext, filename, limits.batch)
		if limits.keepProblem {
			return staged, nil
		}
		return nil, httpapi.ErrMessage(http.StatusBadRequest, staged.Problem)
	}
	file, err := os.CreateTemp("", "bigrag-upload-*")
	if err != nil {
		return nil, err
	}
	staged.Path = file.Name()
	digest := sha256.New()
	maxSize := int64(limits.maxFileMB) * uploadMegabyte
	written, err := io.Copy(io.MultiWriter(file, digest, &uploadHeadWriter{staged: staged}), io.LimitReader(part, maxSize+1))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return staged, uploadReadError(err)
	}
	staged.Size = written
	staged.Hash = uploadHexDigest(digest)
	if written > maxSize {
		staged.Problem = uploadFileTooLarge(limits.maxFileMB)
		if !limits.keepProblem {
			return staged, httpapi.ErrMessage(http.StatusRequestEntityTooLarge,
				uploadBatchMessage(filename, staged.Problem, limits.batch))
		}
		_ = os.Remove(staged.Path)
		staged.Path, staged.Size, staged.Hash = "", 0, ""
		return staged, nil
	}
	*used += written
	if limits.batch && *used > int64(limits.batchMB)*uploadMegabyte {
		return staged, uploadBatchTooLarge(limits.batchMB)
	}
	staged.Problem = uploadValidate(staged, limits.batch)
	if staged.Problem != "" && !limits.keepProblem {
		return staged, httpapi.ErrMessage(http.StatusBadRequest, staged.Problem)
	}
	return staged, nil
}

func uploadValidate(staged *uploadStaged, batch bool) string {
	if staged.Size == 0 {
		if batch {
			return fmt.Sprintf("File '%s' is empty.", staged.Filename)
		}
		return "File is empty."
	}
	err := convert.ValidateUpload(staged.Filename, staged.head, staged.Size)
	if err == nil {
		err = convert.ValidateArchive(staged.Filename, staged.Path)
	}
	var invalid *convert.InvalidUploadError
	if errors.As(err, &invalid) {
		return uploadBatchMessage(staged.Filename, invalid.Message, batch)
	}
	if err != nil {
		return uploadBatchMessage(staged.Filename, "File content is invalid.", batch)
	}
	return ""
}

type uploadHeadWriter struct {
	staged *uploadStaged
}

func (h *uploadHeadWriter) Write(p []byte) (int, error) {
	if room := convert.HeadSize - len(h.staged.head); room > 0 {
		h.staged.head = append(h.staged.head, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

func uploadHexDigest(h hash.Hash) string {
	return hex.EncodeToString(h.Sum(nil))
}
