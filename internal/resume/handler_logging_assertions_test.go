// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"encoding/json"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func assertResponseEqual(t *testing.T, got, want rest.Response) {
	t.Helper()
	gotJSON := marshalResponse(t, got)
	wantJSON := marshalResponse(t, want)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("response changed: got %s, want %s", gotJSON, wantJSON)
	}
}

func marshalResponse(t *testing.T, response rest.Response) []byte {
	t.Helper()
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}
	return data
}

type expectedHandlerLog struct {
	level      string
	operation  string
	diagnostic string
	status     int
}

func assertHandlerLog(t *testing.T, logs []capturedHandlerLog, want expectedHandlerLog) {
	t.Helper()
	log := assertSingleHandlerLog(t, logs)
	assertLogValue(t, "level", log.level, want.level)
	assertLogValue(t, "context", log.ctx == nil, false)
	assertLogValue(t, "message", log.message, "resume request failed")
	assertLogValue(t, "operation", log.attrs["operation"], want.operation)
	assertLogValue(t, "status", log.attrs["status"], want.status)
	assertLogValue(t, handlerErrorAttribute, log.attrs[handlerErrorAttribute], want.diagnostic)
}

func assertSingleHandlerLog(t *testing.T, logs []capturedHandlerLog) capturedHandlerLog {
	t.Helper()
	if len(logs) != 1 {
		t.Fatalf("expected one log record, got %d", len(logs))
	}
	return logs[0]
}

func assertLogValue(t *testing.T, field string, got, want any) {
	t.Helper()
	if got != want {
		t.Errorf("unexpected %s: got %v, want %v", field, got, want)
	}
}

func handlerLogError(t *testing.T, logs []capturedHandlerLog) string {
	t.Helper()
	log := assertSingleHandlerLog(t, logs)
	diagnostic, ok := log.attrs[handlerErrorAttribute].(string)
	if !ok {
		t.Fatalf("expected error diagnostic string, got %T", log.attrs[handlerErrorAttribute])
	}
	return diagnostic
}

func successfulMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		Details:           &Details{},
		Education:         &Education{},
		Experience:        make([]*ExperienceItem, 0),
		ExperienceSummary: "experience summary",
		Links:             make([]*LinkItem, 0),
		PersonalSummary:   make([]*PersonalSummaryItem, 0),
		Name:              "name",
		Titles:            "title",
		Skills:            []string{"Go"},
		Summaries:         []string{"summary"},
	}
}
