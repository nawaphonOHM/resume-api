//go:build realmongo

package resume

import (
	"context"
	"testing"
)

func verifySkillsFixtureVersion(ctx context.Context, t *testing.T, fixture skillsFixtureExpectation) {
	t.Helper()
	if fixture.version == skillsFixtureVersionTwo || fixture.version == skillsFixtureVersionThree {
		verifySkillItemFixtureVersion(ctx, t, fixture)
		return
	}
	verifyV1SkillsFixtureVersion(ctx, t, fixture)
}

func verifySkillItemFixtureVersion(ctx context.Context, t *testing.T, fixture skillsFixtureExpectation) {
	t.Helper()
	got, err := queryByVersion[[]SkillItem](ctx, fixture.repo.client, fixture.collectionName, fixture.version)
	assertNoError(t, err)
	if len(*got) != 1 {
		t.Fatalf("version %d returned %v, expected one skill", fixture.version, *got)
	}
	assertSkillItemFixture(t, fixture, (*got)[0])
}

func assertSkillItemFixture(t *testing.T, fixture skillsFixtureExpectation, got SkillItem) {
	t.Helper()
	if got.URL != fixture.expected || got.Name != fixture.expectedName {
		t.Fatalf(
			"version %d returned %v, expected URL %q and name %q",
			fixture.version, got, fixture.expected, fixture.expectedName,
		)
	}
}

func verifyV1SkillsFixtureVersion(ctx context.Context, t *testing.T, fixture skillsFixtureExpectation) {
	t.Helper()
	got, err := queryByVersion[[]string](ctx, fixture.repo.client, fixture.collectionName, fixture.version)
	assertNoError(t, err)
	if len(*got) != 1 {
		t.Fatalf("version %d returned %v, expected one skill", fixture.version, *got)
	}
	if (*got)[0] != fixture.expected {
		t.Fatalf("version %d returned %v, expected %q", fixture.version, *got, fixture.expected)
	}
}
