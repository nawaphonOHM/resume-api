//go:build realmongo

package resume

import (
	"strconv"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

const (
	expectedMongoIntegrationRouteCount = 11
	expectedMongoIntegrationGroupCount = 3
)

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
	if len(registrations) != expectedMongoIntegrationGroupCount {
		t.Fatalf("expected %d route registrations, got %d", expectedMongoIntegrationGroupCount, len(registrations))
	}
	verifyRouteRegistration(t, registrations[0], "", 1)
	verifyRouteRegistration(t, registrations[1], "/experiences", 1)
	verifyRouteRegistration(t, registrations[2], "", 2)
}

func verifyRouteRegistration(
	t *testing.T, registration *rest.RRestAPIRegistration, prefix string, version int,
) {
	t.Helper()
	if string(registration.Prefix) != prefix {
		t.Fatalf("unexpected route prefix: %q", registration.Prefix)
	}
	if int(registration.Version) != version {
		t.Fatalf("unexpected route version: %d, want %d", registration.Version, version)
	}
}

func verifyRoutesAPIs(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	pathsByGroup := [][]string{
		{"/details", "/educations", "/links", "/names", "/skills", "/summaries", "/titles"},
		{"", "/summary"},
		{"/skills", "/summaries"},
	}
	seenPaths := make(map[string]struct{}, expectedMongoIntegrationRouteCount)
	for group, registration := range registrations {
		verifyRegistrationAPIs(t, registration, pathsByGroup[group], seenPaths)
	}
	verifyUniqueMongoRouteCount(t, seenPaths)
}
func verifyRegistrationAPIs(
	t *testing.T, registration *rest.RRestAPIRegistration, expected []string,
	seenPaths map[string]struct{},
) {
	t.Helper()
	if len(registration.Apis) != len(expected) {
		t.Fatalf("expected %d apis, got %d", len(expected), len(registration.Apis))
	}
	for i, path := range expected {
		verifyRouteAPI(t, registration.Apis[i], path)
		addUniqueMongoRoutePath(t, seenPaths, int(registration.Version), string(registration.Prefix)+path)
	}
}

func addUniqueMongoRoutePath(
	t *testing.T, seenPaths map[string]struct{}, version int, path string,
) {
	t.Helper()
	route := strconv.Itoa(version) + ":" + path
	if _, exists := seenPaths[route]; exists {
		t.Fatalf("duplicate route path %q in version %d", path, version)
	}
	seenPaths[route] = struct{}{}
}

func verifyUniqueMongoRouteCount(t *testing.T, seenPaths map[string]struct{}) {
	t.Helper()
	if len(seenPaths) != expectedMongoIntegrationRouteCount {
		t.Fatalf("expected %d unique route paths, got %d", expectedMongoIntegrationRouteCount, len(seenPaths))
	}
}
