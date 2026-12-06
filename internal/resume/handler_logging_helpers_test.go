// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

const handlerErrorAttribute = "error"

type capturedHandlerLog struct {
	ctx     context.Context
	attrs   map[string]any
	level   string
	message string
}

type handlerContextBase interface {
	rest.Context
}

type handlerRequestContext struct {
	handlerContextBase
	ctx context.Context
}

func (c handlerRequestContext) Context() context.Context {
	return c.ctx
}

func newHandlerWithCapturedLogs(repo *MemoryRepository) (*Handler, *[]capturedHandlerLog) {
	h := NewHandler(NewService(repo))
	logs := new([]capturedHandlerLog)
	h.warnContext = handlerLogCapture("warn", logs)
	h.errorContext = handlerLogCapture("error", logs)
	return h, logs
}

func handlerLogCapture(level string, logs *[]capturedHandlerLog) handlerLogFunc {
	return func(ctx context.Context, message string, args ...any) {
		*logs = append(*logs, capturedHandlerLog{
			ctx:     ctx,
			attrs:   handlerLogAttributes(args),
			level:   level,
			message: message,
		})
	}
}

func handlerLogAttributes(args []any) map[string]any {
	attrs := make(map[string]any, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		key, ok := args[i].(string)
		if ok {
			attrs[key] = args[i+1]
		}
	}
	return attrs
}
