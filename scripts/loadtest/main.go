// Discover load generator for ELIRA.
//
//	go run ./scripts/loadtest -requests 5000 -concurrency 100
//	go run ./scripts/loadtest -duration 60s -concurrency 500
//
// Uses a single keep-alive HTTP transport (unlike a browser-style client with a
// tiny connection pool) so the measurement reflects the server, not the client.
// Exit code 1 if discovery p99 >= 300 ms or the error rate >= 1%.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type loginResponse struct {
	Tokens struct {
		AccessToken string `json:"access_token"`
	} `json:"tokens"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func main() {
	base := flag.String("base", "http://localhost:8080", "API base URL")
	email := flag.String("email", "demo.viewer@elira.dev", "demo account email")
	password := flag.String("password", "demo-password-123", "demo account password")
	requests := flag.Int("requests", 5000, "total requests (ignored when -duration > 0)")
	concurrency := flag.Int("concurrency", 100, "concurrent workers")
	duration := flag.Duration("duration", 0, "run for this long instead of a request count")
	warmup := flag.Int("warmup", 50, "sequential warmup requests")
	path := flag.String("path", "/v1/discovery?radius_km=25&min_age=18&max_age=60&limit=7", "request path")
	flag.Parse()

	device := fmt.Sprintf("loadtest-%d", time.Now().UnixNano())
	token, err := login(*base, *email, *password, device)
	if err != nil {
		fmt.Fprintln(os.Stderr, "login:", err)
		os.Exit(2)
	}

	transport := &http.Transport{
		MaxIdleConns:        2000,
		MaxIdleConnsPerHost: 2000,
		MaxConnsPerHost:     0,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  true,
	}
	client := &http.Client{Transport: transport, Timeout: 15 * time.Second}
	url := *base + *path
	headers := map[string]string{
		"Authorization": "Bearer " + token,
		"X-Device-ID":   device,
	}

	// Warm connections and caches.
	for i := 0; i < *warmup; i++ {
		do(client, url, headers, make(chan time.Duration, 1))
	}

	ctx := context.Background()
	var cancel context.CancelFunc
	if *duration > 0 {
		ctx, cancel = context.WithTimeout(ctx, *duration)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	var issued atomic.Int64
	var errors atomic.Int64
	var mu sync.Mutex
	all := make([]time.Duration, 0, *requests)
	var wg sync.WaitGroup
	start := time.Now()

	for w := 0; w < *concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]time.Duration, 0, 256)
			for {
				if ctx.Err() != nil {
					break
				}
				if *duration == 0 && int(issued.Add(1)) > *requests {
					break
				}
				if *duration > 0 {
					issued.Add(1)
				}
				d, ok := do(client, url, headers, nil)
				local = append(local, d)
				if !ok {
					errors.Add(1)
				}
			}
			mu.Lock()
			all = append(all, local...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	// A duration run may overshoot the request budget; that is expected.
	if len(all) == 0 {
		fmt.Fprintln(os.Stderr, "no requests completed")
		os.Exit(2)
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	pct := func(p float64) float64 {
		idx := int(float64(len(all)) * p / 100)
		if idx >= len(all) {
			idx = len(all) - 1
		}
		return float64(all[idx].Microseconds()) / 1000
	}

	errRate := float64(errors.Load()) / float64(len(all))
	stats := map[string]any{
		"base":        *base,
		"path":        *path,
		"concurrency": *concurrency,
		"requests":    len(all),
		"seconds":     elapsed.Seconds(),
		"rps":         float64(len(all)) / elapsed.Seconds(),
		"errors":      errors.Load(),
		"error_rate":  errRate,
		"p50_ms":      pct(50),
		"p95_ms":      pct(95),
		"p99_ms":      pct(99),
		"max_ms":      float64(all[len(all)-1].Microseconds()) / 1000,
	}
	out, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(out))
	if pct(99) >= 300 || errRate >= 0.01 {
		fmt.Fprintln(os.Stderr, "FAIL: discovery p99 or error rate outside budget")
		os.Exit(1)
	}
	fmt.Println("PASS: discovery p99 < 300 ms and errors < 1%")
}

func do(client *http.Client, url string, headers map[string]string, out chan time.Duration) (time.Duration, bool) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, false
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return time.Since(start), false
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	d := time.Since(start)
	if out != nil {
		out <- d
	}
	return d, resp.StatusCode >= 200 && resp.StatusCode < 300
}

func login(base, email, password, device string) (string, error) {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/auth/login", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-ID", device)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, raw)
	}
	var parsed loginResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if parsed.Tokens.AccessToken == "" {
		return "", fmt.Errorf("empty access token: %s", raw)
	}
	return parsed.Tokens.AccessToken, nil
}

