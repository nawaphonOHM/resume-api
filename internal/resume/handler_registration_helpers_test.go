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

func verifyRegistrationVersion(t *testing.T, registration *rest.RRestAPIRegistration, expected int) {
	t.Helper()
	if int(registration.Version) != expected {
		t.Fatalf("expected route version %d, got %d", expected, registration.Version)
	}
}

func verifyRegistrationRouteCount(t *testing.T, registration *rest.RRestAPIRegistration, count int) {
	t.Helper()
	if len(registration.Apis) != count {
		t.Fatalf("expected %d routes, got %d", count, len(registration.Apis))
	}
}

func assertUniqueRegistrationPathCount(t *testing.T, count int) {
	t.Helper()
	if count != expectedTotalRoutes {
		t.Fatalf("expected %d unique route paths, got %d", expectedTotalRoutes, count)
	}
}

func verifySummaryRouteHandlers(t *testing.T, registrations []*rest.RRestAPIRegistration, handler *Handler) {
	t.Helper()
	verifyRouteHandler(
		t, findRouteAPI(registrations, versionedRoute{version: 1, path: "/summaries"}), handler.GetSummaries,
	)
	verifyRouteHandler(
		t, findRouteAPI(registrations, versionedRoute{version: 2, path: "/summaries"}), handler.GetPersonalSummary,
	)
}

func verifySkillsRouteHandlers(t *testing.T, registrations []*rest.RRestAPIRegistration, handler *Handler) {
	t.Helper()
	verifyRouteHandler(
		t, findRouteAPI(registrations, versionedRoute{version: 1, path: "/skills"}), handler.GetSkills,
	)
	verifyRouteHandler(
		t, findRouteAPI(registrations, versionedRoute{version: 2, path: "/skills"}), handler.GetSkillsV2,
	)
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
