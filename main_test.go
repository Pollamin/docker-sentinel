package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func getEgressReport(t *testing.T, targets []string) (*http.Response, egressReport) {
	t.Helper()
	srv := httptest.NewServer(newServer(targets).routes())
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/egress")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var report egressReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		t.Fatal(err)
	}
	return resp, report
}

func TestHealthz(t *testing.T) {
	srv := httptest.NewServer(newServer(nil).routes())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got status %d, want 200", resp.StatusCode)
	}
}

func TestIndexServesHTML(t *testing.T) {
	srv := httptest.NewServer(newServer(nil).routes())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got status %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("got Content-Type %q, want text/html", ct)
	}
}

func TestEgressAllReachable(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer target.Close()

	resp, report := getEgressReport(t, []string{target.URL})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got status %d, want 200", resp.StatusCode)
	}
	if !report.OK {
		t.Fatal("report.OK = false, want true")
	}
	if len(report.Results) != 1 || !report.Results[0].OK {
		t.Fatalf("unexpected results: %+v", report.Results)
	}
}

func TestEgressUnreachableTarget(t *testing.T) {
	// Closed server: connections to its address are refused.
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()

	live := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer live.Close()

	resp, report := getEgressReport(t, []string{live.URL, deadURL})
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want 503", resp.StatusCode)
	}
	if report.OK {
		t.Fatal("report.OK = true, want false")
	}
	if !report.Results[0].OK {
		t.Fatalf("live target should be OK: %+v", report.Results[0])
	}
	if report.Results[1].OK || report.Results[1].Error == "" {
		t.Fatalf("dead target should fail with an error: %+v", report.Results[1])
	}
}

func TestEgressHTTPErrorStatusIsNotOK(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer target.Close()

	resp, report := getEgressReport(t, []string{target.URL})
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want 503", resp.StatusCode)
	}
	if report.Results[0].OK || report.Results[0].Status != http.StatusForbidden {
		t.Fatalf("403 target should be not-OK with status recorded: %+v", report.Results[0])
	}
}
