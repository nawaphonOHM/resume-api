//go:build realmongo

package resume

import (
	"context"
	"testing"
)

func verifySkillsFixtureVersion(ctx context.Context, t *testing.T, fixture skillsFixtureExpectation) {
	t.Helper()
	if fixture.version == skillsFixtureVersionTwo {
		verifyV2SkillsFixtureVersion(ctx, t, fixture)
		return
	}
	verifyV1SkillsFixtureVersion(ctx, t, fixture)
}

func verifyV2SkillsFixtureVersion(ctx context.Context, t *testing.T, fixture skillsFixtureExpectation) {
	t.Helper()
	got, err := queryByVersion[[]SkillItem](ctx, fixture.repo.client, fixture.collectionName, fixture.version)
	assertNoError(t, err)
	if len(*got) != 1 || (*got)[0].URL != fixture.expected {
		t.Fatalf("version %d returned %v, expected URL %q", fixture.version, *got, fixture.expected)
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
