package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

func adminClientMux(st *mockStorer, h *AuthHandler) *http.ServeMux {
	admin := NewAdminHandler(st, h, "test-admin-token")
	mux := http.NewServeMux()
	admin.registerClientRoutes(mux)
	return mux
}

func registerServiceClient(t *testing.T, st *mockStorer, h *AuthHandler, body map[string]any) (id, secret string, resp *httptest.ResponseRecorder) {
	t.Helper()
	mux := adminClientMux(st, h)
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/admin/clients", strings.NewReader(string(data)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Admin-Token", "test-admin-token")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		return "", "", w
	}
	var out struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.ClientID, out.ClientSecret, w
}

func serviceClientBody() map[string]any {
	return map[string]any{
		"name":        "qtclass-provider",
		"grant_types": []string{"client_credentials"},
		"scopes":      []string{"pay:provider"},
		"audiences":   []string{"qtcloud-pay"},
	}
}

func postClientCredentials(t *testing.T, h *AuthHandler, clientID, secret, scope, audience string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"grant_type": {"client_credentials"}}
	if clientID != "" {
		form.Set("client_id", clientID)
	}
	if secret != "" {
		form.Set("client_secret", secret)
	}
	if scope != "" {
		form.Set("scope", scope)
	}
	if audience != "" {
		form.Set("audience", audience)
	}
	r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)
	return w
}

