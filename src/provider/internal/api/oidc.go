package api

// OpenID Connect / OAuth 2.0 授权码流程。
//
// 端点：
//   GET  /oauth/authorize                  浏览器授权入口（未登录时渲染登录页）
//   POST /oauth/authorize                  登录表单提交（与 GET 同路径，保留网关前缀）
//   POST /oauth/token (authorization_code) 授权码 + PKCE 换令牌与 id_token
//   GET  /.well-known/openid-configuration 发现文档
//   GET  /jwks（别名 /keys）               RSA 公钥（RS256）
//
// 登录态使用独立的 SSO 会话 Cookie（qtcloud_sso），会话只存哈希；授权码一次性、
// 只存哈希；id_token 与 access_token 共用环境注入的 RS256 私钥。

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

const (
	defaultOIDCIssuer = "https://api.quanttide.com/qtcloud-auth"
	ssoCookieName     = "qtcloud_sso"
	loginCSRFName     = "qtcloud_login_csrf"

	sessionTTL   = 24 * time.Hour
	authCodeTTL  = 10 * time.Minute
	idTokenTTL   = time.Hour
	oidcTokenTTL = 7 * 24 * time.Hour
)

var errInvalidCredentials = errors.New("invalid credentials")

// issuerURL 返回注册的 issuer（不带末尾斜杠）。
func (h *AuthHandler) issuerURL() string {
	if h.issuer != "" {
		return h.issuer
	}
	return defaultOIDCIssuer
}

func (h *AuthHandler) endpointURL(path string) string {
	return h.issuerURL() + path
}

// hashToken 计算令牌/授权码的 sha256 十六进制哈希；库里只存它。
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ── JWKS ──

