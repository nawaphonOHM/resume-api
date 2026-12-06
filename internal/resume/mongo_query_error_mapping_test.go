// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func TestWrappedQueryErrorsKeepHTTPResponseMapping(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		cur := &mockCursor{}
		logError := handlerLogCapture("", new([]capturedHandlerLog))
		_, err := decodeCursor[string](context.Background(), cur, namesCollectionName, logError)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected wrapped ErrNotFound, got: %v", err)
		}
		h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
		response := h.mapError(nil, "get_names", err)
		assertStatus(t, response, http.StatusNotFound)
		assertResponseEqual(t, response, rest.NotFound("NOT_FOUND", "resource not found"))
		assertHandlerLog(t, *logs, expectedHandlerLog{
			level: "warn", operation: "get_names", status: http.StatusNotFound, diagnostic: err.Error(),
		})
	})

	t.Run("aggregate failure", func(t *testing.T) {
		_, err := queryLatest[string](context.Background(), nil, "details")
		if !errors.Is(err, mongodb.ErrNilClient) {
			t.Fatalf("expected wrapped ErrNilClient, got: %v", err)
		}
		h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
		response := h.mapError(nil, "get_details", err)
		assertStatus(t, response, http.StatusInternalServerError)
		want := rest.InternalServerError("INTERNAL_SERVER_ERROR", "internal server error")
		assertResponseEqual(t, response, want)
		assertHandlerLog(t, *logs, expectedHandlerLog{
			level: "error", operation: "get_details", status: http.StatusInternalServerError, diagnostic: err.Error(),
		})
	})
}
