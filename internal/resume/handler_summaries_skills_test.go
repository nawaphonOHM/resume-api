// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"errors"
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func TestHandler_GetSummaries(t *testing.T) {
	expected := []string{"Experienced backend engineer", "Go specialist"}
	repo := &MemoryRepository{Summaries: expected}
	h := NewHandler(NewService(repo))
	assertJSONData(t, h.GetSummaries(nil), expected)
	repo.Summaries = nil
	assertStatus(t, h.GetSummaries(nil), http.StatusNotFound)
}

func TestHandler_GetSummaries_InternalError(t *testing.T) {
	repo := &MemoryRepository{Err: errors.New("summaries db error")}
	h := NewHandler(NewService(repo))
	assertStatus(t, h.GetSummaries(nil), http.StatusInternalServerError)
}

func TestHandler_GetSkills(t *testing.T) {
	expected := []string{"Go", "MongoDB", "Distributed Systems"}
	repo := &MemoryRepository{Skills: expected}
	h := NewHandler(NewService(repo))
	assertJSONData(t, h.GetSkills(nil), expected)
	repo.Skills = nil
	assertStatus(t, h.GetSkills(nil), http.StatusNotFound)
}

func TestHandler_GetSkills_InternalError(t *testing.T) {
	repo := &MemoryRepository{Err: errors.New("skills db error")}
	h := NewHandler(NewService(repo))
	assertStatus(t, h.GetSkills(nil), http.StatusInternalServerError)
}

func TestHandler_GetSkillsV2(t *testing.T) {
	expected := []SkillItem{{URL: "spring.svg"}, {URL: "apache-kafka.svg"}, {URL: "go.svg"}}
	repo := &MemoryRepository{Skills: []string{"Go"}, SkillsV2: expected}
	h := NewHandler(NewService(repo))
	assertJSONData(t, h.GetSkillsV2(nil), expected)
	repo.SkillsV2 = nil
	assertStatus(t, h.GetSkillsV2(nil), http.StatusNotFound)
	repo.SkillsV2 = make([]SkillItem, 0)
	assertStatus(t, h.GetSkillsV2(nil), http.StatusNotFound)
}

func TestHandler_GetSkillsV2_InternalError(t *testing.T) {
	repo := &MemoryRepository{Err: errors.New("skills db error")}
	h := NewHandler(NewService(repo))
	assertStatus(t, h.GetSkillsV2(nil), http.StatusInternalServerError)
}

func findRouteAPI(registrations []*rest.RRestAPIRegistration, route versionedRoute) *rest.ExportableAPI {
	for _, registration := range registrations {
		if api := findVersionedRegistrationRouteAPI(registration, route); api != nil {
			return api
		}
	}
	return nil
}

func findVersionedRegistrationRouteAPI(
	registration *rest.RRestAPIRegistration, route versionedRoute,
) *rest.ExportableAPI {
	if int(registration.Version) != route.version {
		return nil
	}
	return findRegistrationRouteAPI(registration, route.path)
}

type versionedRoute struct {
	path    string
	version int
}

func findRegistrationRouteAPI(registration *rest.RRestAPIRegistration, path string) *rest.ExportableAPI {
	for _, api := range registration.Apis {
		if string(registration.Prefix)+string(api.Path) == path {
			return api
		}
	}
	return nil
}

func verifyRoutePayload[T any](
	t *testing.T, registrations []*rest.RRestAPIRegistration, route versionedRoute, expected T,
) {
	t.Helper()
	api := findRouteAPI(registrations, route)
	if api == nil {
		t.Fatalf("missing %s route", route.path)
	}
	assertJSONData(t, api.Handler(nil), expected)
}

func TestHandler_Routes_SummariesAndSkills(t *testing.T) {
	sums := []string{"Experienced backend engineer"}
	skills := []string{"Go", "MongoDB"}
	skillsV2 := []SkillItem{{URL: "spring.svg"}, {URL: "go.svg"}}
	repo := &MemoryRepository{Summaries: sums, Skills: skills, SkillsV2: skillsV2}
	reg := Routes(NewHandler(NewService(repo)))
	verifyRoutePayload(t, reg, versionedRoute{version: 1, path: "/summaries"}, sums)
	verifyRoutePayload(t, reg, versionedRoute{version: 1, path: "/skills"}, skills)
	verifyRoutePayload(t, reg, versionedRoute{version: 2, path: "/skills"}, skillsV2)
}