type jwk struct {
	Kty string `json:"kty"`
	Use string `json:"use,omitempty"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// rsaKeyID 按 RFC 7638 计算 RSA 公钥的 JWK thumbprint，作为稳定 kid。
func rsaKeyID(pub *rsa.PublicKey) string {
	n := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())
	thumbprint := fmt.Sprintf(`{"e":"%s","kty":"RSA","n":"%s"}`, e, n)
	sum := sha256.Sum256([]byte(thumbprint))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (h *AuthHandler) jwks() []jwk {
	pub := &h.key.PublicKey
	return []jwk{{
		Kty: "RSA",
		Use: "sig",
		Alg: "RS256",
		Kid: h.kid,
		N:   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}}
}

// JWKS GET /jwks（别名 /keys）：发布 RS256 验签公钥。
func (h *AuthHandler) JWKS(w http.ResponseWriter, _ *http.Request) {
	if h.kid == "" {
		h.kid = rsaKeyID(&h.key.PublicKey)
	}
	w.Header().Set("Cache-Control", "public, max-age=600")
	WriteJSON(w, map[string]any{"keys": h.jwks()}, http.StatusOK)
}

// Discovery GET /.well-known/openid-configuration：OIDC 发现文档。
func (h *AuthHandler) Discovery(w http.ResponseWriter, _ *http.Request) {
	doc := map[string]any{
		"issuer":                                h.issuerURL(),
		"authorization_endpoint":                h.endpointURL("/oauth/authorize"),
		"token_endpoint":                        h.endpointURL("/oauth/token"),
		"userinfo_endpoint":                     h.endpointURL("/userinfo"),
		"jwks_uri":                              h.endpointURL("/jwks"),
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "client_credentials", "refresh_token", "password"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"code_challenge_methods_supported":      []string{"S256"},
		"scopes_supported":                      []string{"openid", "profile", "email", "phone"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_post", "client_secret_basic", "none"},
		"claims_supported": []string{
			"sub", "iss", "aud", "exp", "iat", "nonce", "email", "email_verified",
			"preferred_username", "name", "nickname", "picture",
			"phone_number", "phone_number_verified", "updated_at",
		},
	}
	WriteJSON(w, doc, http.StatusOK)
}

// ── 授权端点 ──

type authorizeParams struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	Scope               string
	State               string
	Nonce               string
	CodeChallenge       string
	CodeChallengeMethod string
}

func parseAuthorizeParams(r *http.Request) authorizeParams {
	return authorizeParams{
		ResponseType:        r.Form.Get("response_type"),
		ClientID:            r.Form.Get("client_id"),
		RedirectURI:         r.Form.Get("redirect_uri"),
		Scope:               r.Form.Get("scope"),
		State:               r.Form.Get("state"),
		Nonce:               r.Form.Get("nonce"),
		CodeChallenge:       r.Form.Get("code_challenge"),
		CodeChallengeMethod: r.Form.Get("code_challenge_method"),
	}
}

func (p authorizeParams) values() url.Values {
	v := url.Values{}
	set := func(k, val string) {
		if val != "" {
			v.Set(k, val)
		}
	}
	set("response_type", p.ResponseType)
	set("client_id", p.ClientID)
	set("redirect_uri", p.RedirectURI)
	set("scope", p.Scope)
	set("state", p.State)
	set("nonce", p.Nonce)
	set("code_challenge", p.CodeChallenge)
	set("code_challenge_method", p.CodeChallengeMethod)
	return v
}

// Authorize GET/POST /oauth/authorize：校验授权请求，登录后签发授权码并 302 回跳。
func (h *AuthHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		WriteOAuthError(w, "invalid_request", "cannot parse request", http.StatusBadRequest)
		return
	}
	p := parseAuthorizeParams(r)

	// 本端点的登录表单 POST：带 csrf_token 且带账号密码字段。
	if r.Method == http.MethodPost && r.PostForm.Get("csrf_token") != "" {
		h.handleAuthorizeLogin(w, r, p)
		return
	}

	client, err := h.findOAuthClient(p.ClientID)
	if err != nil {
		slog.Error("authorize: find client", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if client == nil {
		WriteOAuthError(w, "invalid_request", "unknown client_id", http.StatusBadRequest)
		return
	}
	if client.Disabled {
		WriteOAuthError(w, "unauthorized_client", "client is disabled", http.StatusBadRequest)
		return
	}
	if !containsString(client.RedirectURIs, p.RedirectURI) {
		// 重定向地址不可信：绝不回跳，直接报错。
		WriteOAuthError(w, "invalid_request", "redirect_uri is not registered for this client", http.StatusBadRequest)
		return
	}
	if !clientAllowsGrant(client, GrantAuthorizationCode) {
		h.redirectAuthorizeError(w, r, p, "unauthorized_client", "authorization_code grant is not allowed for this client")
		return
	}
	if p.ResponseType != "code" {
		h.redirectAuthorizeError(w, r, p, "unsupported_response_type", "only response_type=code is supported")
		return
	}
	if strings.TrimSpace(p.Scope) == "" {
		p.Scope = strings.Join(client.Scopes, " ")
	}
	if !scopeAllowed(p.Scope, client.Scopes) {
		h.redirectAuthorizeError(w, r, p, "invalid_scope", "requested scope is not allowed for this client")
		return
	}
	if errCode, desc := validatePKCE(p, client.Public); errCode != "" {
		h.redirectAuthorizeError(w, r, p, errCode, desc)
		return
	}

	user, err := h.currentSessionUser(r)
	if err != nil {
		slog.Error("authorize: load session", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		h.renderLoginPage(w, r, p, http.StatusOK, "")
		return
	}

	code, err := h.issueAuthorizationCode(p, client.ID, user.ID)
	if err != nil {
		slog.Error("authorize: issue code", "error", err)
		WriteOAuthError(w, "server_error", "failed to issue authorization code", http.StatusInternalServerError)
		return
	}
	h.redirectAuthorizeSuccess(w, p, code)
}

func validatePKCE(p authorizeParams, public bool) (errCode, desc string) {
	if p.CodeChallenge == "" {
		if public {
			return "invalid_request", "code_challenge is required for public clients"
		}
		return "", ""
	}
	method := p.CodeChallengeMethod
	if method == "" {
		method = "plain"
	}
	if method != "S256" {
		return "invalid_request", "code_challenge_method must be S256"
	}
	if len(p.CodeChallenge) < 43 || len(p.CodeChallenge) > 128 || !isPKCECharset(p.CodeChallenge) {
		return "invalid_request", "invalid code_challenge"
	}
	return "", ""
}

func isPKCECharset(s string) bool {
	for _, c := range s {
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '.' || c == '_' || c == '~' {
			continue
		}
		return false
	}
	return true
}

func verifyPKCEChallenge(challenge, method, verifier string) bool {
	if challenge == "" {
		return true
	}
	if len(verifier) < 43 || len(verifier) > 128 || !isPKCECharset(verifier) {
		return false
	}
	if method == "" {
		method = "plain"
	}
	if method != "S256" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	got := base64.RawURLEncoding.EncodeToString(sum[:])
	return strings.TrimRight(got, "=") == strings.TrimRight(challenge, "=")
}

func containsString(list []string, want string) bool {
	if want == "" {
		return false
	}
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func (h *AuthHandler) redirectAuthorizeError(w http.ResponseWriter, r *http.Request, p authorizeParams, errCode, desc string) {
	u, err := url.Parse(p.RedirectURI)
	if err != nil {
		WriteOAuthError(w, errCode, desc, http.StatusBadRequest)
		return
	}
	q := u.Query()
	q.Set("error", errCode)
	if desc != "" {
		q.Set("error_description", desc)
	}
	if p.State != "" {
		q.Set("state", p.State)
	}
	u.RawQuery = q.Encode()
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (h *AuthHandler) redirectAuthorizeSuccess(w http.ResponseWriter, p authorizeParams, code string) {
	u, err := url.Parse(p.RedirectURI)
	if err != nil {
		WriteOAuthError(w, "server_error", "invalid redirect_uri", http.StatusInternalServerError)
		return
	}
	q := u.Query()
	q.Set("code", code)
	if p.State != "" {
		q.Set("state", p.State)
	}
	u.RawQuery = q.Encode()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Location", u.String())
	w.WriteHeader(http.StatusFound)
}

// ── 登录表单与 SSO 会话 ──

func (h *AuthHandler) handleAuthorizeLogin(w http.ResponseWriter, r *http.Request, p authorizeParams) {
	csrfCookie, err := r.Cookie(loginCSRFName)
	if err != nil || csrfCookie.Value == "" || csrfCookie.Value != r.PostForm.Get("csrf_token") {
		WriteOAuthError(w, "invalid_request", "invalid login form token", http.StatusBadRequest)
		return
	}
	login := strings.TrimSpace(r.PostForm.Get("username"))
	password := r.PostForm.Get("password")
	if login == "" || password == "" {
		h.renderLoginPage(w, r, p, http.StatusOK, "请输入账号和密码")
		return
	}
	user, err := h.authenticatePassword(login, password)
	if err != nil {
		if errors.Is(err, errInvalidCredentials) {
			h.renderLoginPage(w, r, p, http.StatusUnauthorized, "账号或密码错误")
			return
		}
		slog.Error("authorize login: authenticate", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if err := h.createSession(w, r, user.ID); err != nil {
		slog.Error("authorize login: create session", "error", err)
		WriteOAuthError(w, "server_error", "failed to create session", http.StatusInternalServerError)
		return
	}
	// 清除登录 CSRF Cookie，然后回到同一路径的授权请求（保留网关前缀）。
	http.SetCookie(w, &http.Cookie{
		Name: loginCSRFName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: h.cookieSecure(r), SameSite: http.SameSiteLaxMode,
	})
	// 回到授权端点时必须用对外 issuer 拼 URL：反向代理/网关可能剥掉了路径前缀，
	// r.URL.Path 在容器里只剩 /oauth/authorize，不能直接写进浏览器的 Location。
	dest := h.endpointURL("/oauth/authorize")
	if q := p.values().Encode(); q != "" {
		dest += "?" + q
	}
	w.Header().Set("Location", dest)
	w.WriteHeader(http.StatusSeeOther)
}

func (h *AuthHandler) authenticatePassword(login, password string) (*model.User, error) {
	user, err := h.findUserByLogin(login)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errInvalidCredentials
	}
	// 锁定期间直接拒绝，不做 Argon2id 校验；对外不泄露锁定状态。
	if h.loginLocked(user.ID) {
		slog.Warn("login rejected: account locked", "user_id", user.ID)
		return nil, errInvalidCredentials
	}
	if !verifyPassword(password, user.PasswordHash) {
		h.recordLoginFailure(user.ID)
		return nil, errInvalidCredentials
	}
	h.clearLoginFailures(user.ID)
	if !user.IsActive {
		slog.Warn("login rejected: account disabled", "user_id", user.ID)
		return nil, errInvalidCredentials
	}
	return user, nil
}

func (h *AuthHandler) cookieSecure(r *http.Request) bool {
	if h.cookieSecureOverride != nil {
		return *h.cookieSecureOverride
	}
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		return true
	}
	if !strings.HasPrefix(h.issuerURL(), "https://") {
		return false
	}
	host := r.Host
	if i := strings.IndexByte(host, ':'); i >= 0 {
		host = host[:i]
	}
	return host != "localhost" && host != "127.0.0.1" && host != "::1"
}

func (h *AuthHandler) createSession(w http.ResponseWriter, r *http.Request, userID string) error {
	token, err := randomCode(32)
	if err != nil {
		return err
	}
	now := time.Now()
	session := model.LoginSession{
		TokenHash: hashToken(token),
		UserID:    userID,
		ExpiresAt: now.Add(sessionTTL),
		CreatedAt: now,
	}
	h.cleanupExpiredSessions()
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	if _, err := h.store.Create(colSessions, data); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     ssoCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL / time.Second),
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   h.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (h *AuthHandler) currentSessionUser(r *http.Request) (*model.User, error) {
	cookie, err := r.Cookie(ssoCookieName)
	if err != nil || cookie.Value == "" {
		return nil, nil
	}
	data, err := h.store.List(colSessions)
	if err != nil {
		return nil, err
	}
	var sessions []model.LoginSession
	if err := json.Unmarshal(data, &sessions); err != nil {
		return nil, err
	}
	want := hashToken(cookie.Value)
	now := time.Now()
	for i := range sessions {
		s := &sessions[i]
		if s.TokenHash == want && now.Before(s.ExpiresAt) {
			return h.loadActiveUser(s.UserID)
		}
	}
	return nil, nil
}

func (h *AuthHandler) cleanupExpiredSessions() {
	data, err := h.store.List(colSessions)
	if err != nil {
		return
	}
	var sessions []model.LoginSession
	if err := json.Unmarshal(data, &sessions); err != nil {
		return
	}
	now := time.Now()
	for i := range sessions {
		if now.After(sessions[i].ExpiresAt) {
			_ = h.store.Delete(colSessions, sessions[i].ID)
		}
	}
}

func (h *AuthHandler) cleanupExpiredOAuthCodes() {
	data, err := h.store.List(colOAuthCodes)
	if err != nil {
		return
	}
	var codes []model.OAuthCode
	if err := json.Unmarshal(data, &codes); err != nil {
		return
	}
	now := time.Now()
	for i := range codes {
		if now.After(codes[i].ExpiresAt) {
			_ = h.store.Delete(colOAuthCodes, codes[i].ID)
		}
	}
}

func (h *AuthHandler) issueAuthorizationCode(p authorizeParams, clientID, userID string) (string, error) {
	h.cleanupExpiredOAuthCodes()
	code, err := randomCode(32)
	if err != nil {
		return "", err
	}
	now := time.Now()
	record := model.OAuthCode{
		CodeHash:            hashToken(code),
		ClientID:            clientID,
		UserID:              userID,
		RedirectURI:         p.RedirectURI,
		Scope:               p.Scope,
		Nonce:               p.Nonce,
		CodeChallenge:       p.CodeChallenge,
		CodeChallengeMethod: p.CodeChallengeMethod,
		ExpiresAt:           now.Add(authCodeTTL),
		CreatedAt:           now,
	}
	data, err := json.Marshal(record)
	if err != nil {
		return "", err
	}
	if _, err := h.store.Create(colOAuthCodes, data); err != nil {
		return "", err
	}
	return code, nil
}

func (h *AuthHandler) findAuthorizationCode(code string) (*model.OAuthCode, error) {
	data, err := h.store.List(colOAuthCodes)
	if err != nil {
		return nil, err
	}
	var codes []model.OAuthCode
	if err := json.Unmarshal(data, &codes); err != nil {
		return nil, err
	}
	want := hashToken(code)
	for i := range codes {
		if codes[i].CodeHash == want {
			return &codes[i], nil
		}
	}
	return nil, nil
}

// ── 登录页 ──

type loginPageData struct {
	Params    authorizeParams
	CSRFToken string
	Error     string
}

var loginPageTemplate = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>登录 · 量潮身份云</title>
<style>
body{margin:0;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"PingFang SC","Microsoft YaHei",sans-serif;background:#f5f7fb;color:#1f2937;display:flex;min-height:100vh;align-items:center;justify-content:center}
.card{width:min(92vw,380px);background:#fff;border-radius:16px;box-shadow:0 10px 30px rgba(15,23,42,.08);padding:32px}
h1{font-size:20px;margin:0 0 6px}
p.sub{margin:0 0 22px;color:#6b7280;font-size:13px}
label{display:block;font-size:13px;margin:14px 0 6px;color:#374151}
input[type=text],input[type=password]{width:100%;box-sizing:border-box;padding:10px 12px;border:1px solid #d1d5db;border-radius:10px;font-size:14px;outline:none}
input:focus{border-color:#2563eb;box-shadow:0 0 0 3px rgba(37,99,235,.12)}
button{width:100%;margin-top:20px;padding:11px;border:0;border-radius:10px;background:#2563eb;color:#fff;font-size:15px;cursor:pointer}
button:disabled{opacity:.6;cursor:not-allowed}
.error{margin-top:14px;padding:10px 12px;border-radius:10px;background:#fef2f2;color:#b91c1c;font-size:13px}
.foot{margin-top:18px;color:#9ca3af;font-size:12px;text-align:center}
</style>
</head>
<body>
<div class="card">
  <h1>量潮身份云</h1>
  <p class="sub">登录后继续访问应用</p>
  <form method="post" action="" autocomplete="off">
    <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
    <input type="hidden" name="response_type" value="{{.Params.ResponseType}}">
    <input type="hidden" name="client_id" value="{{.Params.ClientID}}">
    <input type="hidden" name="redirect_uri" value="{{.Params.RedirectURI}}">
    <input type="hidden" name="scope" value="{{.Params.Scope}}">
    <input type="hidden" name="state" value="{{.Params.State}}">
    <input type="hidden" name="nonce" value="{{.Params.Nonce}}">
    <input type="hidden" name="code_challenge" value="{{.Params.CodeChallenge}}">
    <input type="hidden" name="code_challenge_method" value="{{.Params.CodeChallengeMethod}}">
    <label for="username">账号</label>
    <input id="username" name="username" type="text" placeholder="用户名 / 邮箱 / 手机号" autocomplete="username" autofocus>
    <label for="password">密码</label>
    <input id="password" name="password" type="password" placeholder="请输入密码" autocomplete="current-password">
    {{if .Error}}<div class="error" role="alert">{{.Error}}</div>{{end}}
    <button type="submit">登录</button>
  </form>
  <p class="foot">量潮身份云 · 统一登录</p>
</div>
</body>
</html>`))

