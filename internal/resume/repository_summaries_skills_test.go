// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMongoRepository_NilClient_SummariesAndSkills(t *testing.T) {
	ctx := context.Background()
	r := NewMongoRepository(nil)
	_, err := r.GetLatestSummaries(ctx)
	assertNilClient(t, err)
	_, err = r.GetSkillsByVersion(ctx, 1)
	assertNilClient(t, err)
	_, err = r.GetSkillsByVersion(ctx, 2)
	assertNilClient(t, err)
}

func TestMemoryRepository_Summaries_Positive(t *testing.T) {
	expected := []string{"Summary point 1", "Summary point 2"}
	repo := &MemoryRepository{Summaries: expected}
	res, err := repo.GetLatestSummaries(context.Background())
	assertNoError(t, err)
	if len(res) != len(expected) || res[0] != expected[0] {
		t.Fatalf("unexpected summaries: %v", res)
	}
}

func TestMemoryRepository_SkillsByVersion_Positive(t *testing.T) {
	v1 := []string{"Go", "MongoDB"}
	v2 := []string{"Rust", "PostgreSQL"}
	repo := &MemoryRepository{Skills: v1, SkillsV2: v2}
	verifyMemorySkillsVersion(t, repo, 1, v1)
	verifyMemorySkillsVersion(t, repo, 2, v2)
}

func verifyMemorySkillsVersion(t *testing.T, repo *MemoryRepository, version int32, expected []string) {
	t.Helper()
	res, err := repo.GetSkillsByVersion(context.Background(), version)
	assertNoError(t, err)
	if len(res) != len(expected) || res[0] != expected[0] {
		t.Fatalf("unexpected skills for version %d: %v", version, res)
	}
}

func TestMemoryRepository_SummariesSkills_NotFound(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	_, err := repo.GetLatestSummaries(ctx)
	assertNotFound(t, err)
	_, err = repo.GetSkillsByVersion(ctx, 1)
	assertNotFound(t, err)
	_, err = repo.GetSkillsByVersion(ctx, 2)
	assertNotFound(t, err)
	_, err = (&MemoryRepository{Skills: make([]string, 0), SkillsV2: make([]string, 0)}).GetSkillsByVersion(ctx, 1)
	assertNoError(t, err)
}

func TestMemoryRepository_SummariesSkills_Errors(t *testing.T) {
	customErr := errors.New("custom error")
	repo := &MemoryRepository{Err: customErr}
	ctx := context.Background()
	_, err := repo.GetLatestSummaries(ctx)
	if !errors.Is(err, customErr) {
		t.Fatalf("expected customErr, got %v", err)
	}
}

func TestMemoryRepository_SkillsByVersion_Errors(t *testing.T) {
	customErr := errors.New("custom error")
	repo := &MemoryRepository{Err: customErr}
	verifyMemorySkillsError(t, repo, 1, customErr)
	verifyMemorySkillsError(t, repo, 2, customErr)
}

func verifyMemorySkillsError(t *testing.T, repo *MemoryRepository, version int32, expected error) {
	t.Helper()
	_, err := repo.GetSkillsByVersion(context.Background(), version)
	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

func assertSummariesSkillsContext(t *testing.T, ctx context.Context, target error) {
	t.Helper()
	repo := NewMemoryRepository()
	_, err := repo.GetLatestSummaries(ctx)
	assertExpectedError(t, err, target)
	_, err = repo.GetSkillsByVersion(ctx, 1)
	assertExpectedError(t, err, target)
	_, err = repo.GetSkillsByVersion(ctx, 2)
	assertExpectedError(t, err, target)
}

func TestMemoryRepository_SummariesSkills_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assertSummariesSkillsContext(t, ctx, context.Canceled)
}

func TestMemoryRepository_SummariesSkills_DeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	assertSummariesSkillsContext(t, ctx, context.DeadlineExceeded)
}
