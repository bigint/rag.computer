package mcp

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bigint/rag.computer/server/config"
)

const (
	exitUsage        = 2
	defaultURL       = "http://localhost:4000"
	remoteTimeout    = 60 * time.Second
	maxResponseBytes = 64 << 20
)

type remoteCaller struct {
	base   string
	apiKey string
	http   *http.Client
}

func (c remoteCaller) call(ctx context.Context, method, path string, query url.Values, body []byte) (int, []byte, error) {
	target := c.base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", "bigrag-mcp/1.0")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("couldn't reach bigRAG at %s: %w", c.base, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return 0, nil, fmt.Errorf("couldn't read bigRAG's reply: %w", err)
	}
	return res.StatusCode, data, nil
}

func RunStdio(args []string) int {
	flags := flag.NewFlagSet("bigrag mcp", flag.ContinueOnError)
	baseURL := flags.String("url", envOr("BIGRAG_URL", defaultURL), "the bigRAG server to call (env BIGRAG_URL)")
	apiKey := flags.String("api-key", os.Getenv("BIGRAG_API_KEY"), "the bigRAG API key (env BIGRAG_API_KEY)")
	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprint(out, "Usage: bigrag mcp [-url URL] [-api-key KEY]\n\n")
		fmt.Fprint(out, "Serves bigRAG's retrieval tools over MCP on stdio, calling a bigRAG server's API.\n")
		fmt.Fprint(out, "A key pinned to one collection gets that collection's scoped tools.\n\nFlags:\n")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return exitUsage
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(flags.Output(), "unexpected argument %q\n", flags.Arg(0))
		flags.Usage()
		return exitUsage
	}
	base := strings.TrimRight(strings.TrimSpace(*baseURL), "/")
	if _, err := url.ParseRequestURI(base); err != nil || base == "" {
		fmt.Fprintf(os.Stderr, "bigrag mcp: %q isn't a valid URL.\n", *baseURL)
		return exitUsage
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	backend := &client{caller: remoteCaller{base: base, apiKey: *apiKey, http: &http.Client{Timeout: remoteTimeout}}}
	pinned := ""
	if *apiKey == "" {
		fmt.Fprintln(os.Stderr, "bigrag mcp: no API key is set (BIGRAG_API_KEY or -api-key); protected calls will fail.")
	} else {
		var err error
		pinned, err = backend.pinnedCollection(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bigrag mcp: %v\n", err)
			return 1
		}
	}

	err := newServer(backend, pinned, config.Version()).Run(ctx, &sdk.StdioTransport{})
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, io.EOF) {
		fmt.Fprintf(os.Stderr, "bigrag mcp: %v\n", err)
		return 1
	}
	return 0
}

func envOr(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