func (h *AuthHandler) renderLoginPage(w http.ResponseWriter, r *http.Request, p authorizeParams, status int, errMsg string) {
	csrf := ""
	if c, err := r.Cookie(loginCSRFName); err == nil {
		csrf = c.Value
	}
	if csrf == "" {
		token, err := randomCode(24)
		if err != nil {
			WriteOAuthError(w, "server_error", "failed to create login form token", http.StatusInternalServerError)
			return
		}
		csrf = token
		http.SetCookie(w, &http.Cookie{
			Name: loginCSRFName, Value: csrf, Path: "/", MaxAge: 600,
			HttpOnly: true, Secure: h.cookieSecure(r), SameSite: http.SameSiteLaxMode,
		})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	if err := loginPageTemplate.Execute(w, loginPageData{Params: p, CSRFToken: csrf, Error: errMsg}); err != nil {
		slog.Error("render login page", "error", err)
	}
}

// ── Token 端点：authorization_code ──

// tokenAuthorizationCode 处理 grant_type=authorization_code：校验客户端、PKCE、授权码一次性，
// 签发 access_token 与（scope 含 openid 时）id_token。机密客户端可省略 PKCE，公共客户端必须带且只认 S256。
func (h *AuthHandler) tokenAuthorizationCode(w http.ResponseWriter, r *http.Request) {
	clientID, clientSecret, err := clientCredentialsFromRequest(r)
	if err != nil {
		WriteOAuthError(w, "invalid_request", err.Error(), http.StatusBadRequest)
		return
	}
	if clientID == "" {
		WriteOAuthError(w, "invalid_client", "client_id is required", http.StatusUnauthorized, `Basic realm="qtcloud-auth"`)
		return
	}
	client, err := h.findOAuthClient(clientID)
	if err != nil {
		slog.Error("token: find client", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if client == nil || client.Disabled || !verifyClientSecret(client, clientSecret) {
		WriteOAuthError(w, "invalid_client", "invalid client credentials", http.StatusUnauthorized, `Basic realm="qtcloud-auth"`)
		return
	}
	if !clientAllowsGrant(client, GrantAuthorizationCode) {
		WriteOAuthError(w, "unauthorized_client", "authorization_code grant is not allowed for this client", http.StatusBadRequest)
		return
	}

	code := r.FormValue("code")
	redirectURI := r.FormValue("redirect_uri")
	if code == "" || redirectURI == "" {
		WriteOAuthError(w, "invalid_request", "code and redirect_uri are required", http.StatusBadRequest)
		return
	}
	record, err := h.findAuthorizationCode(code)
	if err != nil {
		slog.Error("token: find code", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if record == nil || time.Now().After(record.ExpiresAt) {
		WriteOAuthError(w, "invalid_grant", "invalid or expired authorization code", http.StatusBadRequest)
		return
	}
	if record.ClientID != client.ID || record.RedirectURI != redirectURI {
		WriteOAuthError(w, "invalid_grant", "authorization code does not match client or redirect_uri", http.StatusBadRequest)
		return
	}
	verifier := r.FormValue("code_verifier")
	if record.CodeChallenge != "" {
		if verifier == "" {
			WriteOAuthError(w, "invalid_grant", "code_verifier is required", http.StatusBadRequest)
			return
		}
		if !verifyPKCEChallenge(record.CodeChallenge, record.CodeChallengeMethod, verifier) {
			WriteOAuthError(w, "invalid_grant", "invalid code_verifier", http.StatusBadRequest)
			return
		}
	} else if client.Public {
		WriteOAuthError(w, "invalid_grant", "PKCE is required for public clients", http.StatusBadRequest)
		return
	}

	// 授权码一次性：兑换前先消费，重放不再生效。
	if err := h.store.Delete(colOAuthCodes, record.ID); err != nil {
		slog.Error("token: consume code", "error", err)
		WriteOAuthError(w, "server_error", "failed to consume authorization code", http.StatusInternalServerError)
		return
	}

	user, err := h.loadActiveUser(record.UserID)
	if err != nil {
		slog.Error("token: load user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		WriteOAuthError(w, "invalid_grant", "user not found or disabled", http.StatusBadRequest)
		return
	}

	accessToken, err := h.issueOIDCAccessToken(user.ID, client.ID, record.Scope)
	if err != nil {
		slog.Error("token: sign access token", "error", err)
		WriteOAuthError(w, "server_error", "failed to issue access token", http.StatusInternalServerError)
		return
	}
	resp := map[string]any{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   int(oidcTokenTTL / time.Second),
	}
	if record.Scope != "" {
		resp["scope"] = record.Scope
	}
	if hasScope(record.Scope, "openid") {
		idToken, err := h.signIDToken(user, client.ID, record.Nonce)
		if err != nil {
			slog.Error("token: sign id_token", "error", err)
			WriteOAuthError(w, "server_error", "failed to issue id_token", http.StatusInternalServerError)
			return
		}
		resp["id_token"] = idToken
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	WriteJSON(w, resp, http.StatusOK)
}

func hasScope(scope, want string) bool {
	for _, s := range strings.Fields(scope) {
		if s == want {
			return true
		}
	}
	return false
}

func (h *AuthHandler) issueOIDCAccessToken(userID, clientID, scope string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"iss": h.issuerURL(),
		"aud": clientID,
		"iat": now.Unix(),
		"exp": now.Add(oidcTokenTTL).Unix(),
	}
	if scope != "" {
		claims["scope"] = scope
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if h.kid != "" {
		token.Header["kid"] = h.kid
	}
	return token.SignedString(h.key)
}

func (h *AuthHandler) signIDToken(user *model.User, clientID, nonce string) (string, error) {
	now := time.Now()
	name := user.Nickname
	if name == "" {
		name = user.Username
	}
	claims := jwt.MapClaims{
		"iss":                   h.issuerURL(),
		"sub":                   user.ID,
		"aud":                   clientID,
		"iat":                   now.Unix(),
		"exp":                   now.Add(idTokenTTL).Unix(),
		"preferred_username":    user.Username,
		"name":                  name,
		"nickname":              user.Nickname,
		"email":                 user.Email,
		"email_verified":        user.EmailVerified,
		"phone_number":          user.Phone,
		"phone_number_verified": user.PhoneVerified,
		"picture":               user.Avatar,
		"updated_at":            userUpdatedUnix(user, now),
	}
	if nonce != "" {
		claims["nonce"] = nonce
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if h.kid != "" {
		token.Header["kid"] = h.kid
	}
	return token.SignedString(h.key)
}

func userUpdatedUnix(user *model.User, fallback time.Time) int64 {
	if user.UpdatedAt == "" {
		return fallback.Unix()
	}
	if t, err := time.Parse(time.RFC3339, user.UpdatedAt); err == nil {
		return t.Unix()
	}
	return fallback.Unix()
}
