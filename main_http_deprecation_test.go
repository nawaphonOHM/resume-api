package main

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/nawaphonOHM/resume-api/internal/resume"
)

func TestDeprecatedRoutesOverHTTP(t *testing.T) {
	detailsDate := time.Date(2026, time.December, 7, 19, 22, 0, 0, time.UTC)
	summariesDate := time.Date(2026, time.December, 11, 18, 39, 0, 0, time.UTC)

	t.Run("populated repository", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "populated")
		client := newExperienceHTTPClient(server.url)

		details := requestDeprecatedSuccessData[*resume.Details](
			t, client, "/api/v1/details", detailsDate, "",
		)
		if details == nil || details.Email != "http-test@example.com" {
			t.Fatalf("unexpected details response: %+v", details)
		}

		summaries := requestDeprecatedSuccessData[[]string](
			t, client, "/api/v1/summaries", summariesDate, "/api/v2/summaries",
		)
		if len(summaries) != 1 || summaries[0] != "Experienced engineer" {
			t.Fatalf("unexpected summaries response: %#v", summaries)
		}

		assertNoDeprecationHeaders(t, client, "/api/v1/experiences")
		assertNoDeprecationHeaders(t, client, personalSummaryHTTPPath)
	})

	t.Run("repository errors", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "error")
		client := newExperienceHTTPClient(server.url)

		assertDeprecatedErrorResponse(t, client, "/api/v1/details", detailsDate, "")
		assertDeprecatedErrorResponse(
			t, client, "/api/v1/summaries", summariesDate, "/api/v2/summaries",
		)
	})
}

func requestDeprecatedSuccessData[T any](
	t *testing.T, client *experienceHTTPClient, path string, date time.Time, link string,
) T {
	t.Helper()
	response := getHTTPResponse(t, client, path)
	defer closeHTTPTestResponse(t, response)
	validateSuccessStatus(t, response, path)
	assertDeprecationHeaders(t, response, date, link)
	return decodeSuccessEnvelope[T](t, response, path)
}

func assertDeprecatedErrorResponse(
	t *testing.T, client *experienceHTTPClient, path string, date time.Time, link string,
) {
	t.Helper()
	response := getHTTPResponse(t, client, path)
	defer closeHTTPTestResponse(t, response)
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("GET %s returned status %d, want %d", path, response.StatusCode, http.StatusInternalServerError)
	}
	assertDeprecationHeaders(t, response, date, link)
}

func assertNoDeprecationHeaders(t *testing.T, client *experienceHTTPClient, path string) {
	t.Helper()
	response := getHTTPResponse(t, client, path)
	defer closeHTTPTestResponse(t, response)
	validateSuccessStatus(t, response, path)
	if got := response.Header.Get("Deprecation"); got != "" {
		t.Errorf("GET %s returned unexpected Deprecation header %q", path, got)
	}
	if got := response.Header.Values("Link"); len(got) != 0 {
		t.Errorf("GET %s returned unexpected Link headers %q", path, got)
	}
}

func assertDeprecationHeaders(t *testing.T, response *http.Response, date time.Time, link string) {
	t.Helper()
	wantDate := "@" + strconv.FormatInt(date.Unix(), 10)
	if got := response.Header.Get("Deprecation"); got != wantDate {
		t.Errorf("Deprecation header = %q, want %q", got, wantDate)
	}
	wantLink := ""
	if link != "" {
		wantLink = `<` + link + `>; rel="deprecation"`
	}
	if got := response.Header.Values("Link"); wantLink == "" {
		if len(got) != 0 {
			t.Errorf("Link headers = %q, want none", got)
		}
	} else if len(got) != 1 || got[0] != wantLink {
		t.Errorf("Link headers = %q, want [%q]", got, wantLink)
	}
}
