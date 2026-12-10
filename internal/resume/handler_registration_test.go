package resume

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func TestHandler_Routes(t *testing.T) {
	repo := &MemoryRepository{
		Experience:        []*ExperienceItem{{Company: "Corp"}},
		ExperienceSummary: "Experienced backend engineer",
	}
	handler := NewHandler(NewService(repo))
	registrations := Routes(handler)
	verifyRegistrationCount(t, registrations)
	verifyRegistrationGroups(t, registrations)
	verifyAllRegistrationMethods(t, registrations)
	verifyRegistrationPaths(t, registrations)
	verifyUniqueRegistrationPaths(t, registrations)
	verifyExperienceRouteHandlers(t, registrations, handler, repo)
}

func verifyRegistrationCount(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	if len(registrations) != 2 {
		t.Fatalf("expected 2 route registrations, got %d", len(registrations))
	}
}

func verifyRegistrationGroups(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	verifyRegistrationGroup(t, registrations[0], "", expectedGeneralRouteCount)
	verifyRegistrationGroup(t, registrations[1], "/experiences", expectedExperienceRoutes)
}

func verifyRegistrationGroup(t *testing.T, registration *rest.RRestAPIRegistration, prefix string, routeCount int) {
	t.Helper()
	verifyRegistrationPrefix(t, registration, prefix)
	verifyRegistrationVersion(t, registration)
	verifyRegistrationRouteCount(t, registration, routeCount)
}

func verifyAllRegistrationMethods(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	for _, registration := range registrations {
		verifyAllRouteMethods(t, registration.Apis)
	}
}

func verifyRegistrationPaths(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	verifyChildPaths(t, registrations[0], []string{
		"/details", "/educations", "/links", "/names", "/personal_summary", "/skills", "/summaries", "/titles",
	})
	verifyChildPaths(t, registrations[1], []string{"", "/summary"})
}

func verifyChildPaths(t *testing.T, registration *rest.RRestAPIRegistration, expected []string) {
	t.Helper()
	for i, path := range expected {
		if string(registration.Apis[i].Path) != path {
			t.Fatalf("expected child path %q at index %d, got %q", path, i, registration.Apis[i].Path)
		}
	}
}

func verifyUniqueRegistrationPaths(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	seen := make(map[string]struct{}, expectedTotalRoutes)
	for _, registration := range registrations {
		for _, api := range registration.Apis {
			addUniqueRegistrationPath(t, seen, string(registration.Prefix)+string(api.Path))
		}
	}
	assertUniqueRegistrationPathCount(t, seen)
}

func addUniqueRegistrationPath(t *testing.T, seen map[string]struct{}, path string) {
	t.Helper()
	if _, exists := seen[path]; exists {
		t.Fatalf("duplicate route path %q", path)
	}
	seen[path] = struct{}{}
}
