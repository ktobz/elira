package integration

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/url"
	"testing"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (e *env) upload(filename, contentType string, data []byte, token, device string) resp {
	return e.uploadTo("/v1/media", filename, contentType, data, token, device)
}

func (e *env) uploadTo(path, filename, contentType string, data []byte, token, device string) resp {
	e.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", filename)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		e.t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		e.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, e.Srv.URL+path, &body)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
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
	raw := new(bytes.Buffer)
	_, _ = raw.ReadFrom(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw.Bytes()}
	_ = json.Unmarshal(out.Raw, &out.Body)
	return out
}

func TestMediaUploadAndServe(t *testing.T) {
	e := newEnv(t)
	a := e.register("media@example.com")

	png := pngBytes(t, 320, 320)
	res := e.upload("portrait.png", "image/png", png, a.Access, a.Device)
	e.mustStatus(res, http.StatusCreated, "upload")
	rawURL := mustString(res.Body, "url")
	if rawURL == "" {
		t.Fatalf("expected a media URL: %s", string(res.Raw))
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	fetched, err := http.Get(e.Srv.URL + parsed.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer fetched.Body.Close()
	if fetched.StatusCode != http.StatusOK {
		t.Fatalf("expected media 200, got %d", fetched.StatusCode)
	}
	if ct := fetched.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("expected image/png, got %q", ct)
	}
	var got bytes.Buffer
	_, _ = got.ReadFrom(fetched.Body)
	if !bytes.Equal(got.Bytes(), png) {
		t.Fatal("served bytes do not match the upload")
	}

	// Non-images are rejected before touching disk.
	text := e.upload("notes.txt", "text/plain", []byte("hello world, this is not an image"), a.Access, a.Device)
	e.mustStatus(text, http.StatusUnprocessableEntity, "text upload")

	// Tiny images are rejected.
	small := e.upload("tiny.png", "image/png", pngBytes(t, 80, 80), a.Access, a.Device)
	e.mustStatus(small, http.StatusUnprocessableEntity, "tiny image")

	// Authentication is required.
	anon := e.upload("portrait.png", "image/png", png, "", "")
	e.mustStatus(anon, http.StatusUnauthorized, "anonymous upload")

	// Unknown media names do not resolve.
	missing, err := http.Get(e.Srv.URL + "/media/00000000-0000-0000-0000-000000000000.png")
	if err != nil {
		t.Fatal(err)
	}
	defer missing.Body.Close()
	if missing.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown media, got %d", missing.StatusCode)
	}
}

func wavBytes(seconds int) []byte {
	const sampleRate = 8000
	n := sampleRate * seconds
	buf := new(bytes.Buffer)
	write := func(v any) { _ = binary.Write(buf, binary.LittleEndian, v) }
	buf.WriteString("RIFF")
	write(uint32(36 + n*2))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	write(uint32(16))
	write(uint16(1))
	write(uint16(1))
	write(uint32(sampleRate))
	write(uint32(sampleRate * 2))
	write(uint16(2))
	write(uint16(16))
	buf.WriteString("data")
	write(uint32(n * 2))
	buf.Write(make([]byte, n*2))
	return buf.Bytes()
}

func TestVoiceNoteFlow(t *testing.T) {
	e := newEnv(t)
	amara := e.register("voice.amara@example.com")
	marceau := e.register("voice.marceau@example.com")
	convID := e.mutualMatch(amara, marceau)

	clip := wavBytes(1)
	res := e.uploadTo("/v1/media/voice", "reflection.wav", "audio/wav", clip, amara.Access, amara.Device)
	e.mustStatus(res, http.StatusCreated, "voice upload")
	rawURL := mustString(res.Body, "url")
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	fetched, err := http.Get(e.Srv.URL + parsed.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer fetched.Body.Close()
	if fetched.StatusCode != http.StatusOK {
		t.Fatalf("expected audio 200, got %d", fetched.StatusCode)
	}
	if ct := fetched.Header.Get("Content-Type"); ct != "audio/wav" {
		t.Fatalf("expected audio/wav, got %q", ct)
	}

	rejected := e.uploadTo("/v1/media/voice", "notes.txt", "audio/wav", []byte("not audio"), amara.Access, amara.Device)
	e.mustStatus(rejected, http.StatusUnprocessableEntity, "text as voice")

	send := e.post("/v1/conversations/"+convID+"/messages", map[string]any{
		"client_msg_id":      "voice-msg-000001",
		"content_type":       "voice",
		"media_url":          rawURL,
		"media_duration_sec": 1,
	}, amara.Access, amara.Device)
	e.mustStatus(send, http.StatusCreated, "voice message")
	msg := send.Body["message"].(map[string]any)
	if msg["content_type"] != "voice" {
		t.Fatalf("expected voice message: %v", msg)
	}
	if mustString(msg, "media_url") != rawURL {
		t.Fatalf("media url not stored: %v", msg)
	}

	sync := e.get("/v1/messages/sync?conversation_id="+convID+"&after_seq=0", marceau.Access)
	e.mustStatus(sync, http.StatusOK, "sync voice")
	msgs := mustSlice(sync.Body, "messages")
	if len(msgs) != 1 {
		t.Fatalf("expected one voice message, got %d", len(msgs))
	}
	if got := msgs[0].(map[string]any)["content_type"]; got != "voice" {
		t.Fatalf("sync lost content type: %v", got)
	}
}