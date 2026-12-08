//go:build realmongo

package resume

import (
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

const expectedMongoIntegrationRouteCount = 9

func verifyRouteAPI(t *testing.T, api *rest.ExportableAPI, path string) {
	t.Helper()
	if string(api.Path) != path {
		t.Fatalf("unexpected path: %s", api.Path)
	}
	if api.Method != rest.GET {
		t.Fatalf("unexpected method: %s", api.Method)
	}
}

func verifyRoutesHeader(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	if len(registrations) != 2 {
		t.Fatalf("expected 2 route registrations, got %d", len(registrations))
	}
	verifyRouteRegistration(t, registrations[0], "")
	verifyRouteRegistration(t, registrations[1], "/experiences")
}

func verifyRouteRegistration(t *testing.T, registration *rest.RRestAPIRegistration, prefix string) {
	t.Helper()
	if string(registration.Prefix) != prefix {
		t.Fatalf("unexpected route prefix: %q", registration.Prefix)
	}
	if registration.Version != 1 {
		t.Fatalf("unexpected route version: %d", registration.Version)
	}
}

func verifyRoutesAPIs(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	pathsByGroup := [][]string{
		{"/details", "/educations", "/links", "/names", "/skills", "/summaries", "/titles"},
		{"", "/summary"},
	}
	seenPaths := make(map[string]struct{}, expectedMongoIntegrationRouteCount)
	for group, registration := range registrations {
		verifyRegistrationAPIs(t, registration, pathsByGroup[group], seenPaths)
	}
	verifyUniqueMongoRouteCount(t, seenPaths)
}
func verifyRegistrationAPIs(
	t *testing.T, registration *rest.RRestAPIRegistration, expected []string, seenPaths map[string]struct{},
) {
	t.Helper()
	if len(registration.Apis) != len(expected) {
		t.Fatalf("expected %d apis, got %d", len(expected), len(registration.Apis))
	}
	for i, path := range expected {
		verifyRouteAPI(t, registration.Apis[i], path)
		addUniqueMongoRoutePath(t, seenPaths, string(registration.Prefix)+path)
	}
}

func addUniqueMongoRoutePath(t *testing.T, seenPaths map[string]struct{}, path string) {
	t.Helper()
	if _, exists := seenPaths[path]; exists {
		t.Fatalf("duplicate route path %q", path)
	}
	seenPaths[path] = struct{}{}
}

func verifyUniqueMongoRouteCount(t *testing.T, seenPaths map[string]struct{}) {
	t.Helper()
	if len(seenPaths) != expectedMongoIntegrationRouteCount {
		t.Fatalf("expected %d unique route paths, got %d", expectedMongoIntegrationRouteCount, len(seenPaths))
	}
}

func verifyEndpointStatus(t *testing.T, api *rest.ExportableAPI) {
	t.Helper()
	resp := api.Handler(nil)
	if resp.StatusCode() != http.StatusOK {
		t.Fatalf("endpoint %s returned unexpected status: %d", api.Path, resp.StatusCode())
	}
}

func verifyRegisteredEndpoints(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	for _, registration := range registrations {
		for _, api := range registration.Apis {
			verifyEndpointStatus(t, api)
		}
	}
}
