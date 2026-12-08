package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

type experienceHTTPClient struct {
	*http.Client
	baseURL string
}

func newExperienceHTTPClient(baseURL string) *experienceHTTPClient {
	return &experienceHTTPClient{
		Client: &http.Client{
			Timeout:       httpTestRequestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		baseURL: baseURL,
	}
}

func requestSuccessData[T any](t *testing.T, client *experienceHTTPClient, path string) T {
	t.Helper()
	response := getHTTPResponse(t, client, path)
	defer closeHTTPTestResponse(t, response)
	validateSuccessStatus(t, response, path)
	return decodeSuccessEnvelope[T](t, response, path)
}

func requestUnredirectedSuccessData[T any](t *testing.T, client *experienceHTTPClient, path string) T {
	t.Helper()
	response := getHTTPResponse(t, client, path)
	defer closeHTTPTestResponse(t, response)
	validateSuccessStatus(t, response, path)
	if response.Header.Get("Location") != "" {
		t.Fatalf("GET %s redirected to %s", path, response.Header.Get("Location"))
	}
	return decodeSuccessEnvelope[T](t, response, path)
}

func validateSuccessStatus(t *testing.T, response *http.Response, path string) {
	t.Helper()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s returned status %d", path, response.StatusCode)
	}
}

func decodeSuccessEnvelope[T any](t *testing.T, response *http.Response, path string) T {
	t.Helper()
	var envelope struct {
		Data    T    `json:"data"`
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatalf("failed to decode GET %s response: %v", path, err)
	}
	if !envelope.Success {
		t.Fatalf("GET %s returned an unsuccessful envelope", path)
	}
	return envelope.Data
}

func getHTTPResponse(t *testing.T, client *experienceHTTPClient, path string) *http.Response {
	t.Helper()
	response, err := client.Get(client.baseURL + path)
	if err != nil {
		t.Fatalf("GET %s failed: %v", path, err)
	}
	return response
}

func assertHTTPStatus(t *testing.T, client *experienceHTTPClient, path string, want int) {
	t.Helper()
	response := getHTTPResponse(t, client, path)
	defer closeHTTPTestResponse(t, response)
	if response.StatusCode != want {
		t.Fatalf("GET %s returned status %d, want %d", path, response.StatusCode, want)
	}
}

func closeHTTPTestResponse(t *testing.T, response *http.Response) {
	t.Helper()
	if err := response.Body.Close(); err != nil {
		t.Errorf("failed to close HTTP response body: %v", err)
	}
}
