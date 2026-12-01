package integration

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func (e *env) download(path, token, device string) (int, []byte, http.Header) {
	e.t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.Srv.URL+path, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if device != "" {
		req.Header.Set("X-Device-ID", device)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, body, res.Header
}

func TestAccountExportArchive(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.register("export@example.com")
	e.setProfile(a, "Amara", 6.5244, 3.3792, "Lagos")

	req := e.post("/v1/account/export", nil, a.Access, a.Device)
	e.mustStatus(req, http.StatusAccepted, "request export")
	exportID := mustString(req.Body["export"].(map[string]any), "id")

	// Before the worker builds it, the download is a conflict, not a leak.
	status, _, _ := e.download("/v1/account/exports/"+exportID+"/download", a.Access, a.Device)
	if status != http.StatusConflict {
		t.Fatalf("expected 409 for an unbuilt export, got %d", status)
	}

	parsed, err := uuid.Parse(exportID)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Account.BuildExport(ctx, parsed); err != nil {
		t.Fatalf("build export: %v", err)
	}
	// Idempotent.
	if err := e.Account.BuildExport(ctx, parsed); err != nil {
		t.Fatalf("rebuild export: %v", err)
	}

	status, body, headers := e.download("/v1/account/exports/"+exportID+"/download", a.Access, a.Device)
	if status != http.StatusOK {
		t.Fatalf("expected 200 download, got %d: %s", status, string(body))
	}
	if ct := headers.Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("expected application/zip, got %q", ct)
	}
	if len(body) < 4 || string(body[0:2]) != "PK" {
		t.Fatal("download is not a zip archive")
	}

	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	files := map[string][]byte{}
	for _, f := range reader.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = raw
	}
	for _, name := range []string{"manifest.json", "account.json", "profile.json", "messages.json", "payments.json", "subscriptions.json"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("export missing %s (have %v)", name, keysOf(files))
		}
	}
	if !bytes.Contains(files["manifest.json"], []byte(`"export_id"`)) {
		t.Fatalf("manifest unexpected: %s", files["manifest.json"])
	}
	if !bytes.Contains(files["profile.json"], []byte(`"Amara"`)) {
		t.Fatalf("profile missing from export: %s", files["profile.json"])
	}

	// Another member cannot download this archive.
	other := e.register("export-other@example.com")
	status, _, _ = e.download("/v1/account/exports/"+exportID+"/download", other.Access, other.Device)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 for a foreign export, got %d", status)
	}

	// The export list now reports it as ready.
	list := e.get("/v1/account/exports", a.Access)
	e.mustStatus(list, http.StatusOK, "list exports")
	items := mustSlice(list.Body, "data")
	if len(items) != 1 || items[0].(map[string]any)["status"] != "ready" {
		t.Fatalf("unexpected export list: %s", string(list.Raw))
	}
}

func keysOf(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
