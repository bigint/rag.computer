package convert

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

const MaxDecompressedBytes = 500 * 1024 * 1024

type InvalidUploadError struct {
	Message string
}

func (e *InvalidUploadError) Error() string {
	return e.Message
}

func invalidUpload(format string, args ...any) error {
	return &InvalidUploadError{Message: fmt.Sprintf(format, args...)}
}

var supportedExtensions = []string{
	".bmp", ".csv", ".docx", ".gif", ".htm", ".html", ".jpeg", ".jpg", ".json", ".md",
	".pdf", ".png", ".pptx", ".tiff", ".tsv", ".txt", ".xlsx", ".xml",
}

var zipMagic = [][]byte{[]byte("PK\x03\x04"), []byte("PK\x05\x06"), []byte("PK\x07\x08")}

var magicBytes = map[string][][]byte{
	".pdf":  {[]byte("%PDF-")},
	".docx": zipMagic,
	".pptx": zipMagic,
	".xlsx": zipMagic,
	".png":  {[]byte("\x89PNG\r\n\x1a\n")},
	".jpg":  {[]byte("\xff\xd8\xff")},
	".jpeg": {[]byte("\xff\xd8\xff")},
	".gif":  {[]byte("GIF87a"), []byte("GIF89a")},
	".bmp":  {[]byte("BM")},
	".tiff": {[]byte("II*\x00"), []byte("MM\x00*")},
}

const HeadSize = 16

func Extensions() []string {
	return slices.Clone(supportedExtensions)
}

func Extension(filename string) string {
	return strings.ToLower(filepath.Ext(filename))
}

func Supported(filename string) bool {
	return slices.Contains(supportedExtensions, Extension(filename))
}

func ValidateUpload(filename string, head []byte, size int64) error {
	ext := Extension(filename)
	if !slices.Contains(supportedExtensions, ext) {
		return invalidUpload("Unsupported file type '%s'. Supported: %s.", ext, strings.Join(supportedExtensions, ", "))
	}
	if size == 0 {
		return invalidUpload("File is empty.")
	}
	prefixes, ok := magicBytes[ext]
	if !ok {
		return nil
	}
	for _, prefix := range prefixes {
		if bytes.HasPrefix(head, prefix) {
			return nil
		}
	}
	return invalidUpload("File content does not match declared extension '%s'.", ext)
}

func ValidateArchive(filename, path string) error {
	return checkArchive(filename, path, MaxDecompressedBytes)
}

func checkArchive(filename, path string, limit int64) error {
	ext := Extension(filename)
	if !isOfficeArchive(ext) {
		return nil
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return invalidUpload("Not a valid %s archive.", ext)
	}
	defer archive.Close()
	if !slices.ContainsFunc(archive.File, func(f *zip.File) bool { return f.Name == "[Content_Types].xml" }) {
		return invalidUpload("%s archive missing required [Content_Types].xml.", ext)
	}
	var total int64
	for _, member := range archive.File {
		if member.FileInfo().IsDir() {
			continue
		}
		read, err := inflatedSize(member, limit-total)
		total += read
		if errors.Is(err, errTooLarge) {
			return invalidUpload("Archive too large when decompressed (more than %d bytes).", limit)
		}
		if err != nil {
			return invalidUpload("Invalid compressed content in %s archive.", ext)
		}
	}
	return nil
}

var errTooLarge = errors.New("convert: archive exceeds the decompressed limit")

func inflatedSize(member *zip.File, budget int64) (int64, error) {
	rc, err := member.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()
	read, err := io.Copy(io.Discard, io.LimitReader(rc, budget+1))
	if err != nil {
		return read, err
	}
	if read > budget {
		return read, errTooLarge
	}
	return read, nil
}

func isOfficeArchive(ext string) bool {
	return ext == ".docx" || ext == ".pptx" || ext == ".xlsx"
}
