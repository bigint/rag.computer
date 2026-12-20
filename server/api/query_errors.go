package api

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/urlsafe"
)

const queryUpstreamCode = "upstream_error"

func querySearchFailure(err error) error {
	var (
		known     *httpapi.Error
		fields    form.FieldErrors
		provider  *embed.ProviderError
		dimension *embed.DimensionError
		request   *url.Error
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &known), errors.As(err, &fields):
		return err
	case errors.Is(err, embed.ErrEmptyQuery):
		return form.Invalid("query", "Enter a query.")
	case errors.As(err, &provider), errors.As(err, &dimension), errors.As(err, &request), urlsafe.IsUnsafe(err),
		errors.Is(err, embed.ErrMissingBaseURL), errors.Is(err, embed.ErrUnknownProvider),
		errors.Is(err, embed.ErrCountMismatch), errors.Is(err, embed.ErrNonFinite):
		return &httpapi.Error{
			Status:  http.StatusBadGateway,
			Code:    queryUpstreamCode,
			Message: queryUpstreamMessage(err),
			Err:     err,
		}
	}
	return err
}

func queryUpstreamMessage(err error) string {
	switch category := embed.Category(err); category {
	case embed.CategoryAuthFailed, embed.CategoryRateLimited, embed.CategoryTimeout, embed.CategoryUnreachable,
		embed.CategoryMisconfigured:
		return (&embed.ProbeError{Category: category}).Error()
	}
	return "The embedding provider returned an error."
}
