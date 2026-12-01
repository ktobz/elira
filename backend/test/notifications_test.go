package integration

import (
	"net/http"
	"testing"
)

func TestNotificationPreferences(t *testing.T) {
	e := newEnv(t)
	a := e.register("prefs@example.com")

	initial := e.get("/v1/settings/notifications", a.Access)
	e.mustStatus(initial, http.StatusOK, "get prefs")
	prefs := initial.Body["preferences"].(map[string]any)
	channels := prefs["channels"].(map[string]any)
	quiet := prefs["quiet_hours"].(map[string]any)
	if channels["push"] != true || channels["email"] != true || channels["sms"] != false {
		t.Fatalf("unexpected default channels: %v", channels)
	}
	if quiet["enabled"] != false || quiet["start"] != "23:00" || quiet["end"] != "08:00" {
		t.Fatalf("unexpected default quiet hours: %v", quiet)
	}

	update := e.do(http.MethodPatch, "/v1/settings/notifications", map[string]any{
		"quiet_hours": map[string]any{"enabled": true, "start": "22:00", "end": "07:00"},
		"channels":    map[string]any{"sms": true},
	}, requestOpts{token: a.Access, device: a.Device})
	e.mustStatus(update, http.StatusOK, "update prefs")
	updated := update.Body["preferences"].(map[string]any)
	updatedQuiet := updated["quiet_hours"].(map[string]any)
	updatedChannels := updated["channels"].(map[string]any)
	if updatedQuiet["enabled"] != true || updatedQuiet["start"] != "22:00" || updatedQuiet["end"] != "07:00" {
		t.Fatalf("quiet hours not saved: %v", updatedQuiet)
	}
	if updatedChannels["push"] != true || updatedChannels["sms"] != true {
		t.Fatalf("channels merged incorrectly: %v", updatedChannels)
	}

	persisted := e.get("/v1/settings/notifications", a.Access)
	e.mustStatus(persisted, http.StatusOK, "persisted prefs")
	again := persisted.Body["preferences"].(map[string]any)["quiet_hours"].(map[string]any)
	if again["start"] != "22:00" {
		t.Fatalf("preferences did not persist: %v", again)
	}

	invalid := e.do(http.MethodPatch, "/v1/settings/notifications", map[string]any{
		"quiet_hours": map[string]any{"enabled": true, "start": "25:99", "end": "07:00"},
	}, requestOpts{token: a.Access, device: a.Device})
	e.mustStatus(invalid, http.StatusUnprocessableEntity, "invalid quiet hours")

	noChannels := e.do(http.MethodPatch, "/v1/settings/notifications", map[string]any{
		"channels": map[string]any{"push": false, "email": false, "sms": false},
	}, requestOpts{token: a.Access, device: a.Device})
	e.mustStatus(noChannels, http.StatusUnprocessableEntity, "no channels")
}
