package main

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/nawaphonOHM/resume-api/internal/resume"
)

type deprecationExpectation struct {
	date time.Time
	path string
	link string
}

func requestDeprecatedSuccessData[T any](
	t *testing.T, client *experienceHTTPClient, expected deprecationExpectation,
) T {
	t.Helper()
	response := getHTTPResponse(t, client, expected.path)
	defer closeHTTPTestResponse(t, response)
	validateSuccessStatus(t, response, expected.path)
	assertDeprecationHeaders(t, response, expected)
	return decodeSuccessEnvelope[T](t, response, expected.path)
}

func assertDeprecatedDetails(t *testing.T, details *resume.Details) {
	t.Helper()
	if details == nil || details.Email != "http-test@example.com" {
		t.Fatalf("unexpected details response: %+v", details)
	}
}

func assertDeprecatedSummaries(t *testing.T, summaries []string) {
	t.Helper()
	if len(summaries) != 1 || summaries[0] != "Experienced engineer" {
		t.Fatalf("unexpected summaries response: %#v", summaries)
	}
}

func assertDeprecatedErrorResponse(t *testing.T, client *experienceHTTPClient, expected deprecationExpectation) {
	t.Helper()
	response := getHTTPResponse(t, client, expected.path)
	defer closeHTTPTestResponse(t, response)
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf(
			"GET %s returned status %d, want %d", expected.path, response.StatusCode, http.StatusInternalServerError,
		)
	}
	assertDeprecationHeaders(t, response, expected)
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

func assertDeprecationHeaders(t *testing.T, response *http.Response, expected deprecationExpectation) {
	t.Helper()
	wantDate := fmt.Sprintf("@%d", expected.date.Unix())
	if got := response.Header.Get("Deprecation"); got != wantDate {
		t.Errorf("Deprecation header = %q, want %q", got, wantDate)
	}
	assertDeprecationLink(t, response.Header.Values("Link"), expected.link)
}

func assertDeprecationLink(t *testing.T, got []string, link string) {
	t.Helper()
	var want []string
	if link != "" {
		want = []string{fmt.Sprintf(`<%s>; rel="deprecation"`, link)}
	}
	if !slices.Equal(got, want) {
		t.Errorf("Link headers = %q, want %q", got, want)
	}
}

func parseDeprecationTestDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("invalid deprecation test date %q: %v", value, err)
	}
	return date
}
