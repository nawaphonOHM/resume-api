package main

import (
	"net/http"
	"reflect"
	"testing"
)

const (
	v1SkillsHTTPPath = "/api/v1/skills"
	v2SkillsHTTPPath = "/api/v2/skills"
)

func TestSkillsRoutesOverHTTP(t *testing.T) {
	t.Run("populated repository", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "populated")
		verifyPopulatedSkillsResponses(t, server.url)
	})
	t.Run("missing data", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "empty")
		verifySkillsStatus(t, server.url, http.StatusNotFound)
	})
	t.Run("empty arrays", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "empty-skills")
		verifySkillsStatus(t, server.url, http.StatusNotFound)
	})
	t.Run("repository error", func(t *testing.T) {
		server := startWhateverHTTPTestServer(t, "error")
		verifySkillsStatus(t, server.url, http.StatusInternalServerError)
	})
}

func verifyPopulatedSkillsResponses(t *testing.T, baseURL string) {
	t.Helper()
	client := newExperienceHTTPClient(baseURL)
	verifySkillsResponse(t, client, v1SkillsHTTPPath, []string{"Go", "MongoDB"})
	verifySkillsResponse(t, client, v2SkillsHTTPPath, []string{"Rust", "PostgreSQL"})
}

func verifySkillsResponse(t *testing.T, client *experienceHTTPClient, path string, expected []string) {
	t.Helper()
	got := requestSuccessData[[]string](t, client, path)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("GET %s returned %v, expected %v", path, got, expected)
	}
}

func verifySkillsStatus(t *testing.T, baseURL string, expectedStatus int) {
	t.Helper()
	client := newExperienceHTTPClient(baseURL)
	assertHTTPStatus(t, client, v1SkillsHTTPPath, expectedStatus)
	assertHTTPStatus(t, client, v2SkillsHTTPPath, expectedStatus)
}
