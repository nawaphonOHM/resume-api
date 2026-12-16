package main

import (
	"testing"

	"github.com/nawaphonOHM/resume-api/internal/resume"
)

func TestDeprecatedRoutesOverHTTP(t *testing.T) {
	details := deprecationExpectation{
		path: "/api/v1/details", date: parseDeprecationTestDate(t, "2026-12-07T19:22:00Z"),
	}
	summaries := deprecationExpectation{
		path: "/api/v1/summaries", date: parseDeprecationTestDate(t, "2026-12-11T18:39:00Z"),
		link: "/api/v2/summaries",
	}

	t.Run("populated repository", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "populated")
		client := newExperienceHTTPClient(server.url)

		detailsData := requestDeprecatedSuccessData[*resume.Details](t, client, details)
		assertDeprecatedDetails(t, detailsData)
		summariesData := requestDeprecatedSuccessData[[]string](t, client, summaries)
		assertDeprecatedSummaries(t, summariesData)

		assertNoDeprecationHeaders(t, client, "/api/v1/experiences")
		assertNoDeprecationHeaders(t, client, personalSummaryHTTPPath)
	})

	t.Run("repository errors", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "error")
		client := newExperienceHTTPClient(server.url)

		assertDeprecatedErrorResponse(t, client, details)
		assertDeprecatedErrorResponse(t, client, summaries)
	})
}
