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
	for version, expected := range map[int32]string{
		skillsFixtureVersionOne:   "v1 skill",
		skillsFixtureVersionTwo:   "v2 skill",
		skillsFixtureVersionThree: "v3 skill",
	} {
		verifySkillsFixtureVersion(ctx, t, skillsFixtureExpectation{
			repo: repo, collectionName: collectionName, version: version, expected: expected,
		})
	}
}

func verifySkillsFixtureVersion(ctx context.Context, t *testing.T, fixture skillsFixtureExpectation) {
	t.Helper()
	if fixture.version == skillsFixtureVersionTwo {
		got, err := queryByVersion[[]SkillItem](ctx, fixture.repo.client, fixture.collectionName, fixture.version)
		assertNoError(t, err)
		if len(*got) != 1 || (*got)[0].URL != fixture.expected {
			t.Fatalf("version %d returned %v, expected URL %q", fixture.version, *got, fixture.expected)
		}
		return
	}
	got, err := queryByVersion[[]string](ctx, fixture.repo.client, fixture.collectionName, fixture.version)
	assertNoError(t, err)
	if len(*got) != 1 {
		t.Fatalf("version %d returned %v, expected one skill", fixture.version, *got)
	}
	if (*got)[0] != fixture.expected {
		t.Fatalf("version %d returned %v, expected %q", fixture.version, *got, fixture.expected)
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
		Document[[]string]{Value: []string{"v3 skill"}, Version: skillsFixtureVersionThree},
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
