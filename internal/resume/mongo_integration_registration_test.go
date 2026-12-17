//go:build realmongo

// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func TestRoutes_Integration_Mongo(t *testing.T) {
	repo := connectURIRepository(t)
	svc := NewService(repo)
	registrations := Routes(NewHandler(svc))

	verifyRoutesHeader(t, registrations)
	verifyRoutesAPIs(t, registrations)
	verifyRegisteredEndpoints(t, registrations)
	verifyPayloadIntegrity(t, registrations)
}

func verifyEndpointStatus(t *testing.T, api *rest.ExportableAPI) {
	t.Helper()
	resp := api.Handler(nil)
	if resp.StatusCode() != http.StatusOK {
		t.Fatalf("endpoint %s returned unexpected status: %d", api.Path, resp.StatusCode())
	}
}

func isV2SkillsRoute(registration *rest.RRestAPIRegistration, api *rest.ExportableAPI) bool {
	return registration.Version == 2 && string(api.Path) == "/skills"
}

func verifyRegisteredEndpoints(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	for _, registration := range registrations {
		verifyRegistrationEndpoints(t, registration)
	}
}

func verifyRegistrationEndpoints(t *testing.T, registration *rest.RRestAPIRegistration) {
	t.Helper()
	for _, api := range registration.Apis {
		if isV2SkillsRoute(registration, api) {
			continue
		}
		verifyEndpointStatus(t, api)
	}
}
