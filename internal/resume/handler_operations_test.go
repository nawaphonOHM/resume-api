// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import "github.com/nawaphonOHM/whatever/v3/pkg/rest"

type handlerOperation struct {
	call func(*Handler, rest.Context) rest.Response
	name string
}

func handlerOperations() []handlerOperation {
	return []handlerOperation{
		{call: (*Handler).GetDetails, name: "get_details"},
		{call: (*Handler).GetEducations, name: "get_educations"},
		{call: (*Handler).GetExperiences, name: "get_experiences"},
		{call: (*Handler).GetExperienceSummary, name: "get_experience_summary"},
		{call: (*Handler).GetLinks, name: "get_links"},
		{call: (*Handler).GetPersonalSummary, name: "get_personal_summary"},
		{call: (*Handler).GetNames, name: "get_names"},
		{call: (*Handler).GetTitles, name: "get_titles"},
		{call: (*Handler).GetSkills, name: "get_skills"},
		{call: (*Handler).GetSummaries, name: "get_summaries"},
	}
}
