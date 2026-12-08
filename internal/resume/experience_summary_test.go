package resume

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type experienceSummaryRepositoryStub struct {
	Repository
	err   error
	value string
}

func (r experienceSummaryRepositoryStub) GetLatestExperienceSummary(context.Context) (string, error) {
	return r.value, r.err
}

func TestMongoRepository_GetLatestExperienceSummary_NilClient(t *testing.T) {
	_, err := NewMongoRepository(nil).GetLatestExperienceSummary(context.Background())
	if !errors.Is(err, mongodb.ErrNilClient) {
		t.Fatalf("expected ErrNilClient, got: %v", err)
	}
}

func TestMemoryRepository_GetLatestExperienceSummary(t *testing.T) {
	t.Run("value", func(t *testing.T) {
		const expected = "Experienced backend engineer"
		repo := &MemoryRepository{ExperienceSummary: expected}
		got, err := repo.GetLatestExperienceSummary(context.Background())
		assertNoError(t, err)
		if got != expected {
			t.Fatalf("expected %q, got %q", expected, got)
		}
	})

	t.Run("missing or empty", func(t *testing.T) {
		for _, repo := range []*MemoryRepository{NewMemoryRepository(), {ExperienceSummary: ""}} {
			_, err := repo.GetLatestExperienceSummary(context.Background())
			assertNotFound(t, err)
		}
	})

	t.Run("error", func(t *testing.T) {
		wantErr := errors.New("repository failure")
		_, err := (&MemoryRepository{Err: wantErr}).GetLatestExperienceSummary(context.Background())
		assertExpectedError(t, err, wantErr)
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := (&MemoryRepository{ExperienceSummary: "summary"}).GetLatestExperienceSummary(ctx)
		assertExpectedError(t, err, context.Canceled)
	})
}

func TestService_GetExperienceSummary(t *testing.T) {
	t.Run("value", func(t *testing.T) {
		const expected = "Experienced backend engineer"
		service := NewService(&MemoryRepository{ExperienceSummary: expected})
		got, err := service.GetExperienceSummary(context.Background())
		assertNoError(t, err)
		if got != expected {
			t.Fatalf("expected %q, got %q", expected, got)
		}
	})

	t.Run("empty value", func(t *testing.T) {
		_, err := NewService(experienceSummaryRepositoryStub{}).GetExperienceSummary(context.Background())
		assertNotFound(t, err)
	})

	t.Run("missing value", func(t *testing.T) {
		_, err := NewService(NewMemoryRepository()).GetExperienceSummary(context.Background())
		assertNotFound(t, err)
	})

	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("repository failure")
		_, err := NewService(experienceSummaryRepositoryStub{err: wantErr}).GetExperienceSummary(context.Background())
		assertExpectedError(t, err, wantErr)
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := NewService(&MemoryRepository{ExperienceSummary: "summary"}).GetExperienceSummary(ctx)
		assertExpectedError(t, err, context.Canceled)
	})
}
