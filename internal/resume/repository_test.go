// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type mockCursor struct {
	err       error
	decodeErr error
	closeErr  error
	next      bool
	closed    bool
}

func (m *mockCursor) Next(context.Context) bool { return m.next }
func (m *mockCursor) Err() error                { return m.err }
func (m *mockCursor) Close(context.Context) error {
	m.closed = true
	return m.closeErr
}
func assignMockDoc(v any) {
	switch d := v.(type) {
	case *Document[string]:
		*d = Document[string]{Value: "test-name"}
	case *Document[[]string]:
		*d = Document[[]string]{Value: []string{"Item 1", "Item 2"}}
	}
}

func (m *mockCursor) Decode(v any) error {
	if m.decodeErr != nil {
		return m.decodeErr
	}
	assignMockDoc(v)
	return nil
}

func TestNewRepositories(t *testing.T) {
	if NewMongoRepository(nil) == nil {
		t.Fatal("expected non-nil MongoRepository")
	}
	if NewMemoryRepository() == nil {
		t.Fatal("expected non-nil MemoryRepository")
	}
}

func assertNilClient(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, mongodb.ErrNilClient) {
		t.Fatalf("expected ErrNilClient, got: %v", err)
	}
}

func TestMongoRepository_NilClient(t *testing.T) {
	ctx := context.Background()
	r := NewMongoRepository(nil)
	_, err := r.GetLatestDetails(ctx)
	assertNilClient(t, err)
	_, err = r.GetLatestEducations(ctx)
	assertNilClient(t, err)
	_, err = r.GetLatestExperiences(ctx)
	assertNilClient(t, err)
	_, err = r.GetLatestLinks(ctx)
	assertNilClient(t, err)
}

func TestMongoRepository_NilClientPersonalSummary(t *testing.T) {
	ctx := context.Background()
	r := NewMongoRepository(nil)
	_, err := r.GetLatestPersonalSummary(ctx)
	assertNilClient(t, err)
}

func TestMongoRepository_NilClientMore(t *testing.T) {
	ctx := context.Background()
	r := NewMongoRepository(nil)
	_, err := r.GetLatestNames(ctx)
	assertNilClient(t, err)
	_, err = r.GetLatestTitles(ctx)
	assertNilClient(t, err)
}
