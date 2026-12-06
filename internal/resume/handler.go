// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"net/http"
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type handlerLogFunc func(context.Context, string, ...any)

var mongoConnectionStringPattern = regexp.MustCompile(`(?i)\bmongodb(?:\+srv)?://[^\s"'<>]+`)

// Handler handles REST requests for resume data.
type Handler struct {
	service      Service
	warnContext  handlerLogFunc
	errorContext handlerLogFunc
}

// NewHandler creates a new Handler instance.
func NewHandler(service Service) *Handler {
	return &Handler{
		service:      service,
		warnContext:  logging.WarnContext,
		errorContext: logging.ErrorContext,
	}
}

func (h *Handler) mapError(requestCtx rest.Context, operation string, err error) rest.Response {
	ctx := context.Background()
	if requestCtx != nil && requestCtx.Context() != nil {
		ctx = requestCtx.Context()
	}
	logArgs := []any{
		"operation", operation,
		"status", http.StatusInternalServerError,
		"error", sanitizeError(err),
	}
	if errors.Is(err, ErrNotFound) {
		logArgs[3] = http.StatusNotFound
		h.warnContext(ctx, "resume request failed", logArgs...)
		return rest.NotFound("NOT_FOUND", "resource not found")
	}
	h.errorContext(ctx, "resume request failed", logArgs...)
	return rest.InternalServerError("INTERNAL_SERVER_ERROR", "internal server error")
}

func sanitizeError(err error) string {
	if err == nil {
		return ""
	}
	return mongoConnectionStringPattern.ReplaceAllString(err.Error(), "mongodb://[REDACTED]")
}

// GetDetails handles GET /v1/details.
func (h *Handler) GetDetails(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetDetails(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_details", err)
	}
	return rest.OK(data)
}

// GetEducations handles GET /v1/educations.
func (h *Handler) GetEducations(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetEducations(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_educations", err)
	}
	return rest.OK(data)
}

// GetExperiences handles GET /v1/experiences.
func (h *Handler) GetExperiences(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetExperiences(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_experiences", err)
	}
	return rest.OK(data)
}

// GetLinks handles GET /v1/links.
func (h *Handler) GetLinks(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetLinks(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_links", err)
	}
	return rest.OK(data)
}

// GetNames handles GET /v1/names.
func (h *Handler) GetNames(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetNames(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_names", err)
	}
	return rest.OK(data)
}

// GetTitles handles GET /v1/titles.
func (h *Handler) GetTitles(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetTitles(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_titles", err)
	}
	return rest.OK(data)
}
