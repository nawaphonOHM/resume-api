//go:build realmongo

// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func verifyDetailsPayload(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	d := decodePayload[*Details](t, registrations, "/details")
	if d == nil {
		t.Fatal("details payload is nil")
	}
	checkNonEmptyString(t, "birthDate", d.BirthDate)
	checkNonEmptyString(t, "email", d.Email)
	checkNonEmptyString(t, "location", d.Location)
	checkNonEmptyString(t, "nationality", d.Nationality)
	checkNonEmptyString(t, "phoneLabel", d.PhoneLabel)
}

func verifyEducationLogo(t *testing.T, logo *Logo) {
	t.Helper()
	if logo != nil {
		checkNonEmptyString(t, "institutionLogo.src", logo.Src)
	}
}

func verifySeniorProject(t *testing.T, sp *SeniorProject) {
	t.Helper()
	if sp != nil {
		checkNonEmptyString(t, "seniorProject.name", sp.Name)
		checkNonEmptyString(t, "seniorProject.url", sp.URL)
	}
}

func verifyEducationPayload(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	e := decodePayload[*Education](t, registrations, "/educations")
	if e == nil {
		t.Fatal("education payload is nil")
	}
	checkNonEmptyString(t, "institution", e.Institution)
	checkNonEmptyString(t, "degree", e.Degree)
	checkNonEmptyString(t, "period", e.Period)
	checkNonEmptyString(t, "gpax", e.GPAX)
	verifyEducationLogo(t, e.InstitutionLogo)
	verifySeniorProject(t, e.SeniorProject)
}

func verifyExperienceItem(t *testing.T, item *ExperienceItem) {
	t.Helper()
	if item == nil {
		t.Fatal("experience item is nil")
	}
	checkNonEmptyString(t, "company", item.Company)
	checkNonEmptyString(t, "role", item.Role)
	checkNonEmptyString(t, "period", item.Period)
	checkNonEmptyString(t, "location", item.Location)
}

func verifyExperiencesPayload(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	items := decodePayload[[]*ExperienceItem](t, registrations, "/experiences")
	if len(items) == 0 {
		t.Fatal("experiences payload is empty")
	}
	for _, item := range items {
		verifyExperienceItem(t, item)
	}
}

func verifyExperienceSummaryPayload(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	value := decodePayload[string](t, registrations, "/experiences/summary")
	checkNonEmptyString(t, "experience summary", value)
}

func verifyLinkItem(t *testing.T, item *LinkItem) {
	t.Helper()
	if item == nil {
		t.Fatal("link item is nil")
	}
	checkNonEmptyString(t, "label", item.Label)
	checkNonEmptyString(t, "url", item.URL)
	if item.Logo != nil {
		checkNonEmptyString(t, "logo.src", item.Logo.Src)
	}
}

func verifyLinksPayload(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	items := decodePayload[[]*LinkItem](t, registrations, "/links")
	if len(items) == 0 {
		t.Fatal("links payload is empty")
	}
	for _, item := range items {
		verifyLinkItem(t, item)
	}
}
