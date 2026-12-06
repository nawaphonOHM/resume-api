// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"testing"
)

func TestDecodeCursor_CloseFailurePreservesSuccessAndRedactsConnectionString(t *testing.T) {
	cur := &mockCursor{
		next:     true,
		closeErr: errors.New("close failed: mongodb://user:secret@mongo.example/resume?authSource=admin"),
	}
	logs := new([]capturedHandlerLog)
	val, err := decodeCursor[string](context.Background(), cur, namesCollectionName, handlerLogCapture("", logs))
	assertNoError(t, err)
	assertName(t, val)
	assertCursorClosed(t, cur)
	assertCursorCloseLog(t, *logs, namesCollectionName, "close failed: mongodb://[REDACTED]")
}

func TestDecodeCursor_CloseFailureDoesNotMaskIterationError(t *testing.T) {
	iterationErr := errors.New("cursor iteration failure")
	closeErr := errors.New("cursor close failure")
	cur := &mockCursor{err: iterationErr, closeErr: closeErr}
	logs := new([]capturedHandlerLog)
	_, err := decodeCursor[string](context.Background(), cur, "details", handlerLogCapture("", logs))
	assertPrimaryCursorError(t, err, iterationErr, closeErr)
	assertCursorCloseLog(t, *logs, "details", closeErr.Error())
}

func assertCursorClosed(t *testing.T, cur *mockCursor) {
	t.Helper()
	if !cur.closed {
		t.Fatal("expected cursor to be closed")
	}
}

func assertPrimaryCursorError(t *testing.T, got, primary, closeErr error) {
	t.Helper()
	if !errors.Is(got, primary) {
		t.Fatalf("expected primary error to remain discoverable, got: %v", got)
	}
	if errors.Is(got, closeErr) {
		t.Fatalf("close error replaced the primary iteration error: %v", got)
	}
}

func assertCursorCloseLog(t *testing.T, logs []capturedHandlerLog, collection, diagnostic string) {
	t.Helper()
	log := assertSingleHandlerLog(t, logs)
	assertLogValue(t, "close log message", log.message, "MongoDB cursor close failed")
	assertLogValue(t, "close operation", log.attrs["operation"], "close_cursor")
	assertLogValue(t, "close collection", log.attrs["collection"], collection)
	assertLogValue(t, "close diagnostic", log.attrs[handlerErrorAttribute], diagnostic)
}
