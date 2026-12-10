// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"errors"
	"net/http"
	"testing"
)

func TestHandler_GetPersonalSummary(t *testing.T) {
	expected := []*PersonalSummaryItem{{Title: "Introduction", Detail: "First detail", OrderNumber: 1}}
	repo := &MemoryRepository{PersonalSummary: expected}
	handler := NewHandler(NewService(repo))
	assertJSONData(t, handler.GetPersonalSummary(nil), expected)

	repo.PersonalSummary = make([]*PersonalSummaryItem, 0)
	assertJSONData(t, handler.GetPersonalSummary(nil), repo.PersonalSummary)

	repo.PersonalSummary = nil
	assertStatus(t, handler.GetPersonalSummary(nil), http.StatusNotFound)

	repo.Err = errors.New("personal summary database error")
	assertStatus(t, handler.GetPersonalSummary(nil), http.StatusInternalServerError)
}

func TestHandler_Routes_PersonalSummary(t *testing.T) {
	expected := []*PersonalSummaryItem{{Title: "Introduction", Detail: "First detail", OrderNumber: 1}}
	registrations := Routes(NewHandler(NewService(&MemoryRepository{PersonalSummary: expected})))
	api := findRouteAPI(registrations, "/personal_summary")
	if api == nil {
		t.Fatal("missing /personal_summary route")
	}
	verifyRouteMethod(t, api)
	assertJSONData(t, api.Handler(nil), expected)
}
