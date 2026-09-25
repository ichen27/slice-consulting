package main

import (
	"testing"
	"time"
)

func TestEnterpriseEnvironmentAliases(t *testing.T) {
	t.Setenv("EKB_URL", "http://localhost:8096/")
	t.Setenv("EKB_API_KEY", "demo-test-key")
	t.Setenv("SLICE_URL", "http://legacy")
	t.Setenv("SLICE_API_KEY", "legacy")
	c := newAPIClient()
	if c.baseURL != "http://localhost:8096" || c.apiKey != "demo-test-key" {
		t.Fatalf("new aliases ignored: %+v", c)
	}
	if c.http.Timeout != 30*time.Second {
		t.Fatal("missing timeout")
	}
}
