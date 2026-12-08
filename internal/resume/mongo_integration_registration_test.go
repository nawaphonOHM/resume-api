//go:build realmongo

// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"testing"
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
