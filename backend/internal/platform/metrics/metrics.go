// Package metrics exposes a minimal Prometheus-compatible surface without
// pulling in a registry dependency. Every counter is process-local; aggregate
// across pods at the scrape layer.
package metrics

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

type Registry struct {
	requests  atomic.Int64
	err4xx    atomic.Int64
	err5xx    atomic.Int64
	inflight  atomic.Int64
	panics    atomic.Int64
	started   time.Time
}

func New() *Registry { return &Registry{started: time.Now()} }

func (r *Registry) Panic() { r.panics.Add(1) }

type recorder struct {
	http.ResponseWriter
	status int
}

func (w *recorder) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Hijack preserves WebSocket upgrade support through the metrics wrapper.
func (w *recorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("http: response writer does not support hijacking")
	}
	return hj.Hijack()
}

func (w *recorder) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *Registry) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.requests.Add(1)
		r.inflight.Add(1)
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		r.inflight.Add(-1)
		switch {
		case rec.status >= 500:
			r.err5xx.Add(1)
		case rec.status >= 400:
			r.err4xx.Add(1)
		}
	})
}

func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		write := func(name, help, kind string, v int64) {
			fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n%s %d\n", name, help, name, kind, name, v)
		}
		write("elira_http_requests_total", "Total HTTP requests received.", "counter", r.requests.Load())
		write("elira_http_4xx_total", "HTTP 4xx responses.", "counter", r.err4xx.Load())
		write("elira_http_5xx_total", "HTTP 5xx responses.", "counter", r.err5xx.Load())
		write("elira_http_panics_total", "Recovered panics.", "counter", r.panics.Load())
		write("elira_http_inflight", "Requests currently in flight.", "gauge", r.inflight.Load())
		write("elira_uptime_seconds", "Process uptime in seconds.", "gauge", int64(time.Since(r.started).Seconds()))
	})
}
