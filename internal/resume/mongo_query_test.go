// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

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
	val, err := decodeCursor[string](ctx, cur, "names", func(context.Context, string, ...any) {})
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
	_, err := decodeCursor[string](ctx, cur, "names", func(context.Context, string, ...any) {})
	assertNotFound(t, err)
}

func TestDecodeCursor_CursorErr(t *testing.T) {
	ctx := context.Background()
	dummyErr := errors.New("cursor failure")
	cur := &mockCursor{next: false, err: dummyErr}
	_, err := decodeCursor[string](ctx, cur, "names", func(context.Context, string, ...any) {})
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
	_, err := decodeCursor[string](ctx, cur, "names", func(context.Context, string, ...any) {})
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

func TestWrappedQueryErrorsKeepHTTPResponseMapping(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		cur := &mockCursor{}
		_, err := decodeCursor[string](context.Background(), cur, "names", func(context.Context, string, ...any) {})
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected wrapped ErrNotFound, got: %v", err)
		}
		h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
		response := h.mapError(nil, "get_names", err)
		assertStatus(t, response, http.StatusNotFound)
		assertResponseEqual(t, response, rest.NotFound("NOT_FOUND", "resource not found"))
		assertHandlerLog(t, *logs, "warn", "get_names", http.StatusNotFound, err.Error())
	})

	t.Run("aggregate failure", func(t *testing.T) {
		_, err := queryLatest[string](context.Background(), nil, "details")
		if !errors.Is(err, mongodb.ErrNilClient) {
			t.Fatalf("expected wrapped ErrNilClient, got: %v", err)
		}
		h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
		response := h.mapError(nil, "get_details", err)
		assertStatus(t, response, http.StatusInternalServerError)
		assertResponseEqual(t, response, rest.InternalServerError("INTERNAL_SERVER_ERROR", "internal server error"))
		assertHandlerLog(t, *logs, "error", "get_details", http.StatusInternalServerError, err.Error())
	})
}

func cursorLogCapture() (*[]capturedHandlerLog, handlerLogFunc) {
	logs := new([]capturedHandlerLog)
	return logs, func(ctx context.Context, message string, args ...any) {
		attrs := make(map[string]any, len(args)/2)
		for i := 0; i+1 < len(args); i += 2 {
			key, ok := args[i].(string)
			if ok {
				attrs[key] = args[i+1]
			}
		}
		*logs = append(*logs, capturedHandlerLog{ctx: ctx, message: message, attrs: attrs})
	}
}

func TestDecodeCursor_CloseFailurePreservesSuccessAndRedactsConnectionString(t *testing.T) {
	ctx := context.Background()
	cur := &mockCursor{
		next:     true,
		closeErr: errors.New("close failed: mongodb://user:secret@mongo.example/resume?authSource=admin"),
	}
	logs, logError := cursorLogCapture()
	val, err := decodeCursor[string](ctx, cur, "names", logError)
	assertNoError(t, err)
	assertName(t, val)
	if !cur.closed {
		t.Fatal("expected cursor to be closed")
	}
	if len(*logs) != 1 {
		t.Fatalf("expected one close log, got %d", len(*logs))
	}
	log := (*logs)[0]
	if log.message != "MongoDB cursor close failed" {
		t.Errorf("unexpected close log message: %q", log.message)
	}
	if got := log.attrs["operation"]; got != "close_cursor" {
		t.Errorf("expected close operation, got %v", got)
	}
	if got := log.attrs["collection"]; got != "names" {
		t.Errorf("expected collection names, got %v", got)
	}
	diagnostic, ok := log.attrs["error"].(string)
	if !ok {
		t.Fatalf("expected error diagnostic string, got %T", log.attrs["error"])
	}
	if strings.Contains(diagnostic, "secret") || strings.Contains(diagnostic, "mongo.example") {
		t.Fatalf("MongoDB connection details were not redacted: %q", diagnostic)
	}
}

func TestDecodeCursor_CloseFailureDoesNotMaskIterationError(t *testing.T) {
	iterationErr := errors.New("cursor iteration failure")
	closeErr := errors.New("cursor close failure")
	cur := &mockCursor{err: iterationErr, closeErr: closeErr}
	logs, logError := cursorLogCapture()
	_, err := decodeCursor[string](context.Background(), cur, "details", logError)
	if !errors.Is(err, iterationErr) {
		t.Fatalf("expected iteration error to remain discoverable, got: %v", err)
	}
	if errors.Is(err, closeErr) {
		t.Fatalf("close error replaced the primary iteration error: %v", err)
	}
	if len(*logs) != 1 {
		t.Fatalf("expected one close log, got %d", len(*logs))
	}
	if got := (*logs)[0].attrs["error"]; got != closeErr.Error() {
		t.Fatalf("expected close error to be logged separately, got %v", got)
	}
}
