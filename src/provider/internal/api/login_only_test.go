package api

// 登录态专用门（LoginOnlyMiddleware）：长期令牌（PAT）不能铸新令牌，也不能签发登录态。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// createPAT 用登录态铸造一条 PAT，返回明文（PAT 只能由登录态铸造）。
func createPAT(t *testing.T, h *AuthHandler, session string) string {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/tokens", strings.NewReader(`{"name":"ci"}`))
	r.Header.Set("Authorization", "Bearer "+session)
	w := httptest.NewRecorder()
	h.LoginOnlyMiddleware(http.HandlerFunc(h.CreateToken)).ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("创建 PAT 失败: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil || resp.Token == "" {
		t.Fatalf("创建 PAT 响应无明文: %v %s", err, w.Body.String())
	}
	return resp.Token
}

func TestLoginOnlyMiddleware_AllowsSessionJWT(t *testing.T) {
	h := newTestHandler(t)
	session := loginGetToken(t, h)

	called := false
	guarded := h.LoginOnlyMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	r := httptest.NewRequest(http.MethodPost, "/tokens", strings.NewReader(`{"name":"ci"}`))
	r.Header.Set("Authorization", "Bearer "+session)
	w := httptest.NewRecorder()
	guarded.ServeHTTP(w, r)

	if !called {
		t.Fatalf("登录态被拦下: %d %s", w.Code, w.Body.String())
	}
}

func TestLoginOnlyMiddleware_RejectsPersonalToken(t *testing.T) {
	h := newTestHandler(t)
	session := loginGetToken(t, h)
	pat := createPAT(t, h, session)

	called := false
	guarded := h.LoginOnlyMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	r := httptest.NewRequest(http.MethodPost, "/oauth/device/approve", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer "+pat)
	w := httptest.NewRecorder()
	guarded.ServeHTTP(w, r)

	if called {
		t.Fatal("PAT 通过了登录态专用门")
	}
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if !strings.Contains(w.Body.String(), "login_required") {
		t.Fatalf("错误码应为 login_required: %s", w.Body.String())
	}
}

// PAT 仍能在只读端点工作：UserInfo 走 AuthMiddleware，不设登录态门。
func TestPersonalToken_StillReadsUserInfo(t *testing.T) {
	h := newTestHandler(t)
	session := loginGetToken(t, h)
	pat := createPAT(t, h, session)

	r := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
	r.Header.Set("Authorization", "Bearer "+pat)
	w := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.UserInfo)).ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("PAT 读 userinfo 应可用: %d %s", w.Code, w.Body.String())
	}
}
