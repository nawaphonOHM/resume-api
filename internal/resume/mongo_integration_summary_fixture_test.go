//go:build realmongo

// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"fmt"
	"testing"
	"time"
)

const (
	mongoIntegrationTimeout               = 10 * time.Second
	latestExperienceSummaryFixtureVersion = 3
)

func TestQueryLatestExperienceSummary_Integration_UsesHighestVersion(t *testing.T) {
	repo := connectURIRepository(t)
	collectionName := createExperienceSummaryFixture(t, repo)
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	got, err := queryLatest[string](ctx, repo.client, collectionName)
	if err != nil {
		t.Fatalf("failed to query latest summary fixture: %v", err)
	}
	if *got != "latest summary" {
		t.Fatalf("expected latest summary, got %q", *got)
	}
}

func createExperienceSummaryFixture(t *testing.T, repo *MongoRepository) string {
	t.Helper()
	collectionName := fmt.Sprintf("experience_summary_fixture_%d", time.Now().UnixNano())
	if repo.client.Collection(collectionName) == nil {
		t.Fatal("expected MongoDB collection")
	}
	t.Cleanup(func() {
		dropExperienceSummaryFixture(t, repo, collectionName)
	})
	insertExperienceSummaryFixture(t, repo, collectionName)
	return collectionName
}

func insertExperienceSummaryFixture(t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	_, err := repo.client.Collection(collectionName).InsertMany(ctx, []any{
		Document[string]{Value: "old summary", Version: 1},
		Document[string]{Value: "latest summary", Version: latestExperienceSummaryFixtureVersion},
		Document[string]{Value: "middle summary", Version: 2},
	})
	if err != nil {
		t.Fatalf("failed to insert fixture documents: %v", err)
	}
}

func dropExperienceSummaryFixture(t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	if err := repo.client.Collection(collectionName).Drop(ctx); err != nil {
		t.Errorf("failed to drop fixture collection: %v", err)
	}
}
