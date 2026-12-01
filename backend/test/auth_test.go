package integration

import (
	"net/http"
	"testing"
)

func TestAuthTokenLifecycle(t *testing.T) {
	e := newEnv(t)

	// Age gate and password policy are enforced before a user exists.
	underage := e.post("/v1/auth/register", map[string]any{
		"email": "minor@example.com", "password": "correct-horse-battery", "birthdate": "2012-01-01",
	}, "", "device-minor")
	e.mustStatus(underage, http.StatusUnprocessableEntity, "underage")

	weak := e.post("/v1/auth/register", map[string]any{
		"email": "weak@example.com", "password": "short", "birthdate": "1995-01-01",
	}, "", "device-weak")
	e.mustStatus(weak, http.StatusUnprocessableEntity, "weak password")

	// Missing device binding is rejected.
	noDevice := e.post("/v1/auth/register", map[string]any{
		"email": "nodevice@example.com", "password": "correct-horse-battery", "birthdate": "1995-01-01",
	}, "", "")
	e.mustStatus(noDevice, http.StatusUnprocessableEntity, "missing device")

	a := e.register("lifecycle@example.com")

	dup := e.post("/v1/auth/register", map[string]any{
		"email": "LIFECYCLE@example.com", "password": "correct-horse-battery", "birthdate": "1995-01-01",
	}, "", "device-other")
	e.mustStatus(dup, http.StatusConflict, "duplicate email is case-insensitive")

	// Refresh rotates the token and refuses reuse of the rotated token.
	rotated := e.post("/v1/auth/refresh", map[string]any{"refresh_token": a.Refresh}, "", a.Device)
	e.mustStatus(rotated, http.StatusOK, "refresh")
	newRefresh := rotated.Body["tokens"].(map[string]any)["refresh_token"].(string)

	reuse := e.post("/v1/auth/refresh", map[string]any{"refresh_token": a.Refresh}, "", a.Device)
	e.mustStatus(reuse, http.StatusUnauthorized, "rotated token reuse")

	wrongDevice := e.post("/v1/auth/refresh", map[string]any{"refresh_token": newRefresh}, "", "someone-elses-device")
	e.mustStatus(wrongDevice, http.StatusUnauthorized, "device binding")

	// Password change revokes every refresh token.
	change := e.post("/v1/auth/change-password", map[string]any{
		"current_password": "correct-horse-battery",
		"new_password":     "a-brand-new-passphrase",
	}, a.Access, a.Device)
	e.mustStatus(change, http.StatusNoContent, "change password")

	revoked := e.post("/v1/auth/refresh", map[string]any{"refresh_token": newRefresh}, "", a.Device)
	e.mustStatus(revoked, http.StatusUnauthorized, "refresh after password change")

	oldLogin := e.post("/v1/auth/login", map[string]any{
		"email": a.Email, "password": "correct-horse-battery",
	}, "", a.Device)
	e.mustStatus(oldLogin, http.StatusUnauthorized, "old password")

	login := e.post("/v1/auth/login", map[string]any{
		"email": a.Email, "password": "a-brand-new-passphrase",
	}, "", a.Device)
	e.mustStatus(login, http.StatusOK, "new password login")
	refresh := login.Body["tokens"].(map[string]any)["refresh_token"].(string)
	access := login.Body["tokens"].(map[string]any)["access_token"].(string)

	// Logout revokes the refresh token.
	logout := e.post("/v1/auth/logout", map[string]any{"refresh_token": refresh}, access, a.Device)
	e.mustStatus(logout, http.StatusNoContent, "logout")
	afterLogout := e.post("/v1/auth/refresh", map[string]any{"refresh_token": refresh}, "", a.Device)
	e.mustStatus(afterLogout, http.StatusUnauthorized, "refresh after logout")

	// Protected routes require a bearer token.
	unauthed := e.get("/v1/profile", "")
	e.mustStatus(unauthed, http.StatusUnauthorized, "unauthorized profile")
}
