// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"testing"
)

func TestHandler_UsesRequestContextForLogs(t *testing.T) {
	type contextKey struct{}
	requestCtx := context.WithValue(context.Background(), contextKey{}, "request")
	h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
	h.GetDetails(handlerRequestContext{ctx: requestCtx})
	log := assertSingleHandlerLog(t, *logs)
	assertLogValue(t, "request context", log.ctx.Value(contextKey{}), "request")
}