func TestClientCredentialsTokenIssueAndVerify(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret, w := registerServiceClient(t, st, h, serviceClientBody())
	if w.Code != http.StatusCreated {
		t.Fatalf("register client = %d: %s", w.Code, w.Body.String())
	}
	if clientID == "" || secret == "" {
		t.Fatal("service client credentials missing")
	}

	w = postClientCredentials(t, h, clientID, secret, "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("token = %d: %s", w.Code, w.Body.String())
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	var resp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		Scope        string `json:"scope"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.AccessToken == "" || resp.TokenType != "Bearer" || resp.ExpiresIn != 900 || resp.Scope != "pay:provider" {
		t.Fatalf("token response = %+v", resp)
	}
	if resp.RefreshToken != "" {
		t.Fatalf("client_credentials must not issue refresh_token: %+v", resp)
	}

	var parsedClaims jwt.MapClaims
	var kid any
	token, err := jwt.Parse(resp.AccessToken, func(tok *jwt.Token) (any, error) {
		kid = tok.Header["kid"]
		return &h.key.PublicKey, nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("parse service token: %v", err)
	}
	parsedClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("unexpected claims type")
	}
	if kid != h.kid {
		t.Errorf("kid = %v, want %s", kid, h.kid)
	}
	want := map[string]any{
		"iss":   "https://idp.test",
		"sub":   clientID,
		"aud":   "qtcloud-pay",
		"scope": "pay:provider",
	}
	for k, v := range want {
		if parsedClaims[k] != v {
			t.Errorf("%s = %v, want %v", k, parsedClaims[k], v)
		}
	}
	iat, ok1 := parsedClaims["iat"].(float64)
	exp, ok2 := parsedClaims["exp"].(float64)
	if !ok1 || !ok2 || int64(exp-iat) != int64((15*time.Minute).Seconds()) {
		t.Errorf("iat/exp = %v/%v, want 15m", parsedClaims["iat"], parsedClaims["exp"])
	}

	// 显式 scope/audience 走同一校验路径。
	if w = postClientCredentials(t, h, clientID, secret, "pay:provider", "qtcloud-pay"); w.Code != http.StatusOK {
		t.Fatalf("explicit scope/audience = %d: %s", w.Code, w.Body.String())
	}
}

func TestClientCredentialsErrors(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret, w := registerServiceClient(t, st, h, serviceClientBody())
	if w.Code != http.StatusCreated {
		t.Fatalf("register client = %d: %s", w.Code, w.Body.String())
	}

	cases := []struct {
		name     string
		id       string
		secret   string
		scope    string
		audience string
		status   int
		code     string
	}{
		{"wrong secret", clientID, "wrong", "", "", http.StatusUnauthorized, "invalid_client"},
		{"unknown client", "qtc_missing", secret, "", "", http.StatusUnauthorized, "invalid_client"},
		{"missing secret", clientID, "", "", "", http.StatusUnauthorized, "invalid_client"},
		{"bad scope", clientID, secret, "other:thing", "", http.StatusBadRequest, "invalid_scope"},
		{"oidc scope", clientID, secret, "openid", "", http.StatusBadRequest, "invalid_scope"},
		{"bad audience", clientID, secret, "", "other-service", http.StatusBadRequest, "invalid_target"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := postClientCredentials(t, h, tc.id, tc.secret, tc.scope, tc.audience)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", w.Code, tc.status, w.Body.String())
			}
			var errResp OAuthErrorResponse
			_ = json.Unmarshal(w.Body.Bytes(), &errResp)
			if errResp.Error != tc.code {
				t.Fatalf("error = %q, want %q", errResp.Error, tc.code)
			}
		})
	}

	// 默认 OIDC 客户端（未登记 client_credentials）不能换服务 token。
	oidcID, oidcSecret := registerClient(t, st, h, false)
	w = postClientCredentials(t, h, oidcID, oidcSecret, "", "")
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "unauthorized_client") {
		t.Fatalf("oidc client client_credentials = %d: %s", w.Code, w.Body.String())
	}
}

func TestClientCredentialsDisableAndRotate(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret, w := registerServiceClient(t, st, h, serviceClientBody())
	if w.Code != http.StatusCreated {
		t.Fatalf("register client = %d: %s", w.Code, w.Body.String())
	}
	mux := adminClientMux(st, h)

	// 轮换 secret：旧 secret 立即失效，新 secret 可换 token。
	rr := httptest.NewRequest(http.MethodPost, "/admin/clients/"+clientID+"/rotate-secret", nil)
	rr.Header.Set("X-Admin-Token", "test-admin-token")
	rw := httptest.NewRecorder()
	mux.ServeHTTP(rw, rr)
	if rw.Code != http.StatusOK {
		t.Fatalf("rotate secret = %d: %s", rw.Code, rw.Body.String())
	}
	var rotated struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := json.Unmarshal(rw.Body.Bytes(), &rotated); err != nil {
		t.Fatal(err)
	}
	if rotated.ClientSecret == "" || rotated.ClientSecret == secret {
		t.Fatalf("rotated secret invalid: %+v", rotated)
	}
	if w = postClientCredentials(t, h, clientID, secret, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("old secret status = %d, want 401", w.Code)
	}
	if w = postClientCredentials(t, h, clientID, rotated.ClientSecret, "", ""); w.Code != http.StatusOK {
		t.Fatalf("new secret status = %d: %s", w.Code, w.Body.String())
	}

	// 停用客户端：不能再换 token。
	patchBody := strings.NewReader(`{"disabled":true}`)
	pr := httptest.NewRequest(http.MethodPatch, "/admin/clients/"+clientID, patchBody)
	pr.Header.Set("Content-Type", "application/json")
	pr.Header.Set("X-Admin-Token", "test-admin-token")
	pw := httptest.NewRecorder()
	mux.ServeHTTP(pw, pr)
	if pw.Code != http.StatusNoContent {
		t.Fatalf("patch client = %d: %s", pw.Code, pw.Body.String())
	}
	if w = postClientCredentials(t, h, clientID, rotated.ClientSecret, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("disabled client status = %d, want 401", w.Code)
	}
}

func TestClientRegistrationServiceValidation(t *testing.T) {
	h, st := newOIDCTestHandler(t)

	// client_credentials 必须登记 audience。
	body := serviceClientBody()
	delete(body, "audiences")
	if _, _, w := registerServiceClient(t, st, h, body); w.Code != http.StatusBadRequest {
		t.Fatalf("missing audiences = %d: %s", w.Code, w.Body.String())
	}

	// 公共客户端不允许 client_credentials。
	body = serviceClientBody()
	body["public"] = true
	if _, _, w := registerServiceClient(t, st, h, body); w.Code != http.StatusBadRequest {
		t.Fatalf("public client_credentials = %d: %s", w.Code, w.Body.String())
	}

	// 服务 scope 必须显式声明 client_credentials grant。
	body = map[string]any{
		"name":          "wrong-grant",
		"redirect_uris": []string{"https://example.com/callback"},
		"scopes":        []string{"pay:provider"},
	}
	if _, _, w := registerServiceClient(t, st, h, body); w.Code != http.StatusBadRequest {
		t.Fatalf("service scope without grant = %d: %s", w.Code, w.Body.String())
	}

	// 多 audience 时必须显式指定 audience。
	body = serviceClientBody()
	body["audiences"] = []string{"qtcloud-pay", "other-service"}
	clientID, secret, w := registerServiceClient(t, st, h, body)
	if w.Code != http.StatusCreated {
		t.Fatalf("multi-audience register = %d: %s", w.Code, w.Body.String())
	}
	if tw := postClientCredentials(t, h, clientID, secret, "", ""); tw.Code != http.StatusBadRequest || !strings.Contains(tw.Body.String(), "invalid_target") {
		t.Fatalf("multi audience without choice = %d: %s", tw.Code, tw.Body.String())
	}
	if tw := postClientCredentials(t, h, clientID, secret, "", "qtcloud-pay"); tw.Code != http.StatusOK {
		t.Fatalf("multi audience explicit = %d: %s", tw.Code, tw.Body.String())
	}
}
