package api

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

// newOIDCTestHandler 构造带一个启用账号与独立 issuer 的处理器。
func newOIDCTestHandler(t *testing.T) (*AuthHandler, *mockStorer) {
	t.Helper()
	hash, err := hashPassword("secret1")
	if err != nil {
		t.Fatal(err)
	}
	st := &mockStorer{users: []model.User{{
		ID:            "u1",
		Username:      "alice",
		Email:         "alice@example.com",
		EmailVerified: true,
		Phone:         "13800138000",
		PhoneVerified: true,
		Nickname:      "Alice",
		PasswordHash:  hash,
		RoleID:        "",
		IsActive:      true,
		CreatedAt:     "2026-12-01T00:00:00Z",
		UpdatedAt:     "2026-12-02T00:00:00Z",
	}}}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()
	h.SetIssuer("https://idp.test")
	h.SetCookieSecure(false)
	return h, st
}

// registerClient 通过管理端点登记一个客户端，返回 client_id / client_secret。
func registerClient(t *testing.T, st *mockStorer, h *AuthHandler, public bool) (string, string) {
	t.Helper()
	admin := NewAdminHandler(st, h, "test-admin-token")
	mux := http.NewServeMux()
	admin.registerClientRoutes(mux)
	body := map[string]any{
		"name":          "gitea",
		"redirect_uris": []string{"https://git.example.com/user/oauth2/qtcloud/callback"},
		"scopes":        []string{"openid", "profile", "email"},
		"public":        public,
	}
	data, _ := json.Marshal(body)
	r := httptest.NewRequest("POST", "/admin/clients", strings.NewReader(string(data)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Admin-Token", "test-admin-token")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("register client = %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ClientID == "" {
		t.Fatal("client_id is empty")
	}
	if !public && resp.ClientSecret == "" {
		t.Fatal("confidential client should receive client_secret once")
	}
	return resp.ClientID, resp.ClientSecret
}

type oidcFlowInput struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scope        string
	State        string
	Nonce        string
	Verifier     string
	Public       bool
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func authorizeQuery(in oidcFlowInput) url.Values {
	q := url.Values{
		"response_type": {"code"},
		"client_id":     {in.ClientID},
		"redirect_uri":  {in.RedirectURI},
		"scope":         {in.Scope},
		"state":         {in.State},
		"nonce":         {in.Nonce},
	}
	if in.Verifier != "" {
		q.Set("code_challenge", pkceChallenge(in.Verifier))
		q.Set("code_challenge_method", "S256")
	}
	return q
}

// browserAuthorize 模拟浏览器完成「未登录 → 登录表单 → 回到 authorize → 拿到 code」。
func browserAuthorize(t *testing.T, h *AuthHandler, in oidcFlowInput) (code, ssoCookie string) {
	t.Helper()
	q := authorizeQuery(in)

	r := httptest.NewRequest("GET", "/oauth/authorize?"+q.Encode(), nil)
	w := httptest.NewRecorder()
	h.Authorize(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("authorize login page = %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "量潮身份云") {
		t.Fatalf("login page html missing: %s", w.Body.String())
	}
	csrf := ""
	for _, c := range w.Result().Cookies() {
		if c.Name == loginCSRFName {
			csrf = c.Value
		}
	}
	if csrf == "" {
		t.Fatal("login csrf cookie missing")
	}

	form := url.Values{
		"response_type": {"code"},
		"client_id":     {in.ClientID},
		"redirect_uri":  {in.RedirectURI},
		"scope":         {in.Scope},
		"state":         {in.State},
		"nonce":         {in.Nonce},
		"username":      {"alice"},
		"password":      {"secret1"},
		"csrf_token":    {csrf},
	}
	if in.Verifier != "" {
		form.Set("code_challenge", pkceChallenge(in.Verifier))
		form.Set("code_challenge_method", "S256")
	}
	lr := httptest.NewRequest("POST", "/oauth/authorize", strings.NewReader(form.Encode()))
	lr.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	lr.AddCookie(&http.Cookie{Name: loginCSRFName, Value: csrf})
	lw := httptest.NewRecorder()
	h.Authorize(lw, lr)
	if lw.Code != http.StatusSeeOther {
		t.Fatalf("login submit = %d: %s", lw.Code, lw.Body.String())
	}
	for _, c := range lw.Result().Cookies() {
		if c.Name == ssoCookieName {
			ssoCookie = c.Value
		}
	}
	if ssoCookie == "" {
		t.Fatal("sso cookie missing after login")
	}

	ar := httptest.NewRequest("GET", "/oauth/authorize?"+q.Encode(), nil)
	ar.AddCookie(&http.Cookie{Name: ssoCookieName, Value: ssoCookie})
	aw := httptest.NewRecorder()
	h.Authorize(aw, ar)
	if aw.Code != http.StatusFound {
		t.Fatalf("authorize after login = %d: %s", aw.Code, aw.Body.String())
	}
	loc, err := url.Parse(aw.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if loc.String() == "" || !strings.HasPrefix(loc.String(), in.RedirectURI) {
		t.Fatalf("redirect location = %q", loc.String())
	}
	if got := loc.Query().Get("state"); got != in.State {
		t.Errorf("state = %q, want %q", got, in.State)
	}
	code = loc.Query().Get("code")
	if code == "" {
		t.Fatalf("code missing in redirect: %s", loc.String())
	}
	return code, ssoCookie
}

func exchangeCode(t *testing.T, h *AuthHandler, in oidcFlowInput, code, verifier, clientSecret string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {in.RedirectURI},
		"client_id":    {in.ClientID},
	}
	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}
	if verifier != "" {
		form.Set("code_verifier", verifier)
	}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)
	return w
}

func TestOIDCDiscoveryAndJWKS(t *testing.T) {
	h, _ := newOIDCTestHandler(t)

	r := httptest.NewRequest("GET", "/.well-known/openid-configuration", nil)
	w := httptest.NewRecorder()
	h.Discovery(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("discovery = %d", w.Code)
	}
	var doc map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["issuer"] != "https://idp.test" {
		t.Errorf("issuer = %v", doc["issuer"])
	}
	if doc["authorization_endpoint"] != "https://idp.test/oauth/authorize" {
		t.Errorf("authorization_endpoint = %v", doc["authorization_endpoint"])
	}
	if doc["token_endpoint"] != "https://idp.test/oauth/token" {
		t.Errorf("token_endpoint = %v", doc["token_endpoint"])
	}
	if doc["jwks_uri"] != "https://idp.test/jwks" {
		t.Errorf("jwks_uri = %v", doc["jwks_uri"])
	}
	methods, _ := doc["code_challenge_methods_supported"].([]any)
	if len(methods) != 1 || methods[0] != "S256" {
		t.Errorf("code_challenge_methods_supported = %v", doc["code_challenge_methods_supported"])
	}

	jr := httptest.NewRequest("GET", "/jwks", nil)
	jw := httptest.NewRecorder()
	h.JWKS(jw, jr)
	if jw.Code != http.StatusOK {
		t.Fatalf("jwks = %d", jw.Code)
	}
	var keys struct {
		Keys []jwk `json:"keys"`
	}
	if err := json.Unmarshal(jw.Body.Bytes(), &keys); err != nil {
		t.Fatal(err)
	}
	if len(keys.Keys) != 1 {
		t.Fatalf("jwks keys = %d", len(keys.Keys))
	}
	k := keys.Keys[0]
	if k.Kid != h.kid || k.Alg != "RS256" || k.Kty != "RSA" || k.N == "" || k.E == "" {
		t.Errorf("jwk = %+v, want kid %s", k, h.kid)
	}
}

func TestOIDCAuthorizationCodeFlowWithPKCE(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret := registerClient(t, st, h, false)
	verifier := strings.Repeat("v", 64)
	in := oidcFlowInput{
		ClientID:     clientID,
		ClientSecret: secret,
		RedirectURI:  "https://git.example.com/user/oauth2/qtcloud/callback",
		Scope:        "openid profile email",
		State:        "state-123",
		Nonce:        "nonce-456",
		Verifier:     verifier,
	}

	code, _ := browserAuthorize(t, h, in)
	w := exchangeCode(t, h, in, code, verifier, secret)
	if w.Code != http.StatusOK {
		t.Fatalf("token = %d: %s", w.Code, w.Body.String())
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
	var resp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
		Scope       string `json:"scope"`
		IDToken     string `json:"id_token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.AccessToken == "" || resp.IDToken == "" || resp.TokenType != "Bearer" {
		t.Fatalf("token response incomplete: %+v", resp)
	}
	if resp.Scope != "openid profile email" {
		t.Errorf("scope = %q", resp.Scope)
	}

	// 用 JWKS 的 n/e 重建公钥验签 id_token，确认客户端按发现文档能独立验签。
	jw := httptest.NewRecorder()
	h.JWKS(jw, httptest.NewRequest("GET", "/jwks", nil))
	var keys struct {
		Keys []jwk `json:"keys"`
	}
	_ = json.Unmarshal(jw.Body.Bytes(), &keys)
	nBytes, err := base64.RawURLEncoding.DecodeString(keys.Keys[0].N)
	if err != nil {
		t.Fatal(err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(keys.Keys[0].E)
	if err != nil {
		t.Fatal(err)
	}
	pub := h.key.PublicKey
	pub.N = new(big.Int).SetBytes(nBytes)
	pub.E = int(new(big.Int).SetBytes(eBytes).Int64())

	parsed, err := jwt.Parse(resp.IDToken, func(tok *jwt.Token) (any, error) {
		if tok.Header["kid"] != h.kid {
			t.Errorf("id_token kid = %v, want %s", tok.Header["kid"], h.kid)
		}
		return &pub, nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("verify id_token: %v", err)
	}
	claims := parsed.Claims.(jwt.MapClaims)
	for k, want := range map[string]any{
		"iss":                "https://idp.test",
		"sub":                "u1",
		"aud":                clientID,
		"nonce":              "nonce-456",
		"email":              "alice@example.com",
		"preferred_username": "alice",
		"name":               "Alice",
	} {
		if got := claims[k]; got != want {
			t.Errorf("id_token %s = %v, want %v", k, got, want)
		}
	}

	// 授权码一次性：重放返回 400 invalid_grant。
	replay := exchangeCode(t, h, in, code, verifier, secret)
	if replay.Code != http.StatusBadRequest || !strings.Contains(replay.Body.String(), "invalid_grant") {
		t.Fatalf("code replay = %d: %s", replay.Code, replay.Body.String())
	}

	// 用拿到的 access_token 调 /userinfo 仍可用。
	ur := httptest.NewRequest("GET", "/userinfo", nil)
	ur.Header.Set("Authorization", "Bearer "+resp.AccessToken)
	uw := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.UserInfo)).ServeHTTP(uw, ur)
	if uw.Code != http.StatusOK {
		t.Fatalf("userinfo = %d: %s", uw.Code, uw.Body.String())
	}
	if !strings.Contains(uw.Body.String(), "preferred_username") {
		t.Errorf("userinfo should expose standard claims: %s", uw.Body.String())
	}
}

func TestOIDCConfidentialClientWithoutPKCE(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret := registerClient(t, st, h, false)
	in := oidcFlowInput{
		ClientID:     clientID,
		ClientSecret: secret,
		RedirectURI:  "https://git.example.com/user/oauth2/qtcloud/callback",
		Scope:        "openid profile email",
		State:        "s",
		Nonce:        "n",
	}
	code, _ := browserAuthorize(t, h, in)
	w := exchangeCode(t, h, in, code, "", secret)
	if w.Code != http.StatusOK {
		t.Fatalf("confidential client without PKCE = %d: %s", w.Code, w.Body.String())
	}
}

func TestOIDCPublicClientRequiresPKCE(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, _ := registerClient(t, st, h, true)
	in := oidcFlowInput{
		ClientID:    clientID,
		RedirectURI: "https://git.example.com/user/oauth2/qtcloud/callback",
		Scope:       "openid",
		State:       "s",
	}
	q := authorizeQuery(in)
	r := httptest.NewRequest("GET", "/oauth/authorize?"+q.Encode(), nil)
	w := httptest.NewRecorder()
	h.Authorize(w, r)
	if w.Code != http.StatusFound {
		t.Fatalf("authorize public without PKCE = %d: %s", w.Code, w.Body.String())
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	if loc.Query().Get("error") != "invalid_request" {
		t.Fatalf("redirect = %s", loc.String())
	}

	// 带 S256 才能走完流程；兑换时缺少 verifier 返回 invalid_grant。
	in.Verifier = strings.Repeat("x", 64)
	code, _ := browserAuthorize(t, h, in)
	missing := exchangeCode(t, h, in, code, "", "")
	if missing.Code != http.StatusBadRequest || !strings.Contains(missing.Body.String(), "invalid_grant") {
		t.Fatalf("public client without verifier = %d: %s", missing.Code, missing.Body.String())
	}
	ok := exchangeCode(t, h, in, code, in.Verifier, "")
	if ok.Code != http.StatusOK {
		t.Fatalf("public client with S256 = %d: %s", ok.Code, ok.Body.String())
	}
}

func TestOIDCTokenRejectsBadClientAndVerifier(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret := registerClient(t, st, h, false)
	verifier := strings.Repeat("y", 64)
	in := oidcFlowInput{
		ClientID:     clientID,
		ClientSecret: secret,
		RedirectURI:  "https://git.example.com/user/oauth2/qtcloud/callback",
		Scope:        "openid",
		State:        "s",
		Verifier:     verifier,
	}
	code, _ := browserAuthorize(t, h, in)

	badSecret := exchangeCode(t, h, in, code, verifier, "wrong-secret")
	if badSecret.Code != http.StatusUnauthorized || !strings.Contains(badSecret.Body.String(), "invalid_client") {
		t.Fatalf("bad secret = %d: %s", badSecret.Code, badSecret.Body.String())
	}
	if got := badSecret.Header().Get("WWW-Authenticate"); !strings.HasPrefix(got, "Basic ") {
		t.Errorf("WWW-Authenticate = %q", got)
	}

	badVerifier := exchangeCode(t, h, in, code, strings.Repeat("z", 64), secret)
	if badVerifier.Code != http.StatusBadRequest || !strings.Contains(badVerifier.Body.String(), "invalid_grant") {
		t.Fatalf("bad verifier = %d: %s", badVerifier.Code, badVerifier.Body.String())
	}

	// 正确凭证仍可兑换（失败校验不消费授权码）。
	ok := exchangeCode(t, h, in, code, verifier, secret)
	if ok.Code != http.StatusOK {
		t.Fatalf("valid exchange = %d: %s", ok.Code, ok.Body.String())
	}
}

func TestOIDCAuthorizeRejectsUnregisteredRedirect(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, _ := registerClient(t, st, h, false)
	q := url.Values{
		"response_type": {"code"},
		"client_id":     {clientID},
		"redirect_uri":  {"https://evil.example/cb"},
		"scope":         {"openid"},
	}
	r := httptest.NewRequest("GET", "/oauth/authorize?"+q.Encode(), nil)
	w := httptest.NewRecorder()
	h.Authorize(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unregistered redirect = %d: %s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); loc != "" {
		t.Errorf("must not redirect to unregistered URI, got %q", loc)
	}
}

func TestOIDCTokenRejectsDisabledUser(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	clientID, secret := registerClient(t, st, h, false)
	in := oidcFlowInput{
		ClientID:     clientID,
		ClientSecret: secret,
		RedirectURI:  "https://git.example.com/user/oauth2/qtcloud/callback",
		Scope:        "openid",
		State:        "s",
		Nonce:        "n",
	}
	code, _ := browserAuthorize(t, h, in)
	st.users[0].IsActive = false
	w := exchangeCode(t, h, in, code, "", secret)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_grant") {
		t.Fatalf("disabled user = %d: %s", w.Code, w.Body.String())
	}
}

func TestOIDCClientRegistrationListHidesSecret(t *testing.T) {
	h, st := newOIDCTestHandler(t)
	registerClient(t, st, h, false)
	admin := NewAdminHandler(st, h, "test-admin-token")
	mux := http.NewServeMux()
	admin.registerClientRoutes(mux)
	r := httptest.NewRequest("GET", "/admin/clients", nil)
	r.Header.Set("X-Admin-Token", "test-admin-token")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("list clients = %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("list must not expose secret: %s", w.Body.String())
	}
}
