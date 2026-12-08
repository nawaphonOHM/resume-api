package main

import (
	"net/http"
	"testing"

	"github.com/nawaphonOHM/resume-api/internal/resume"
)

func TestExperienceRoutesOverHTTP(t *testing.T) {
	t.Run("populated repository", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "populated")
		verifyPopulatedExperienceResponses(t, server.url)
	})
	t.Run("missing data", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "empty")
		verifyMissingExperienceResponses(t, server.url)
	})
}

func verifyPopulatedExperienceResponses(t *testing.T, baseURL string) {
	t.Helper()
	client := newExperienceHTTPClient(baseURL)
	verifyExperienceData(t, client)
	verifyDetailsData(t, client)
}

func verifyExperienceData(t *testing.T, client *experienceHTTPClient) {
	t.Helper()
	items := requestUnredirectedSuccessData[[]*resume.ExperienceItem](t, client, "/api/v1/experiences")
	verifyExperienceItems(t, items)
	summary := requestSuccessData[string](t, client, "/api/v1/experiences/summary")
	if summary != "Experienced engineer" {
		t.Fatalf("unexpected experience summary: %q", summary)
	}
}

func verifyExperienceItems(t *testing.T, items []*resume.ExperienceItem) {
	t.Helper()
	if len(items) != 1 {
		t.Fatalf("expected one experience item, got %d", len(items))
	}
	verifyExperienceCompany(t, items[0])
}

func verifyExperienceCompany(t *testing.T, item *resume.ExperienceItem) {
	t.Helper()
	if item == nil {
		t.Fatal("expected an experience item")
	}
	if item.Company != "Acme" {
		t.Fatalf("unexpected experience company: %q", item.Company)
	}
}

func verifyDetailsData(t *testing.T, client *experienceHTTPClient) {
	t.Helper()
	details := requestSuccessData[*resume.Details](t, client, "/api/v1/details")
	if details == nil || details.Email != "http-test@example.com" {
		t.Fatalf("unexpected details response: %+v", details)
	}
}

func verifyMissingExperienceResponses(t *testing.T, baseURL string) {
	t.Helper()
	client := newExperienceHTTPClient(baseURL)
	assertHTTPStatus(t, client, "/api/v1/experiences", http.StatusNotFound)
	assertHTTPStatus(t, client, "/api/v1/experiences/summary", http.StatusNotFound)
}
