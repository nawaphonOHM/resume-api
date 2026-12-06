// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"errors"
	"testing"
)

func TestHandler_RedactsMongoConnectionStringInLogs(t *testing.T) {
	err := errors.New("dial failed: mongodb://user:secret@mongo.example/resume?authSource=admin")
	h, logs := newHandlerWithCapturedLogs(&MemoryRepository{Err: err})
	h.GetDetails(nil)
	assertLogValue(t, "sanitized diagnostic", handlerLogError(t, *logs), "dial failed: mongodb://[REDACTED]")
}
