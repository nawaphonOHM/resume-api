//go:build realmongo

package resume

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestQuerySkillsByVersion_Integration_SelectsExactVersion(t *testing.T) {
	repo := connectURIRepository(t)
	collectionName := createSkillsFixture(t, repo)
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()

	for version, expected := range map[int32]string{
		1: "v1 skill",
		2: "v2 skill",
		3: "v3 skill",
	} {
		got, err := queryByVersion[[]string](ctx, repo.client, collectionName, version)
		if err != nil {
			t.Fatalf("failed to query skills version %d: %v", version, err)
		}
		if len(*got) != 1 || (*got)[0] != expected {
			t.Fatalf("version %d returned %v, expected %q", version, *got, expected)
		}
	}

	_, err := queryByVersion[[]string](ctx, repo.client, collectionName, 4)
	assertNotFound(t, err)
}

func createSkillsFixture(t *testing.T, repo *MongoRepository) string {
	t.Helper()
	collectionName := fmt.Sprintf("skills_fixture_%d", time.Now().UnixNano())
	if repo.client.Collection(collectionName) == nil {
		t.Fatal("expected MongoDB collection")
	}
	t.Cleanup(func() {
		dropSkillsFixture(t, repo, collectionName)
	})
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	_, err := repo.client.Collection(collectionName).InsertMany(ctx, []any{
		Document[[]string]{Value: []string{"v1 skill"}, Version: 1},
		Document[[]string]{Value: []string{"v2 skill"}, Version: 2},
		Document[[]string]{Value: []string{"v3 skill"}, Version: 3},
	})
	if err != nil {
		t.Fatalf("failed to insert skills fixture documents: %v", err)
	}
	return collectionName
}

func dropSkillsFixture(t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	if err := repo.client.Collection(collectionName).Drop(ctx); err != nil {
		t.Errorf("failed to drop skills fixture collection: %v", err)
	}
}
