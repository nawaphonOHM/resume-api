package main

import (
	"net"
	"testing"
)

func reserveHTTPTestAddress(t *testing.T) (address, port string) {
	t.Helper()
	listener := openHTTPTestListener(t)
	address, port = getHTTPTestAddress(t, listener)
	closeHTTPTestListener(t, listener)
	return address, port
}

func openHTTPTestListener(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to reserve an HTTP test port: %v", err)
	}
	return listener
}

func getHTTPTestAddress(t *testing.T, listener net.Listener) (address, port string) {
	t.Helper()
	address = listener.Addr().String()
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("failed to read the HTTP test port: %v", err)
	}
	return address, port
}

func closeHTTPTestListener(t *testing.T, listener net.Listener) {
	t.Helper()
	if err := listener.Close(); err != nil {
		t.Fatalf("failed to release HTTP test port: %v", err)
	}
}

func setHTTPTestEnvironment(t *testing.T, port, data string) {
	t.Helper()
	t.Setenv(httpTestHelperEnv, "1")
	t.Setenv(httpTestDataEnv, data)
	t.Setenv("OHM9996_SERVER_HOST", "127.0.0.1")
	t.Setenv("OHM9996_SERVER_PORT", port)
	t.Setenv("OHM9996_OTEL_ENABLED", "false")
	t.Setenv("OHM9996_SERVER_ENABLE_ACCESS_LOG", "false")
}
