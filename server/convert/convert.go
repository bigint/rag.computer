package convert

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/settings"
)

const (
	defaultTimeout = 300 * time.Second
	MethodNative   = "native"
	MethodDocling  = "docling"
)

type Converter struct {
	doclingURL string
	apiKey     string
	settings   *settings.Settings
	client     *http.Client
}

func New(c *core.Core) *Converter {
	return &Converter{
		doclingURL: strings.TrimRight(c.Config.DoclingURL, "/"),
		apiKey:     c.Config.DoclingAPIKey,
		settings:   c.Settings,
		client:     &http.Client{},
	}
}

type Element struct {
	Index     int            `json:"element_index"`
	Kind      string         `json:"kind"`
	Page      *int           `json:"page"`
	Text      string         `json:"text"`
	Caption   string         `json:"caption"`
	BBox      any            `json:"bbox"`
	Context   string         `json:"context"`
	Located   bool           `json:"located"`
	CharStart int            `json:"char_start"`
	CharEnd   int            `json:"char_end"`
	Asset     []byte         `json:"-"`
	AssetType string         `json:"asset_type"`
	Metadata  map[string]any `json:"metadata"`
}

type Options struct {
	Multimodal bool
	OCR        bool
}

type Result struct {
	Text     string
	Pages    int
	Elements []Element
	Method   string
	Warnings []string
	Elapsed  time.Duration
}

var errNoText = permanent("Document produced no extractable text.", nil)

func (cv *Converter) Convert(ctx context.Context, path, filename string, o Options) (Result, error) {
	started := time.Now()
	ext := Extension(filename)
	if IsNative(filename) {
		text, err := readNative(path)
		if err != nil {
			return Result{}, err
		}
		if stripText(text) == "" {
			return Result{}, errNoText
		}
		result := Result{Text: text, Method: MethodNative}
		if o.Multimodal {
			result.Elements = textElements(text, ext)
		}
		result.Elapsed = time.Since(started)
		return result, nil
	}
	if !Supported(filename) {
		return Result{}, permanent(fmt.Sprintf("Unsupported file type '%s'.", ext), nil)
	}

	timeout := cv.timeout(ctx)
	deadline, cancel := context.WithTimeoutCause(ctx, timeout, errConversionTimeout)
	defer cancel()

	ocr := cv.ocrEnabled(ctx) || o.OCR
	firstPassOCR := ocr || imageExtensions[ext]
	if ext == ".pdf" {
		firstPassOCR = false
	}
	converted, err := cv.docling(deadline, path, filename, firstPassOCR, timeout)
	if err == nil && ext == ".pdf" && ocr && stripText(converted.markdown) == "" {
		converted, err = cv.docling(deadline, path, filename, true, timeout)
	}
	if err != nil {
		if errors.Is(context.Cause(deadline), errConversionTimeout) && ctx.Err() == nil {
			return Result{}, permanent(fmt.Sprintf("Document conversion timed out after %ds.", int(timeout.Seconds())), err)
		}
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		return Result{}, err
	}
	if stripText(converted.markdown) == "" {
		return Result{}, errNoText
	}
	if err := guardLength(converted.markdown); err != nil {
		return Result{}, err
	}
	result := Result{
		Text:     converted.markdown,
		Pages:    converted.pages(),
		Method:   MethodDocling,
		Warnings: converted.warnings,
	}
	if o.Multimodal {
		result.Elements = doclingElements(converted.document, converted.markdown, ext)
	}
	result.Elapsed = time.Since(started)
	return result, nil
}

var errConversionTimeout = errors.New("convert: conversion timed out")

func (cv *Converter) timeout(ctx context.Context) time.Duration {
	if cv.settings == nil {
		return defaultTimeout
	}
	if seconds := cv.settings.Int(ctx, settings.ConversionTimeout); seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return defaultTimeout
}

func (cv *Converter) ocrEnabled(ctx context.Context) bool {
	if cv.settings == nil {
		return true
	}
	return cv.settings.Bool(ctx, settings.ConversionOCREnabled)
}

func (cv *Converter) Ready(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, cv.doclingURL+"/ready", nil)
	if err != nil {
		return err
	}
	cv.authorize(request)
	response, err := cv.client.Do(request)
	if err != nil {
		return transient("Docling isn't reachable.", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return transient(fmt.Sprintf("Docling isn't ready (status %d).", response.StatusCode), nil)
	}
	return nil
}

func (cv *Converter) authorize(request *http.Request) {
	if cv.apiKey != "" {
		request.Header.Set("X-Api-Key", cv.apiKey)
	}
}
