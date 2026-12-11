// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

// Routes returns the route registrations for resume API version 1.
func Routes(h *Handler) []*rest.RRestAPIRegistration {
	return []*rest.RRestAPIRegistration{
		{
			Prefix:  "",
			Version: 1,
			Apis: []*rest.ExportableAPI{
				{Path: "/details", Method: rest.GET, Handler: h.GetDetails},
				{Path: "/educations", Method: rest.GET, Handler: h.GetEducations},
				{Path: "/links", Method: rest.GET, Handler: h.GetLinks},
				{Path: "/names", Method: rest.GET, Handler: h.GetNames},
				{Path: "/skills", Method: rest.GET, Handler: h.GetSkills},
				{Path: "/summaries", Method: rest.GET, Handler: h.GetSummaries},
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
				{Path: "/summaries", Method: rest.GET, Handler: h.GetPersonalSummary},
			},
		},
	}
}
