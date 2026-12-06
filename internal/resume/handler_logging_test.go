// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"errors"
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func TestHandler_LogsNotFoundForAllOperations(t *testing.T) {
	for _, operation := range handlerOperations() {
		t.Run(operation.name, func(t *testing.T) {
			h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
			response := operation.call(h, nil)
			assertStatus(t, response, http.StatusNotFound)
			assertResponseEqual(t, response, rest.NotFound("NOT_FOUND", "resource not found"))
			assertHandlerLog(t, *logs, expectedHandlerLog{
				level: "warn", operation: operation.name, status: http.StatusNotFound,
				diagnostic: ErrNotFound.Error(),
			})
		})
	}
}

func TestHandler_LogsInternalErrorsForAllOperations(t *testing.T) {
	const diagnostic = "database unavailable"
	for _, operation := range handlerOperations() {
		t.Run(operation.name, func(t *testing.T) {
			h, logs := newHandlerWithCapturedLogs(&MemoryRepository{Err: errors.New(diagnostic)})
			response := operation.call(h, nil)
			assertStatus(t, response, http.StatusInternalServerError)
			want := rest.InternalServerError("INTERNAL_SERVER_ERROR", "internal server error")
			assertResponseEqual(t, response, want)
			assertHandlerLog(t, *logs, expectedHandlerLog{
				level: "error", operation: operation.name, status: http.StatusInternalServerError,
				diagnostic: diagnostic,
			})
		})
	}
}

func TestHandler_DoesNotLogErrorsForSuccessfulOperations(t *testing.T) {
	for _, operation := range handlerOperations() {
		t.Run(operation.name, func(t *testing.T) {
			h, logs := newHandlerWithCapturedLogs(successfulMemoryRepository())
			response := operation.call(h, nil)
			assertStatus(t, response, http.StatusOK)
			assertLogValue(t, "log count", len(*logs), 0)
		})
	}
}
