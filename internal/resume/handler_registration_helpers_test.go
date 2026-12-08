package resume

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func verifyRegistrationPrefix(t *testing.T, registration *rest.RRestAPIRegistration, prefix string) {
	t.Helper()
	if string(registration.Prefix) != prefix {
		t.Fatalf("unexpected route prefix: %q", registration.Prefix)
	}
}

func verifyRegistrationVersion(t *testing.T, registration *rest.RRestAPIRegistration) {
	t.Helper()
	if registration.Version != 1 {
		t.Fatalf("unexpected route version: %d", registration.Version)
	}
}

func verifyRegistrationRouteCount(t *testing.T, registration *rest.RRestAPIRegistration, count int) {
	t.Helper()
	if len(registration.Apis) != count {
		t.Fatalf("expected %d routes, got %d", count, len(registration.Apis))
	}
}

func assertUniqueRegistrationPathCount(t *testing.T, seen map[string]struct{}) {
	t.Helper()
	if len(seen) != expectedTotalRoutes {
		t.Fatalf("expected %d unique route paths, got %d", expectedTotalRoutes, len(seen))
	}
}

func verifyExperienceRouteHandlers(
	t *testing.T, registrations []*rest.RRestAPIRegistration, handler *Handler, repo *MemoryRepository,
) {
	t.Helper()
	verifyRouteHandler(t, registrations[1].Apis[0], handler.GetExperiences)
	verifyRouteHandler(t, registrations[1].Apis[1], handler.GetExperienceSummary)
	assertJSONData(t, registrations[1].Apis[0].Handler(nil), repo.Experience)
	assertJSONData(t, registrations[1].Apis[1].Handler(nil), repo.ExperienceSummary)
}

func verifyRouteHandler(t *testing.T, api *rest.ExportableAPI, handler func(rest.Context) rest.Response) {
	t.Helper()
	if reflect.ValueOf(api.Handler).Pointer() != reflect.ValueOf(handler).Pointer() {
		t.Fatalf("unexpected handler registered for path %q", api.Path)
	}
}
