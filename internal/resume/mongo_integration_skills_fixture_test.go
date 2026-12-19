//go:build realmongo

package resume

import (
	"context"
	"fmt"
	"testing"
	"time"
)

const (
	skillsFixtureVersionOne     int32 = 1
	skillsFixtureVersionTwo     int32 = 2
	skillsFixtureVersionThree   int32 = 3
	skillsFixtureMissingVersion int32 = 4
)

type skillsFixtureExpectation struct {
	repo           *MongoRepository
	collectionName string
	expected       string
	expectedName   string
	version        int32
}

func TestQuerySkillsByVersion_Integration_SelectsExactVersion(t *testing.T) {
	repo := connectURIRepository(t)
	collectionName := createSkillsFixture(t, repo)
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	verifySkillsFixtureVersions(ctx, t, repo, collectionName)
	verifyMissingSkillsFixtureVersion(ctx, t, repo, collectionName)
}

func verifySkillsFixtureVersions(ctx context.Context, t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	for version, expected := range map[int32]struct{ url, name string }{
		skillsFixtureVersionOne:   {url: "v1 skill"},
		skillsFixtureVersionTwo:   {url: "v2 skill.svg"},
		skillsFixtureVersionThree: {url: "v3 skill.svg", name: "v3 skill"},
	} {
		verifySkillsFixtureVersion(ctx, t, skillsFixtureExpectation{
			repo: repo, collectionName: collectionName, version: version,
			expected: expected.url, expectedName: expected.name,
		})
	}
}

func verifyMissingSkillsFixtureVersion(
	ctx context.Context, t *testing.T, repo *MongoRepository, collectionName string,
) {
	t.Helper()
	_, err := queryByVersion[[]string](ctx, repo.client, collectionName, skillsFixtureMissingVersion)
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
	insertSkillsFixtureDocuments(ctx, t, repo, collectionName)
	return collectionName
}

func insertSkillsFixtureDocuments(ctx context.Context, t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	_, err := repo.client.Collection(collectionName).InsertMany(ctx, []any{
		Document[[]string]{Value: []string{"v1 skill"}, Version: skillsFixtureVersionOne},
		Document[[]SkillItem]{Value: []SkillItem{{URL: "v2 skill.svg"}}, Version: skillsFixtureVersionTwo},
		Document[[]SkillItem]{
			Value:   []SkillItem{{URL: "v3 skill.svg", Name: "v3 skill"}},
			Version: skillsFixtureVersionThree,
		},
	})
	if err != nil {
		t.Fatalf("failed to insert skills fixture documents: %v", err)
	}
}

func dropSkillsFixture(t *testing.T, repo *MongoRepository, collectionName string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), mongoIntegrationTimeout)
	defer cancel()
	if err := repo.client.Collection(collectionName).Drop(ctx); err != nil {
		t.Errorf("failed to drop skills fixture collection: %v", err)
	}
}
