package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/nawaphonOHM/resume-api/internal/resume"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

const (
	httpTestHelperEnv = "RESUME_API_HTTP_TEST_HELPER"
	httpTestDataEnv   = "RESUME_API_HTTP_TEST_DATA"
)

var httpTestRepositoryFactories = map[string]func() *resume.MemoryRepository{
	"empty-personal-summary": func() *resume.MemoryRepository {
		return &resume.MemoryRepository{
			PersonalSummary: make([]*resume.PersonalSummaryItem, 0),
		}
	},
	"empty-skills": func() *resume.MemoryRepository {
		return &resume.MemoryRepository{Skills: make([]string, 0), SkillsV2: make([]resume.SkillItem, 0)}
	},
	"error": func() *resume.MemoryRepository {
		return &resume.MemoryRepository{Err: errors.New("HTTP test repository error")}
	},
	"populated": func() *resume.MemoryRepository {
		return &resume.MemoryRepository{
			Details:           &resume.Details{Email: "http-test@example.com"},
			Experience:        []*resume.ExperienceItem{{Company: "Acme", Role: "Engineer"}},
			ExperienceSummary: "Experienced engineer",
			Summaries:         []string{"Experienced engineer"},
			Skills:            []string{"Go", "MongoDB"},
			SkillsV2: []resume.SkillItem{
				{URL: "spring.svg", Name: "Spring Boot"}, {URL: "go.svg", Name: "Go"},
			},
			PersonalSummary: []*resume.PersonalSummaryItem{{
				Title: "Introduction", Detail: "HTTP test summary", OrderNumber: 1,
			}},
		}
	},
}

type whateverHTTPTestServer struct {
	url     string
	cmd     *exec.Cmd
	done    chan struct{}
	waitErr error
	output  bytes.Buffer
}

func TestWhateverHTTPServerProcess(t *testing.T) {
	if os.Getenv(httpTestHelperEnv) != "1" {
		return
	}
	if err := runWhateverHTTPTestServer(); err != nil {
		t.Fatalf("REST server failed: %v", err)
	}
}

func runWhateverHTTPTestServer() error {
	repo := httpTestRepository()
	return rest.StartREST(buildBlueprint(resume.Routes(resume.NewHandler(resume.NewService(repo)))))
}

func httpTestRepository() *resume.MemoryRepository {
	factory, ok := httpTestRepositoryFactories[os.Getenv(httpTestDataEnv)]
	if !ok {
		return &resume.MemoryRepository{}
	}
	return factory()
}

func startWhateverHTTPTestServer(t *testing.T, data string) *whateverHTTPTestServer {
	t.Helper()
	address, port := reserveHTTPTestAddress(t)
	setHTTPTestEnvironment(t, port, data)
	server := &whateverHTTPTestServer{
		url:  "http://" + address,
		cmd:  exec.Command(os.Args[0], "-test.run=^TestWhateverHTTPServerProcess$"),
		done: make(chan struct{}),
	}
	startWhateverHTTPTestServerProcess(t, server)
	t.Cleanup(func() { server.stop(t) })
	waitForWhateverHTTPTestServer(t, server)
	return server
}

func startWhateverHTTPTestServerProcess(t *testing.T, server *whateverHTTPTestServer) {
	t.Helper()
	server.cmd.Stdout = io.Discard
	server.cmd.Stderr = &server.output
	if err := server.cmd.Start(); err != nil {
		t.Fatalf("failed to start HTTP server process: %v", err)
	}
	go func() {
		server.waitErr = server.cmd.Wait()
		close(server.done)
	}()
}
