// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

// GetSummaries handles GET /v1/summaries.
func (h *Handler) GetSummaries(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetSummaries(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_summaries", err)
	}
	return rest.OK(data)
}

// GetExperienceSummary handles GET /v1/experiences/summary.
func (h *Handler) GetExperienceSummary(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetExperienceSummary(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_experience_summary", err)
	}
	return rest.OK(data)
}

// GetPersonalSummary handles GET /v1/personal_summary.
func (h *Handler) GetPersonalSummary(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetPersonalSummary(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_personal_summary", err)
	}
	return rest.OK(data)
}
