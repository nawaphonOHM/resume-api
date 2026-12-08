package main

import (
	"errors"
	"net/http"
	"os"
	"testing"
	"time"
)

const (
	httpTestProbeTimeout    = 250 * time.Millisecond
	httpTestRequestTimeout  = 5 * time.Second
	httpTestStartupTimeout  = 10 * time.Second
	httpTestPollInterval    = 25 * time.Millisecond
	httpTestShutdownTimeout = 5 * time.Second
)

func waitForWhateverHTTPTestServer(t *testing.T, server *whateverHTTPTestServer) {
	t.Helper()
	client := &http.Client{Timeout: httpTestProbeTimeout}
	deadline := time.Now().Add(httpTestStartupTimeout)
	for time.Now().Before(deadline) {
		if pollHTTPTestServer(t, client, server) {
			return
		}
		time.Sleep(httpTestPollInterval)
	}
	t.Fatalf("HTTP server did not become ready: %s", server.output.String())
}

func pollHTTPTestServer(t *testing.T, client *http.Client, server *whateverHTTPTestServer) bool {
	t.Helper()
	if serverHasExited(server) {
		t.Fatalf("HTTP server process exited before becoming ready: %v\n%s", server.waitErr, server.output.String())
		return false
	}
	return isHTTPTestServerReady(t, client, server.url)
}

func serverHasExited(server *whateverHTTPTestServer) bool {
	select {
	case <-server.done:
		return true
	default:
		return false
	}
}

func isHTTPTestServerReady(t *testing.T, client *http.Client, url string) bool {
	t.Helper()
	response, err := client.Get(url + "/health")
	if err != nil {
		return false
	}
	defer closeHTTPTestResponse(t, response)
	return response.StatusCode == http.StatusOK
}

func (s *whateverHTTPTestServer) stop(t *testing.T) {
	t.Helper()
	if serverHasExited(s) {
		reportHTTPTestServerExit(t, s)
		return
	}
	terminateHTTPTestServer(t, s)
	waitForHTTPTestServerProcess(t, s)
}

func reportHTTPTestServerExit(t *testing.T, s *whateverHTTPTestServer) {
	t.Helper()
	if s.waitErr != nil {
		t.Errorf("HTTP server process exited with an error: %v\n%s", s.waitErr, s.output.String())
	}
}

func terminateHTTPTestServer(t *testing.T, s *whateverHTTPTestServer) {
	t.Helper()
	if err := s.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		t.Errorf("failed to kill HTTP server process: %v", err)
	}
}

func waitForHTTPTestServerProcess(t *testing.T, s *whateverHTTPTestServer) {
	t.Helper()
	select {
	case <-s.done:
		return
	case <-time.After(httpTestShutdownTimeout):
		t.Error("HTTP server process did not exit after termination")
	}
}
