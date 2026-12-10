// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestService_GetPersonalSummary(t *testing.T) {
	expected := []*PersonalSummaryItem{
		{Title: "Introduction", Detail: "First detail", OrderNumber: 1},
		{Title: "Experience", Detail: "Second detail", OrderNumber: 2},
	}
	repo := &MemoryRepository{PersonalSummary: expected}
	svc := NewService(repo)

	got, err := svc.GetPersonalSummary(context.Background())
	assertNoError(t, err)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected personal summary %#v, got %#v", expected, got)
	}
}

func TestService_GetPersonalSummaryEmpty(t *testing.T) {
	repo := &MemoryRepository{PersonalSummary: make([]*PersonalSummaryItem, 0)}
	got, err := NewService(repo).GetPersonalSummary(context.Background())
	assertNoError(t, err)
	if got == nil || len(got) != 0 {
		t.Fatalf("expected an empty non-nil personal summary, got %#v", got)
	}
}

func TestService_GetPersonalSummaryNotFound(t *testing.T) {
	_, err := NewService(NewMemoryRepository()).GetPersonalSummary(context.Background())
	assertNotFound(t, err)
}

func TestService_GetPersonalSummaryError(t *testing.T) {
	expectedError := errors.New("personal summary query failed")
	repo := &MemoryRepository{Err: expectedError}
	_, err := NewService(repo).GetPersonalSummary(context.Background())
	if !errors.Is(err, expectedError) {
		t.Fatalf("expected error %v, got %v", expectedError, err)
	}
}
