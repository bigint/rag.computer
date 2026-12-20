package embed

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/urlsafe"
)

const verifyTimeout = 5 * time.Second

const (
	CodeMissingBaseURL = "MISSING_BASE_URL"
	CodeUnsafeBaseURL  = "UNSAFE_BASE_URL"
	CodeTimeout        = "TIMEOUT"
	CodeUnreachable    = "UNREACHABLE"
	CodeInvalidKey     = "INVALID_KEY"
	CodeNotFound       = "NOT_FOUND"
	CodeProviderError  = "PROVIDER_ERROR"
)

var verifyBases = map[string]string{
	"openai": defaultOpenAIBase,
	"cohere": "https://api.cohere.com/v1",
	"voyage": defaultVoyageBase,
}

type CredentialError struct {
	Code    string
	Message string
}

func (e *CredentialError) Error() string {
	return e.Message
}

func credentialError(code, message string) error {
	return &CredentialError{Code: code, Message: message}
}

func CheckResult(err error) model.CredentialCheck {
	if err == nil {
		return model.CredentialCheck{OK: true}
	}
	var cerr *CredentialError
	if errors.As(err, &cerr) {
		return model.CredentialCheck{Code: cerr.Code, Message: cerr.Message}
	}
	return model.CredentialCheck{Code: CodeProviderError, Message: "The provider couldn't be checked."}
}

func (s *Service) Verify(ctx context.Context, provider, model, apiKey, baseURL string) error {
	return VerifyWith(ctx, s.Policy(ctx), provider, model, apiKey, baseURL)
}

func VerifyWith(ctx context.Context, policy urlsafe.Policy, provider, model, apiKey, baseURL string) error {
	if _, err := specFor(provider); err != nil {
		return credentialError(CodeProviderError, err.Error())
	}
	if provider == "openai_compatible" && baseURL == "" {
		return credentialError(CodeMissingBaseURL, ErrMissingBaseURL.Error())
	}
	base := baseURL
	if base == "" || provider == "cohere" || provider == "voyage" {
		base = verifyBases[provider]
	}
	ctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()
	client, root, err := policy.Client(ctx, base, verifyTimeout)
	if err != nil {
		if urlsafe.IsUnsafe(err) {
			return credentialError(CodeUnsafeBaseURL, err.Error())
		}
		return credentialError(CodeUnreachable, "The provider couldn't be reached.")
	}
	pingEmbeddings := provider == "voyage"
	if pingEmbeddings && model == "" {
		model = "voyage-3.5"
	}
	status, body, err := ask(ctx, client, root, apiKey, model, pingEmbeddings)
	if err == nil && status == http.StatusNotFound && provider == "openai_compatible" && model != "" {
		pingEmbeddings = true
		status, body, err = ask(ctx, client, root, apiKey, model, true)
	}
	if err != nil {
		return transportCredentialError(provider, err)
	}
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		slog.Info("embed: credential check rejected", "provider", provider, "status", status)
		return credentialError(CodeInvalidKey, "The API key is invalid.")
	case status == http.StatusNotFound && !pingEmbeddings:
		return credentialError(CodeNotFound, "The provider didn't recognise the /models endpoint.")
	case status == http.StatusNotFound:
		return credentialError(CodeNotFound, "The provider didn't recognise the /embeddings endpoint or the model.")
	}
	slog.Warn("embed: credential check failed", "provider", provider, "status", status)
	if detail := errorDetail(body); detail != "" && pingEmbeddings {
		return credentialError(CodeProviderError, sentence(fmt.Sprintf("The provider returned status %d: %s", status, detail)))
	}
	return credentialError(CodeProviderError, fmt.Sprintf("The provider returned status %d.", status))
}

func ask(ctx context.Context, client *http.Client, root, apiKey, model string, pingEmbeddings bool) (int, []byte, error) {
	var (
		req *http.Request
		err error
	)
	if pingEmbeddings {
		payload, _ := json.Marshal(map[string]any{"input": []string{"ping"}, "model": model})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, root+"/embeddings", bytes.NewReader(payload))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, root+"/models", nil)
	}
	if err != nil {
		return 0, nil, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	return resp.StatusCode, body, nil
}

func transportCredentialError(provider string, err error) error {
	if urlsafe.IsUnsafe(err) {
		return credentialError(CodeUnsafeBaseURL, unsafeMessage(err))
	}
	var netErr interface{ Timeout() bool }
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		slog.Warn("embed: credential check timed out", "provider", provider)
		return credentialError(CodeTimeout, fmt.Sprintf("The provider didn't respond within %d seconds.", int(verifyTimeout.Seconds())))
	}
	slog.Warn("embed: credential check couldn't reach the provider", "provider", provider)
	return credentialError(CodeUnreachable, "The provider couldn't be reached.")
}

func unsafeMessage(err error) string {
	var uerr *urlsafe.Error
	if errors.As(err, &uerr) {
		return uerr.Message
	}
	return err.Error()
}

func errorDetail(body []byte) string {
	var parsed map[string]any
	if json.Unmarshal(body, &parsed) != nil {
		return ""
	}
	for _, key := range []string{"detail", "error", "message"} {
		switch value := parsed[key].(type) {
		case string:
			return printable(value)
		case map[string]any:
			if message, ok := value["message"].(string); ok {
				return printable(message)
			}
		}
	}
	return ""
}

func printable(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, text)
	return truncateText(text, 200)
}

func sentence(text string) string {
	text = strings.TrimSpace(text)
	if strings.HasSuffix(text, ".") || strings.HasSuffix(text, "!") || strings.HasSuffix(text, "?") {
		return text
	}
	return text + "."
}
