package resume

import (
	"testing"
	"time"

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
	verifySummaryRouteHandlers(t, registrations, handler)
	verifyDeprecationMetadata(t, registrations)
}

func verifyRegistrationCount(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	if len(registrations) != expectedRegistrationGroupCount {
		t.Fatalf("expected %d route registrations, got %d", expectedRegistrationGroupCount, len(registrations))
	}
}

func verifyRegistrationGroups(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	verifyRegistrationGroup(t, registrations[0], "", expectedGeneralRouteCount)
	verifyRegistrationVersion(t, registrations[0], 1)
	verifyRegistrationGroup(t, registrations[1], "/experiences", expectedExperienceRoutes)
	verifyRegistrationVersion(t, registrations[1], 1)
	verifyRegistrationGroup(t, registrations[2], "", expectedPersonalSummaryRoutes)
	verifyRegistrationVersion(t, registrations[2], 2)
}

func verifyRegistrationGroup(t *testing.T, registration *rest.RRestAPIRegistration, prefix string, routeCount int) {
	t.Helper()
	verifyRegistrationPrefix(t, registration, prefix)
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
		"/details", "/educations", "/links", "/names", "/skills", "/summaries", "/titles",
	})
	verifyChildPaths(t, registrations[1], []string{"", "/summary"})
	verifyChildPaths(t, registrations[2], []string{"/summaries"})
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
	seen := make(map[int]map[string]struct{}, expectedRegistrationGroupCount)
	routeCount := 0
	for _, registration := range registrations {
		for _, api := range registration.Apis {
			addUniqueRegistrationPath(t, seen, int(registration.Version), string(registration.Prefix)+string(api.Path))
			routeCount++
		}
	}
	assertUniqueRegistrationPathCount(t, routeCount)
}

func addUniqueRegistrationPath(t *testing.T, seen map[int]map[string]struct{}, version int, path string) {
	t.Helper()
	versionPaths, exists := seen[version]
	if !exists {
		versionPaths = make(map[string]struct{})
		seen[version] = versionPaths
	}
	if _, exists := versionPaths[path]; exists {
		t.Fatalf("duplicate route path %q in version %d", path, version)
	}
	versionPaths[path] = struct{}{}
}

func verifyDeprecationMetadata(t *testing.T, registrations []*rest.RRestAPIRegistration) {
	t.Helper()
	type deprecationMetadata struct {
		date time.Time
		link string
	}
	expected := map[versionedRoute]deprecationMetadata{
		{version: 1, path: "/details"}: {
			date: time.Date(2026, time.December, 7, 19, 22, 0, 0, time.UTC),
		},
		{version: 1, path: "/summaries"}: {
			date: time.Date(2026, time.December, 11, 18, 39, 0, 0, time.UTC),
			link: "/api/v2/summaries",
		},
	}

	for _, registration := range registrations {
		for _, api := range registration.Apis {
			route := versionedRoute{
				version: int(registration.Version),
				path:    string(registration.Prefix) + string(api.Path),
			}
			metadata, deprecated := expected[route]
			if api.IsDeprecated != deprecated {
				t.Errorf("route %v deprecated flag = %t, want %t", route, api.IsDeprecated, deprecated)
			}
			if !deprecated {
				if api.DeprecationDate != nil || api.DeprecationLink != "" {
					t.Errorf("route %v has unexpected deprecation metadata", route)
				}
				continue
			}
			if api.DeprecationDate == nil {
				t.Errorf("route %v has no deprecation date", route)
			} else if !api.DeprecationDate.Equal(metadata.date) {
				t.Errorf("route %v deprecation date = %s, want %s", route, api.DeprecationDate, metadata.date)
			}
			if api.DeprecationLink != metadata.link {
				t.Errorf("route %v deprecation link = %q, want %q", route, api.DeprecationLink, metadata.link)
			}
			delete(expected, route)
		}
	}
	if len(expected) != 0 {
		t.Errorf("missing deprecation metadata for routes: %v", expected)
	}
}
