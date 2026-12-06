// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

const namesCollectionName = "names"

func assertName(t *testing.T, val *string) {
	t.Helper()
	if val == nil {
		t.Fatal("expected non-nil val")
	}
	if *val != "test-name" {
		t.Fatalf("unexpected val: %s", *val)
	}
}

func assertStrings(t *testing.T, val *[]string) {
	t.Helper()
	if val == nil {
		t.Fatal("expected non-nil val")
	}
	if !reflect.DeepEqual(*val, []string{"Item 1", "Item 2"}) {
		t.Fatalf("unexpected val: %v", *val)
	}
}

func TestDecodeCursor_Success(t *testing.T) {
	ctx := context.Background()
	cur := &mockCursor{next: true}
	val, err := decodeCursor[string](ctx, cur, namesCollectionName, func(context.Context, string, ...any) {})
	assertNoError(t, err)
	assertName(t, val)
	if !cur.closed {
		t.Fatal("expected cursor to be closed")
	}
}

func TestDecodeCursor_StringSlice_Success(t *testing.T) {
	ctx := context.Background()
	cur := &mockCursor{next: true}
	val, err := decodeCursor[[]string](ctx, cur, "skills", func(context.Context, string, ...any) {})
	assertNoError(t, err)
	assertStrings(t, val)
	if !cur.closed {
		t.Fatal("expected cursor to be closed")
	}
}

func TestDecodeCursor_NotFound(t *testing.T) {
	ctx := context.Background()
	cur := &mockCursor{next: false}
	_, err := decodeCursor[string](ctx, cur, namesCollectionName, func(context.Context, string, ...any) {})
	assertNotFound(t, err)
}

func TestDecodeCursor_CursorErr(t *testing.T) {
	ctx := context.Background()
	dummyErr := errors.New("cursor failure")
	cur := &mockCursor{next: false, err: dummyErr}
	_, err := decodeCursor[string](ctx, cur, namesCollectionName, func(context.Context, string, ...any) {})
	if !errors.Is(err, dummyErr) {
		t.Fatalf("expected dummyErr, got: %v", err)
	}
	if !strings.Contains(err.Error(), `iterate cursor for collection "names"`) {
		t.Fatalf("expected collection and operation context, got: %v", err)
	}
}

func TestDecodeCursor_DecodeErr(t *testing.T) {
	ctx := context.Background()
	dummyErr := errors.New("decode failure")
	cur := &mockCursor{next: true, decodeErr: dummyErr}
	_, err := decodeCursor[string](ctx, cur, namesCollectionName, func(context.Context, string, ...any) {})
	if !errors.Is(err, dummyErr) {
		t.Fatalf("expected decodeErr, got: %v", err)
	}
	if !strings.Contains(err.Error(), `decode document from collection "names"`) {
		t.Fatalf("expected collection and operation context, got: %v", err)
	}
}

func TestQueryLatest_AggregateErrorContext(t *testing.T) {
	_, err := queryLatest[string](context.Background(), nil, "details")
	if !errors.Is(err, mongodb.ErrNilClient) {
		t.Fatalf("expected ErrNilClient, got: %v", err)
	}
	if !strings.Contains(err.Error(), `aggregate collection "details"`) {
		t.Fatalf("expected aggregate and collection context, got: %v", err)
	}
}
