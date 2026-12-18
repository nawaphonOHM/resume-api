package resume

import (
	"context"
	"reflect"
	"testing"
)

func assertMemorySkillsV1(t *testing.T, repo *MemoryRepository, expected []string) {
	t.Helper()
	skills, err := repo.GetSkillsV1(context.Background())
	assertNoError(t, err)
	if !reflect.DeepEqual(skills, expected) {
		t.Fatalf("unexpected v1 skills: %v", skills)
	}
}

func assertMemorySkillsV2(t *testing.T, repo *MemoryRepository, expected []SkillItem) {
	t.Helper()
	skills, err := repo.GetSkillsV2(context.Background())
	assertNoError(t, err)
	if !reflect.DeepEqual(skills, expected) {
		t.Fatalf("unexpected v2 skills: %v", skills)
	}
}

func assertMemorySkillsNotFound(ctx context.Context, t *testing.T, repo *MemoryRepository) {
	t.Helper()
	_, err := repo.GetSkillsV1(ctx)
	assertNotFound(t, err)
	_, err = repo.GetSkillsV2(ctx)
	assertNotFound(t, err)
}

func assertMemorySkillsEmpty(t *testing.T) {
	t.Helper()
	_, err := (&MemoryRepository{Skills: make([]string, 0)}).GetSkillsV1(context.Background())
	assertNoError(t, err)
	_, err = (&MemoryRepository{SkillsV2: make([]SkillItem, 0)}).GetSkillsV2(context.Background())
	assertNoError(t, err)
}
