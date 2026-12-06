// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type capturedHandlerLog struct {
	level   string
	ctx     context.Context
	message string
	attrs   map[string]any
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
	capture := func(level string) handlerLogFunc {
		return func(ctx context.Context, message string, args ...any) {
			attrs := make(map[string]any, len(args)/2)
			for i := 0; i+1 < len(args); i += 2 {
				key, ok := args[i].(string)
				if ok {
					attrs[key] = args[i+1]
				}
			}
			*logs = append(*logs, capturedHandlerLog{level: level, ctx: ctx, message: message, attrs: attrs})
		}
	}
	h.warnContext = capture("warn")
	h.errorContext = capture("error")
	return h, logs
}

func assertResponseEqual(t *testing.T, got, want rest.Response) {
	t.Helper()
	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("failed to marshal expected response: %v", err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("response changed: got %s, want %s", gotJSON, wantJSON)
	}
}

func assertHandlerLog(t *testing.T, logs []capturedHandlerLog, level, operation string, status int, diagnostic string) {
	t.Helper()
	if len(logs) != 1 {
		t.Fatalf("expected one log record, got %d", len(logs))
	}
	log := logs[0]
	if log.level != level {
		t.Errorf("expected %s severity, got %s", level, log.level)
	}
	if log.ctx == nil {
		t.Error("expected non-nil logging context")
	}
	if log.message != "resume request failed" {
		t.Errorf("unexpected log message: %q", log.message)
	}
	if got := log.attrs["operation"]; got != operation {
		t.Errorf("expected operation %q, got %v", operation, got)
	}
	if got := log.attrs["status"]; got != status {
		t.Errorf("expected status %d, got %v", status, got)
	}
	if got := log.attrs["error"]; got != diagnostic {
		t.Errorf("expected diagnostic %q, got %v", diagnostic, got)
	}
}

func TestHandler_LogsErrorsForAllOperations(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		call      func(*Handler, rest.Context) rest.Response
	}{
		{name: "details", operation: "get_details", call: (*Handler).GetDetails},
		{name: "educations", operation: "get_educations", call: (*Handler).GetEducations},
		{name: "experiences", operation: "get_experiences", call: (*Handler).GetExperiences},
		{name: "links", operation: "get_links", call: (*Handler).GetLinks},
		{name: "names", operation: "get_names", call: (*Handler).GetNames},
		{name: "titles", operation: "get_titles", call: (*Handler).GetTitles},
		{name: "skills", operation: "get_skills", call: (*Handler).GetSkills},
		{name: "summaries", operation: "get_summaries", call: (*Handler).GetSummaries},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Run("not found", func(t *testing.T) {
				h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
				response := tt.call(h, nil)
				assertStatus(t, response, http.StatusNotFound)
				assertResponseEqual(t, response, rest.NotFound("NOT_FOUND", "resource not found"))
				assertHandlerLog(t, *logs, "warn", tt.operation, http.StatusNotFound, ErrNotFound.Error())
			})

			t.Run("internal error", func(t *testing.T) {
				const diagnostic = "database unavailable"
				h, logs := newHandlerWithCapturedLogs(&MemoryRepository{Err: errors.New(diagnostic)})
				response := tt.call(h, nil)
				assertStatus(t, response, http.StatusInternalServerError)
				assertResponseEqual(t, response, rest.InternalServerError("INTERNAL_SERVER_ERROR", "internal server error"))
				assertHandlerLog(t, *logs, "error", tt.operation, http.StatusInternalServerError, diagnostic)
			})

			t.Run("success", func(t *testing.T) {
				repo := &MemoryRepository{
					Details:    &Details{},
					Education:  &Education{},
					Experience: []*ExperienceItem{},
					Links:      []*LinkItem{},
					Name:       "name",
					Titles:     "title",
					Skills:     []string{"Go"},
					Summaries:  []string{"summary"},
				}
				h, logs := newHandlerWithCapturedLogs(repo)
				response := tt.call(h, nil)
				assertStatus(t, response, http.StatusOK)
				if len(*logs) != 0 {
					t.Errorf("expected no error logs for success, got %d", len(*logs))
				}
			})
		})
	}
}

func TestHandler_UsesRequestContextForLogs(t *testing.T) {
	type contextKey struct{}
	requestCtx := context.WithValue(context.Background(), contextKey{}, "request")
	h, logs := newHandlerWithCapturedLogs(&MemoryRepository{})
	h.GetDetails(handlerRequestContext{ctx: requestCtx})
	if len(*logs) != 1 {
		t.Fatalf("expected one log record, got %d", len(*logs))
	}
	if got := (*logs)[0].ctx.Value(contextKey{}); got != "request" {
		t.Fatalf("expected request context value, got %v", got)
	}
}

func TestHandler_RedactsMongoConnectionStringInLogs(t *testing.T) {
	err := errors.New("dial failed: mongodb://user:secret@mongo.example/resume?authSource=admin")
	h, logs := newHandlerWithCapturedLogs(&MemoryRepository{Err: err})
	h.GetDetails(nil)
	if len(*logs) != 1 {
		t.Fatalf("expected one log record, got %d", len(*logs))
	}
	got, ok := (*logs)[0].attrs["error"].(string)
	if !ok {
		t.Fatalf("expected error diagnostic string, got %T", (*logs)[0].attrs["error"])
	}
	if strings.Contains(got, "secret") || strings.Contains(got, "mongo.example") {
		t.Fatalf("MongoDB connection details were not redacted: %q", got)
	}
	if got != "dial failed: mongodb://[REDACTED]" {
		t.Fatalf("unexpected sanitized diagnostic: %q", got)
	}
}
