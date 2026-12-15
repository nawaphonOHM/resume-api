package resume

import (
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type deprecationMetadata struct {
	date time.Time
	link string
}

func TestHandler_RouteDeprecation(t *testing.T) {
	expected := map[versionedRoute]deprecationMetadata{
		{version: 1, path: "/details"}: {
			date: parseDeprecationTestDate(t, "2026-12-07T19:22:00Z"),
		},
		{version: 1, path: "/summaries"}: {
			date: parseDeprecationTestDate(t, "2026-12-11T18:39:00Z"),
			link: "/api/v2/summaries",
		},
	}
	registrations := Routes(NewHandler(NewService(&MemoryRepository{})))
	verifyRouteDeprecations(t, registrations, expected)
	if len(expected) != 0 {
		t.Errorf("missing deprecation metadata for routes: %v", expected)
	}
}

func verifyRouteDeprecations(
	t *testing.T, registrations []*rest.RRestAPIRegistration, expected map[versionedRoute]deprecationMetadata,
) {
	t.Helper()
	for _, registration := range registrations {
		for _, api := range registration.Apis {
			route := versionedRoute{
				version: int(registration.Version),
				path:    string(registration.Prefix) + string(api.Path),
			}
			verifyRouteDeprecation(t, route, api, expected)
		}
	}
}

func verifyRouteDeprecation(
	t *testing.T, route versionedRoute, api *rest.ExportableAPI, expected map[versionedRoute]deprecationMetadata,
) {
	t.Helper()
	metadata, deprecated := expected[route]
	if api.IsDeprecated != deprecated {
		t.Errorf("route %v deprecated flag = %t, want %t", route, api.IsDeprecated, deprecated)
	}
	if !deprecated {
		verifyUndeprecatedMetadata(t, route, api)
		return
	}
	verifyDeprecationMetadata(t, route, api, metadata)
	delete(expected, route)
}

func verifyUndeprecatedMetadata(t *testing.T, route versionedRoute, api *rest.ExportableAPI) {
	t.Helper()
	if api.DeprecationDate != nil || api.DeprecationLink != "" {
		t.Errorf("route %v has unexpected deprecation metadata", route)
	}
}

func verifyDeprecationMetadata(
	t *testing.T, route versionedRoute, api *rest.ExportableAPI, expected deprecationMetadata,
) {
	t.Helper()
	verifyDeprecationDate(t, route, api, expected.date)
	if api.DeprecationLink != expected.link {
		t.Errorf("route %v deprecation link = %q, want %q", route, api.DeprecationLink, expected.link)
	}
}

func verifyDeprecationDate(t *testing.T, route versionedRoute, api *rest.ExportableAPI, expected time.Time) {
	t.Helper()
	if api.DeprecationDate == nil {
		t.Errorf("route %v has no deprecation date", route)
	} else if !api.DeprecationDate.Equal(expected) {
		t.Errorf("route %v deprecation date = %s, want %s", route, api.DeprecationDate, expected)
	}
}

func parseDeprecationTestDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("invalid deprecation test date %q: %v", value, err)
	}
	return date
}
