// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

// Routes returns the route registrations for resume API version 1.
func Routes(h *Handler) []*rest.RRestAPIRegistration {
	const (
		deprecationYear            = 2026
		detailsDeprecationDay      = 7
		detailsDeprecationHour     = 19
		detailsDeprecationMinute   = 22
		summariesDeprecationDay    = 11
		summariesDeprecationHour   = 18
		summariesDeprecationMinute = 39
	)
	detailsDeprecationDate := time.Date(
		deprecationYear, time.December, detailsDeprecationDay,
		detailsDeprecationHour, detailsDeprecationMinute, 0, 0, time.UTC,
	)
	summariesDeprecationDate := time.Date(
		deprecationYear, time.December, summariesDeprecationDay,
		summariesDeprecationHour, summariesDeprecationMinute, 0, 0, time.UTC,
	)
	return []*rest.RRestAPIRegistration{
		{
			Prefix:  "",
			Version: 1,
			Apis: []*rest.ExportableAPI{
				{
					Path: "/details", Method: rest.GET, Handler: h.GetDetails,
					IsDeprecated: true, DeprecationDate: &detailsDeprecationDate,
				},
				{Path: "/educations", Method: rest.GET, Handler: h.GetEducations},
				{Path: "/links", Method: rest.GET, Handler: h.GetLinks},
				{Path: "/names", Method: rest.GET, Handler: h.GetNames},
				{Path: "/skills", Method: rest.GET, Handler: h.GetSkills},
				{
					Path: "/summaries", Method: rest.GET, Handler: h.GetSummaries,
					IsDeprecated: true, DeprecationDate: &summariesDeprecationDate,
					DeprecationLink: "/api/v2/summaries",
				},
				{Path: "/titles", Method: rest.GET, Handler: h.GetTitles},
			},
		},
		{
			Prefix:  "/experiences",
			Version: 1,
			Apis: []*rest.ExportableAPI{
				{Path: "", Method: rest.GET, Handler: h.GetExperiences},
				{Path: "/summary", Method: rest.GET, Handler: h.GetExperienceSummary},
			},
		},
		{
			Prefix:  "",
			Version: 2,
			Apis: []*rest.ExportableAPI{
				{Path: "/skills", Method: rest.GET, Handler: h.GetSkillsV2},
				{Path: "/summaries", Method: rest.GET, Handler: h.GetPersonalSummary},
			},
		},
	}
}
