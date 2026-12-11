// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

const (
	expectedTotalRoutes            = 10
	expectedRegistrationGroupCount = 3
	expectedGeneralRouteCount      = 7
	expectedExperienceRoutes       = 2
	expectedPersonalSummaryRoutes  = 1
)

func TestHandler_GetDetails(t *testing.T) {
	repo := &MemoryRepository{Details: &Details{Email: "test@example.com"}}
	h := NewHandler(NewService(repo))
	assertStatus(t, h.GetDetails(nil), http.StatusOK)
	repo.Details = nil
	assertStatus(t, h.GetDetails(nil), http.StatusNotFound)
}

func TestHandler_GetEducations(t *testing.T) {
	repo := &MemoryRepository{Education: &Education{Degree: "B.Sc."}}
	h := NewHandler(NewService(repo))
	assertStatus(t, h.GetEducations(nil), http.StatusOK)
	repo.Education = nil
	assertStatus(t, h.GetEducations(nil), http.StatusNotFound)
}

func TestHandler_GetExperiences(t *testing.T) {
	repo := &MemoryRepository{Experience: []*ExperienceItem{{Company: "Corp"}}}
	h := NewHandler(NewService(repo))
	assertStatus(t, h.GetExperiences(nil), http.StatusOK)
	repo.Experience = nil
	assertStatus(t, h.GetExperiences(nil), http.StatusNotFound)
}

func TestHandler_GetExperienceSummary(t *testing.T) {
	const expected = "Experienced backend engineer"
	repo := &MemoryRepository{ExperienceSummary: expected}
	h := NewHandler(NewService(repo))
	response := h.GetExperienceSummary(nil)
	assertJSONData(t, response, expected)

	repo.ExperienceSummary = ""
	assertStatus(t, h.GetExperienceSummary(nil), http.StatusNotFound)
}

func TestHandler_Routes_ExperienceSummary(t *testing.T) {
	const expected = "Experienced backend engineer"
	reg := Routes(NewHandler(NewService(&MemoryRepository{ExperienceSummary: expected})))
	api := findRouteAPI(reg, versionedRoute{version: 1, path: "/experiences/summary"})
	if api == nil {
		t.Fatal("missing /experiences/summary route")
	}
	verifyRouteMethod(t, api)
	assertJSONData(t, api.Handler(nil), expected)
}

func verifyRouteMethod(t *testing.T, api *rest.ExportableAPI) {
	t.Helper()
	if api.Method != rest.GET {
		t.Fatalf("expected GET method, got %s", api.Method)
	}
}

func verifyAllRouteMethods(t *testing.T, apis []*rest.ExportableAPI) {
	t.Helper()
	for _, api := range apis {
		verifyRouteMethod(t, api)
	}
}
