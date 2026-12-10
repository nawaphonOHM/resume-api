// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"reflect"
	"testing"
)

func TestMemoryRepository_PersonalSummary(t *testing.T) {
	expected := []*PersonalSummaryItem{
		{Title: "Introduction", Detail: "First detail", OrderNumber: 1},
		{Title: "Experience", Detail: "Second detail", OrderNumber: 2},
	}
	repo := &MemoryRepository{PersonalSummary: expected}

	got, err := repo.GetLatestPersonalSummary(context.Background())
	assertNoError(t, err)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected personal summary %#v, got %#v", expected, got)
	}
}

func TestMemoryRepository_PersonalSummaryEmpty(t *testing.T) {
	repo := &MemoryRepository{PersonalSummary: make([]*PersonalSummaryItem, 0)}

	got, err := repo.GetLatestPersonalSummary(context.Background())
	assertNoError(t, err)
	if got == nil || len(got) != 0 {
		t.Fatalf("expected an empty non-nil personal summary, got %#v", got)
	}
}

func TestMemoryRepository_PersonalSummaryNotFound(t *testing.T) {
	_, err := NewMemoryRepository().GetLatestPersonalSummary(context.Background())
	assertNotFound(t, err)
}
