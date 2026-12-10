//go:build realmongo

// Package resume defines data access integration tests for MongoDB.
package resume

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"
)

const latestPersonalSummaryFixtureVersion = 3

func TestQueryLatestPersonalSummary_Integration_UsesHighestVersion(t *testing.T) {
	repo := connectURIRepository(t)
	collectionName := createPersonalSummaryFixture(t, repo)
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()

	got, err := queryLatest[[]*PersonalSummaryItem](ctx, repo.client, collectionName)
	if err != nil {
		t.Fatalf("failed to query latest personal summary fixture: %v", err)
	}
	expected := []*PersonalSummaryItem{{Title: "Latest", Detail: "Newest document", OrderNumber: 2}}
	if !reflect.DeepEqual(*got, expected) {
		t.Fatalf("expected latest personal summary %#v, got %#v", expected, *got)
	}
}

func createPersonalSummaryFixture(t *testing.T, repo *MongoRepository) string {
	t.Helper()
	collectionName := fmt.Sprintf("personal_summary_fixture_%d", time.Now().UnixNano())
	if repo.client.Collection(collectionName) == nil {
		t.Fatal("expected MongoDB collection")
	}
	t.Cleanup(func() {
		cleanupPersonalSummaryFixture(t, repo, collectionName)
	})
	insertPersonalSummaryFixture(t, repo, collectionName)
	return collectionName
}

func cleanupPersonalSummaryFixture(t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	if err := repo.client.Collection(collectionName).Drop(ctx); err != nil {
		t.Errorf("failed to drop personal summary fixture collection: %v", err)
	}
}

func insertPersonalSummaryFixture(t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	documents := []any{
		Document[[]*PersonalSummaryItem]{
			Value: []*PersonalSummaryItem{{
				Title: "Old", Detail: "Older document", OrderNumber: 1,
			}},
			Version: 1,
		},
		Document[[]*PersonalSummaryItem]{
			Value: []*PersonalSummaryItem{{
				Title: "Latest", Detail: "Newest document", OrderNumber: 2,
			}},
			Version: latestPersonalSummaryFixtureVersion,
		},
		Document[[]*PersonalSummaryItem]{
			Value: []*PersonalSummaryItem{{
				Title: "Middle", Detail: "Middle document", OrderNumber: 1,
			}},
			Version: 2,
		},
	}
	_, err := repo.client.Collection(collectionName).InsertMany(ctx, documents)
	if err != nil {
		t.Fatalf("failed to insert personal summary fixture documents: %v", err)
	}
}
