// Package main provides unit tests for application initialization and blueprint configuration.
package main

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

const (
	expectedTotalRoutes       = 10
	expectedGeneralRouteCount = 8
	expectedExperienceRoutes  = 2
)

func assertBlueprintApis(t *testing.T, bp *rest.BluePrint, expected []*rest.RRestAPIRegistration) {
	t.Helper()
	assertRegistrationPointers(t, bp.Apis(), expected)
}

func assertRegistrationPointers(t *testing.T, apis, expected []*rest.RRestAPIRegistration) {
	t.Helper()
	if len(apis) != len(expected) {
		t.Fatalf("expected %d api registrations, got %d", len(expected), len(apis))
	}
	for i, api := range apis {
		assertRegistrationPointer(t, i, api, expected[i])
	}
}

func assertRegistrationPointer(t *testing.T, index int, actual, expected *rest.RRestAPIRegistration) {
	t.Helper()
	if actual != expected {
		t.Fatalf("unexpected api registration at index %d: %v", index, actual)
	}
}

func TestBuildBlueprint(t *testing.T) {
	routes := []*rest.RRestAPIRegistration{{}, {}}
	bp := buildBlueprint(routes)
	if bp == nil {
		t.Fatal("expected non-nil blueprint")
	}
	assertBlueprintApis(t, bp, routes)
}

func TestInitRoutes(t *testing.T) {
	routes := initRoutes(nil)
	assertRouteGroupCount(t, routes)
	assertRouteGroup(t, routes[0], "", expectedGeneralRouteCount)
	assertRouteGroup(t, routes[1], "/experiences", expectedExperienceRoutes)
	assertTotalRouteCount(t, routes)
	assertBlueprintApis(t, buildBlueprint(routes), routes)
}

func assertRouteGroupCount(t *testing.T, routes []*rest.RRestAPIRegistration) {
	t.Helper()
	if len(routes) != 2 {
		t.Fatalf("expected 2 route registrations, got %d", len(routes))
	}
}

func assertRouteGroup(t *testing.T, route *rest.RRestAPIRegistration, prefix string, count int) {
	t.Helper()
	if !hasExpectedRouteIdentity(route, prefix) {
		t.Fatalf("unexpected route registration: %+v", route)
	}
	if len(route.Apis) != count {
		t.Fatalf("unexpected route registration: %+v", route)
	}
}

func hasExpectedRouteIdentity(route *rest.RRestAPIRegistration, prefix string) bool {
	return route.Version == 1 && string(route.Prefix) == prefix
}

func assertTotalRouteCount(t *testing.T, routes []*rest.RRestAPIRegistration) {
	t.Helper()
	total := 0
	for _, route := range routes {
		total += len(route.Apis)
	}
	if total != expectedTotalRoutes {
		t.Fatalf("expected %d routes, got %d", expectedTotalRoutes, total)
	}
}
