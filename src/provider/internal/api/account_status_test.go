package api

// 账号状态（is_active）与时间戳：注册即启用、停用后令牌立即失效、改口令留痕。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

// tokenFor 直接签一枚登录态 JWT，绕过登录流程，用于只测中间件的场景。
func tokenFor(t *testing.T, h *AuthHandler, userID string) string {
	t.Helper()
	tok, err := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, jwtlib.MapClaims{"sub": userID}).SignedString(h.key)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestRegister_SetsActiveAndTimestamps(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"alice","password":"secret1","email":"alice@example.com"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	h.Register(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("register status = %d, body=%s", w.Code, w.Body.String())
	}

	u, err := h.findUserByLogin("alice")
	if err != nil || u == nil {
		t.Fatalf("user not found: %v", err)
	}
	if !u.IsActive {
		t.Error("新注册账号必须默认启用")
	}
	if u.UpdatedAt == "" || u.UpdatedAt != u.CreatedAt {
		t.Errorf("建号时创建与修改时间应同源: created=%q updated=%q", u.CreatedAt, u.UpdatedAt)
	}
	if u.EmailVerified {
		t.Error("未走验证流程，email_verified 必须为 false")
	}
}

// 停用账号已有令牌：中间件拒绝，不进下游。
func TestAuthMiddleware_RejectsDisabledUser(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", IsActive: false}}

	tok := tokenFor(t, h, "u1")

	called := false
	handler := h.AuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	req := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401: %s", rec.Code, rec.Body.String())
	}
	if called {
		t.Error("停用账号不能进到下游")
	}
	var body struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Error != "account_disabled" {
		t.Errorf("error = %q, want account_disabled", body.Error)
	}
}

func TestAuthMiddleware_AcceptsActiveUser(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", IsActive: true}}

	tok := tokenFor(t, h, "u1")

	handler := h.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func TestPasswordChange_TouchesUpdatedAt(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	hash, err := hashPassword("secret1")
	if err != nil {
		t.Fatal(err)
	}
	st.users = []model.User{{
		ID: "u1", Username: "alice", IsActive: true,
		PasswordHash: hash,
		CreatedAt:    "2026-01-01T00:00:00Z",
		UpdatedAt:    "2026-01-01T00:00:00Z",
	}}

	body := `{"old_password":"secret1","new_password":"secret2"}`
	r := httptest.NewRequest("POST", "/oauth/password/change", bytes.NewReader([]byte(body)))
	rec := httptest.NewRecorder()
	h.ChangePassword(rec, withUser(r, "u1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}

	u, err := h.findUserByID("u1")
	if err != nil || u == nil {
		t.Fatalf("user not found: %v", err)
	}
	if u.UpdatedAt == "" || u.UpdatedAt == "2026-01-01T00:00:00Z" {
		t.Errorf("改口令后 updated_at 必须推进，当前 %q", u.UpdatedAt)
	}
	if u.CreatedAt != "2026-01-01T00:00:00Z" {
		t.Errorf("created_at 不应变动: %q", u.CreatedAt)
	}
}
