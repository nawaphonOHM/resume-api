package main

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/nawaphonOHM/resume-api/internal/resume"
)

const personalSummaryHTTPPath = "/api/v1/personal_summary"

func TestPersonalSummaryRouteOverHTTP(t *testing.T) {
	t.Run("populated repository", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "populated")
		verifyPopulatedPersonalSummaryResponse(t, server.url)
	})
	t.Run("missing data", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "empty")
		assertHTTPStatus(t, newExperienceHTTPClient(server.url), personalSummaryHTTPPath, http.StatusNotFound)
	})
	t.Run("empty array", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "empty-personal-summary")
		items := requestSuccessData[[]*resume.PersonalSummaryItem](
			t, newExperienceHTTPClient(server.url), personalSummaryHTTPPath,
		)
		if items == nil || len(items) != 0 {
			t.Fatalf("expected an empty non-nil personal summary, got %#v", items)
		}
	})
	t.Run("repository error", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "error")
		assertHTTPStatus(
			t, newExperienceHTTPClient(server.url), personalSummaryHTTPPath,
			http.StatusInternalServerError,
		)
	})
}

func verifyPopulatedPersonalSummaryResponse(t *testing.T, baseURL string) {
	t.Helper()
	items := requestUnredirectedSuccessData[[]*resume.PersonalSummaryItem](
		t, newExperienceHTTPClient(baseURL), personalSummaryHTTPPath,
	)
	if len(items) != 1 {
		t.Fatalf("expected one personal summary item, got %#v", items)
	}
	if items[0] == nil {
		t.Fatal("expected personal summary item")
	}
	verifyPersonalSummaryItem(t, items[0])
}

func verifyPersonalSummaryItem(t *testing.T, item *resume.PersonalSummaryItem) {
	t.Helper()
	expected := &resume.PersonalSummaryItem{
		Title: "Introduction", Detail: "HTTP test summary", OrderNumber: 1,
	}
	if !reflect.DeepEqual(item, expected) {
		t.Fatalf("unexpected personal summary response: %+v", item)
	}
}
