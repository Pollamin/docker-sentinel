// docker-sentinel is a tiny connectivity probe meant to run inside a
// client's private network. It answers on a local port (ingress test)
// and checks reachability of public endpoints (egress test).
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const version = "0.1.0"

//go:embed index.html
var indexHTML []byte

var startTime = time.Now()

var defaultTargets = []string{
	"https://1.1.1.1",                     // raw IP: succeeds even when DNS is broken
	"https://www.google.com/generate_204", // DNS + TLS, high-availability endpoint
	"https://api.github.com/zen",          // DNS + TLS, independent second provider
	"https://neutron.opendock.com/",       // Opendock API, the service our clients need to reach
}

type server struct {
	targets []string
	client  *http.Client
}

type egressResult struct {
	Target    string `json:"target"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status,omitempty"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

type egressReport struct {
	OK            bool           `json:"ok"`
	Hostname      string         `json:"hostname"`
	Version       string         `json:"version"`
	UptimeSeconds int64          `json:"uptime_seconds"`
	CheckedAt     time.Time      `json:"checked_at"`
	Results       []egressResult `json:"results"`
}

func main() {
	check := flag.Bool("check", false, "probe the local /healthz and exit (used by Docker HEALTHCHECK)")
	flag.Parse()

	port := envOr("PORT", "8080")

	if *check {
		resp, err := http.Get("http://127.0.0.1:" + port + "/healthz")
		if err != nil {
			os.Exit(1)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}

	targets := defaultTargets
	if v := os.Getenv("EGRESS_TARGETS"); v != "" {
		targets = nil
		for _, t := range strings.Split(v, ",") {
			if t = strings.TrimSpace(t); t != "" {
				targets = append(targets, t)
			}
		}
		if len(targets) == 0 {
			log.Fatalf("EGRESS_TARGETS is set (%q) but contains no URLs; unset it to use the defaults", v)
		}
	}

	s := newServer(targets)
	srv := &http.Server{Addr: ":" + port, Handler: s.routes()}

	// As PID 1 in a container, default signal dispositions don't apply;
	// without this, docker stop hangs for its full grace period.
	done := make(chan struct{})
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
		close(done)
	}()

	log.Printf("docker-sentinel %s listening on :%s, egress targets: %s",
		version, port, strings.Join(targets, ", "))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
	<-done
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func newServer(targets []string) *server {
	return &server{
		targets: targets,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /egress", s.handleEgress)
	return logRequests(mux)
}

// logRequests makes every hit visible in `docker logs`, so a client can
// confirm whether ingress traffic reaches the container at all.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

func (s *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok\n"))
}

// handleEgress probes every target and reports per-target results.
// Responds 200 when all targets are reachable and 503 otherwise, so
// `curl -f` and monitoring probes can key off the status code alone.
func (s *server) handleEgress(w http.ResponseWriter, r *http.Request) {
	report := s.checkEgress(r.Context())
	w.Header().Set("Content-Type", "application/json")
	if !report.OK {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(report)
}

func (s *server) checkEgress(ctx context.Context) egressReport {
	results := make([]egressResult, len(s.targets))
	var wg sync.WaitGroup
	for i, target := range s.targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = s.probe(ctx, target)
		}()
	}
	wg.Wait()

	hostname, _ := os.Hostname()
	report := egressReport{
		OK:            true,
		Hostname:      hostname,
		Version:       version,
		UptimeSeconds: int64(time.Since(startTime).Seconds()),
		CheckedAt:     time.Now().UTC(),
		Results:       results,
	}
	for _, res := range results {
		if !res.OK {
			report.OK = false
		}
	}
	return report
}

func (s *server) probe(ctx context.Context, target string) egressResult {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return egressResult{Target: target, Error: err.Error()}
	}
	resp, err := s.client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return egressResult{Target: target, LatencyMS: latency, Error: err.Error()}
	}
	resp.Body.Close()
	return egressResult{
		Target:    target,
		OK:        resp.StatusCode < 400,
		Status:    resp.StatusCode,
		LatencyMS: latency,
	}
}
