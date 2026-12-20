package convert

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	pollWait       = "5"
	maxResultBytes = 1 << 30
	firstPollPause = 250 * time.Millisecond
	maxPollPause   = 2 * time.Second
)

type doclingTask struct {
	TaskID       string  `json:"task_id"`
	TaskStatus   string  `json:"task_status"`
	ErrorMessage *string `json:"error_message"`
}

type doclingResponse struct {
	Document struct {
		Markdown *string        `json:"md_content"`
		JSON     jsontext.Value `json:"json_content"`
	} `json:"document"`
	Status string `json:"status"`
	Errors []struct {
		Component string `json:"component_type"`
		Message   string `json:"error_message"`
	} `json:"errors"`
}

type doclingResult struct {
	markdown string
	document *doclingDocument
	warnings []string
}

func (r doclingResult) pages() int {
	if r.document == nil {
		return 0
	}
	return len(r.document.Pages)
}

func (cv *Converter) docling(ctx context.Context, path, filename string, ocr bool, timeout time.Duration) (doclingResult, error) {
	taskID, err := cv.submit(ctx, path, filename, ocr, timeout)
	if err != nil {
		return doclingResult{}, err
	}
	if err := cv.wait(ctx, taskID); err != nil {
		return doclingResult{}, err
	}
	return cv.fetch(ctx, taskID)
}

func (cv *Converter) submit(ctx context.Context, path, filename string, ocr bool, timeout time.Duration) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", transient("The staged file couldn't be read.", err)
	}
	defer file.Close()

	body, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	go func() {
		writer.CloseWithError(writeForm(form, file, filepath.Base(filename), ocr, timeout))
	}()
	defer body.Close()

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, cv.doclingURL+"/v1/convert/file/async", body)
	if err != nil {
		return "", permanent("The converter address is invalid.", err)
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Accept", "application/json")
	cv.authorize(request)

	var task doclingTask
	if err := cv.doJSON(request, &task); err != nil {
		return "", err
	}
	if task.TaskID == "" {
		return "", transient("Docling didn't return a task.", nil)
	}
	return task.TaskID, nil
}

func writeForm(form *multipart.Writer, file io.Reader, filename string, ocr bool, timeout time.Duration) error {
	fields := [][2]string{
		{"to_formats", "md"},
		{"to_formats", "json"},
		{"do_ocr", strconv.FormatBool(ocr)},
		{"table_mode", "accurate"},
		{"image_export_mode", "placeholder"},
		{"target_type", "inbody"},
		{"abort_on_error", "false"},
		{"document_timeout", strconv.Itoa(int(timeout.Seconds()))},
	}
	for _, field := range fields {
		if err := form.WriteField(field[0], field[1]); err != nil {
			return err
		}
	}
	part, err := form.CreateFormFile("files", filename)
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, file); err != nil {
		return err
	}
	return form.Close()
}

func (cv *Converter) wait(ctx context.Context, taskID string) error {
	pause := firstPollPause
	for {
		asked := time.Now()
		request, err := http.NewRequestWithContext(ctx, http.MethodGet,
			cv.doclingURL+"/v1/status/poll/"+url.PathEscape(taskID)+"?wait="+pollWait, nil)
		if err != nil {
			return permanent("The converter address is invalid.", err)
		}
		request.Header.Set("Accept", "application/json")
		cv.authorize(request)
		var task doclingTask
		if err := cv.doJSON(request, &task); err != nil {
			return err
		}
		switch task.TaskStatus {
		case "success", "partial_success":
			return nil
		case "failure", "skipped":
			detail := ""
			if task.ErrorMessage != nil {
				detail = *task.ErrorMessage
			}
			return permanent("The document couldn't be converted.", fmt.Errorf("docling task %s: %s", task.TaskStatus, detail))
		}
		if time.Since(asked) >= time.Second {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
		pause = min(pause*3/2, maxPollPause)
	}
}

func (cv *Converter) fetch(ctx context.Context, taskID string) (doclingResult, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, cv.doclingURL+"/v1/result/"+url.PathEscape(taskID), nil)
	if err != nil {
		return doclingResult{}, permanent("The converter address is invalid.", err)
	}
	request.Header.Set("Accept", "application/json")
	cv.authorize(request)
	var response doclingResponse
	if err := cv.doJSON(request, &response); err != nil {
		return doclingResult{}, err
	}
	result := doclingResult{}
	switch response.Status {
	case "success":
	case "partial_success":
		result.warnings = append(result.warnings, "Some parts of the document couldn't be converted.")
	default:
		return doclingResult{}, permanent("The document couldn't be converted.", fmt.Errorf("docling status %q: %s", response.Status, joinErrors(response)))
	}
	if response.Document.Markdown != nil {
		result.markdown = *response.Document.Markdown
	}
	if len(response.Document.JSON) > 0 && response.Document.JSON.Kind() == '{' {
		var document doclingDocument
		if err := json.Unmarshal(response.Document.JSON, &document); err == nil {
			result.document = &document
		}
	}
	return result, nil
}

func joinErrors(response doclingResponse) string {
	messages := make([]string, 0, len(response.Errors))
	for _, item := range response.Errors {
		messages = append(messages, item.Component+": "+item.Message)
	}
	return strings.Join(messages, "; ")
}

func (cv *Converter) doJSON(request *http.Request, into any) error {
	response, err := cv.client.Do(request)
	if err != nil {
		if ctxErr := request.Context().Err(); ctxErr != nil {
			return ctxErr
		}
		return transient("Docling isn't reachable.", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusAccepted {
		io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
		return statusError(response.StatusCode)
	}
	if err := json.UnmarshalRead(io.LimitReader(response.Body, maxResultBytes), into); err != nil {
		if ctxErr := request.Context().Err(); ctxErr != nil {
			return ctxErr
		}
		return transient("Docling returned an unreadable response.", err)
	}
	return nil
}

func statusError(status int) error {
	err := fmt.Errorf("docling responded with status %d", status)
	switch status {
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity:
		return permanent("The converter rejected this document.", err)
	case http.StatusUnauthorized, http.StatusForbidden:
		return transient("Docling rejected the API key.", err)
	case http.StatusNotFound:
		return transient("Docling lost the conversion task.", err)
	default:
		return transient(fmt.Sprintf("Docling is unavailable (status %d).", status), err)
	}
}
