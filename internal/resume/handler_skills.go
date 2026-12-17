// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

// GetSkills handles GET /v1/skills.
func (h *Handler) GetSkills(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetSkills(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_skills", err)
	}
	return rest.OK(data)
}

// GetSkillsV2 handles GET /v2/skills.
func (h *Handler) GetSkillsV2(requestCtx rest.Context) rest.Response {
	data, err := h.service.GetSkillsV2(context.Background())
	if err != nil {
		return h.mapError(requestCtx, "get_skills", err)
	}
	return rest.OK(data)
}
