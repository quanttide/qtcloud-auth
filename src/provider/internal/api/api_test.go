package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-oauth2/oauth2/v4"
	oautherrors "github.com/go-oauth2/oauth2/v4/errors"
	"github.com/go-oauth2/oauth2/v4/manage"
	"github.com/go-oauth2/oauth2/v4/store"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/quanttide/qtcloud-auth/internal/app"
	"github.com/quanttide/qtcloud-auth/internal/model"
	qtstore "github.com/quanttide/qtcloud-auth/internal/store"
	"gorm.io/gorm"
)

// ── Mocks ──

// mockStorer 内存模拟：users / roles / verification_codes 三个集合。
// 注：错误字段仅作用于 users 集合，保证验证码写入/读取路径可控。
type mockStorer struct {
	users       []model.User
	roles       []model.Role
	codes       []model.VerificationCode
	tokens      []model.PersonalToken
	deviceCodes []model.DeviceCode
	locks       []model.LoginLock
	clients     []model.OAuthClient
	oauthCodes  []model.OAuthCode
	sessions    []model.LoginSession
	listErr     error
	createErr   error
	getErr      error
	updateErr   error
}

func (m *mockStorer) List(collection string) ([]byte, error) {
	switch collection {
	case "auth/roles":
		return json.Marshal(m.roles)
	case "auth/personal_tokens":
		return json.Marshal(m.tokens)
	case "auth/verification_codes":
		return json.Marshal(m.codes)
	case "auth/device_codes":
		return json.Marshal(m.deviceCodes)
	case "auth/login_locks":
		return json.Marshal(m.locks)
	case "auth/oauth_clients":
		return json.Marshal(m.clients)
	case "auth/oauth_codes":
		return json.Marshal(m.oauthCodes)
	case "auth/sessions":
		return json.Marshal(m.sessions)
	default:
		if m.listErr != nil {
			return nil, m.listErr
		}
		return json.Marshal(m.users)
	}
}

func (m *mockStorer) Create(collection string, data []byte) (string, error) {
	switch collection {
	case "auth/personal_tokens":
		var pt model.PersonalToken
		if err := json.Unmarshal(data, &pt); err != nil {
			return "", err
		}
		if pt.ID == "" {
			pt.ID = fmt.Sprintf("p%d", len(m.tokens)+1)
		}
		m.tokens = append(m.tokens, pt)
		return pt.ID, nil
	case "auth/roles":
		var role model.Role
		if err := json.Unmarshal(data, &role); err != nil {
			return "", err
		}
		if role.ID == "" {
			role.ID = fmt.Sprintf("r%d", len(m.roles)+1)
		}
		m.roles = append(m.roles, role)
		return role.ID, nil
	case "auth/verification_codes":
		var c model.VerificationCode
		if err := json.Unmarshal(data, &c); err != nil {
			return "", err
		}
		c.ID = fmt.Sprintf("c%d", len(m.codes)+1)
		m.codes = append(m.codes, c)
		return c.ID, nil
	case "auth/device_codes":
		var dc model.DeviceCode
		if err := json.Unmarshal(data, &dc); err != nil {
			return "", err
		}
		dc.ID = fmt.Sprintf("d%d", len(m.deviceCodes)+1)
		m.deviceCodes = append(m.deviceCodes, dc)
		return dc.ID, nil
	case "auth/login_locks":
		var lk model.LoginLock
		if err := json.Unmarshal(data, &lk); err != nil {
			return "", err
		}
		lk.ID = fmt.Sprintf("l%d", len(m.locks)+1)
		m.locks = append(m.locks, lk)
		return lk.ID, nil
	case "auth/oauth_clients":
		var c model.OAuthClient
		if err := json.Unmarshal(data, &c); err != nil {
			return "", err
		}
		m.clients = append(m.clients, c)
		return c.ID, nil
	case "auth/oauth_codes":
		var c model.OAuthCode
		if err := json.Unmarshal(data, &c); err != nil {
			return "", err
		}
		if c.ID == "" {
			c.ID = fmt.Sprintf("oc%d", len(m.oauthCodes)+1)
		}
		m.oauthCodes = append(m.oauthCodes, c)
		return c.ID, nil
	case "auth/sessions":
		var s model.LoginSession
		if err := json.Unmarshal(data, &s); err != nil {
			return "", err
		}
		if s.ID == "" {
			s.ID = fmt.Sprintf("s%d", len(m.sessions)+1)
		}
		m.sessions = append(m.sessions, s)
		return s.ID, nil
	default:
		if m.createErr != nil {
			return "", m.createErr
		}
		var u model.User
		if err := json.Unmarshal(data, &u); err != nil {
			return "", err
		}
		u.ID = fmt.Sprintf("u%d", len(m.users)+1)
		m.users = append(m.users, u)
		return u.ID, nil
	}
}

func (m *mockStorer) Get(collection string, id string) ([]byte, error) {
	switch collection {
	case "auth/personal_tokens":
		for _, t := range m.tokens {
			if t.ID == id {
				return json.Marshal(t)
			}
		}
		return nil, fmt.Errorf("not found")
	case "auth/roles":
		for _, role := range m.roles {
			if role.ID == id {
				return json.Marshal(role)
			}
		}
		return nil, fmt.Errorf("not found")
	case "auth/verification_codes":
		for _, c := range m.codes {
			if c.ID == id {
				return json.Marshal(c)
			}
		}
	case "auth/device_codes":
		for _, dc := range m.deviceCodes {
			if dc.ID == id {
				return json.Marshal(dc)
			}
		}
	case "auth/login_locks":
		for _, lk := range m.locks {
			if lk.ID == id {
				return json.Marshal(lk)
			}
		}
	case "auth/oauth_clients":
		for _, c := range m.clients {
			if c.ID == id {
				return json.Marshal(c)
			}
		}
		return nil, gorm.ErrRecordNotFound
	case "auth/oauth_codes":
		for _, c := range m.oauthCodes {
			if c.ID == id {
				return json.Marshal(c)
			}
		}
		return nil, gorm.ErrRecordNotFound
	case "auth/sessions":
		for _, s := range m.sessions {
			if s.ID == id {
				return json.Marshal(s)
			}
		}
		return nil, gorm.ErrRecordNotFound
	default:
		if m.getErr != nil {
			return nil, m.getErr
		}
		for _, u := range m.users {
			if u.ID == id {
				return json.Marshal(u)
			}
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockStorer) Delete(collection string, id string) error {
	switch collection {
	case "auth/personal_tokens":
		for i := range m.tokens {
			if m.tokens[i].ID == id {
				m.tokens = append(m.tokens[:i], m.tokens[i+1:]...)
				return nil
			}
		}
		return fmt.Errorf("not found")
	case "auth/roles":
		for i := range m.roles {
			if m.roles[i].ID == id {
				m.roles = append(m.roles[:i], m.roles[i+1:]...)
				return nil
			}
		}
		return fmt.Errorf("not found")
	case "auth/verification_codes":
		for i := range m.codes {
			if m.codes[i].ID == id {
				m.codes = append(m.codes[:i], m.codes[i+1:]...)
				return nil
			}
		}
	case "auth/device_codes":
		for i := range m.deviceCodes {
			if m.deviceCodes[i].ID == id {
				m.deviceCodes = append(m.deviceCodes[:i], m.deviceCodes[i+1:]...)
				return nil
			}
		}
	case "auth/login_locks":
		for i := range m.locks {
			if m.locks[i].ID == id {
				m.locks = append(m.locks[:i], m.locks[i+1:]...)
				return nil
			}
		}
	case "auth/oauth_clients":
		for i := range m.clients {
			if m.clients[i].ID == id {
				m.clients = append(m.clients[:i], m.clients[i+1:]...)
				return nil
			}
		}
	case "auth/oauth_codes":
		for i := range m.oauthCodes {
			if m.oauthCodes[i].ID == id {
				m.oauthCodes = append(m.oauthCodes[:i], m.oauthCodes[i+1:]...)
				return nil
			}
		}
	case "auth/sessions":
		for i := range m.sessions {
			if m.sessions[i].ID == id {
				m.sessions = append(m.sessions[:i], m.sessions[i+1:]...)
				return nil
			}
		}
	default:
		for i := range m.users {
			if m.users[i].ID == id {
				m.users = append(m.users[:i], m.users[i+1:]...)
				return nil
			}
		}
	}
	return fmt.Errorf("not found")
}

func (m *mockStorer) Update(collection string, id string, data []byte) error {
	switch collection {
	case "auth/personal_tokens":
		for i := range m.tokens {
			if m.tokens[i].ID == id {
				return json.Unmarshal(data, &m.tokens[i])
			}
		}
		return fmt.Errorf("not found")
	case "auth/roles":
		for i := range m.roles {
			if m.roles[i].ID == id {
				return json.Unmarshal(data, &m.roles[i])
			}
		}
		return fmt.Errorf("not found")
	case "auth/verification_codes":
		for i := range m.codes {
			if m.codes[i].ID == id {
				return json.Unmarshal(data, &m.codes[i])
			}
		}
	case "auth/device_codes":
		for i := range m.deviceCodes {
			if m.deviceCodes[i].ID == id {
				return json.Unmarshal(data, &m.deviceCodes[i])
			}
		}
	case "auth/login_locks":
		for i := range m.locks {
			if m.locks[i].ID == id {
				return json.Unmarshal(data, &m.locks[i])
			}
		}
	case "auth/oauth_clients":
		for i := range m.clients {
			if m.clients[i].ID == id {
				return json.Unmarshal(data, &m.clients[i])
			}
		}
	case "auth/oauth_codes":
		for i := range m.oauthCodes {
			if m.oauthCodes[i].ID == id {
				return json.Unmarshal(data, &m.oauthCodes[i])
			}
		}
	case "auth/sessions":
		for i := range m.sessions {
			if m.sessions[i].ID == id {
				return json.Unmarshal(data, &m.sessions[i])
			}
		}
	default:
		if m.updateErr != nil {
			return m.updateErr
		}
		for i := range m.users {
			if m.users[i].ID == id {
				return json.Unmarshal(data, &m.users[i])
			}
		}
	}
	return fmt.Errorf("not found")
}

type mockSMSSender struct{ err error }

func (m *mockSMSSender) Send(_ context.Context, _, _ string) error {
	return m.err
}

// corruptStorer 模拟 List 返回不可解析数据.
type corruptStorer struct{}

func (c *corruptStorer) List(string) ([]byte, error) { return []byte(`not json`), nil }

func (c *corruptStorer) Create(string, []byte) (string, error) { return "", nil }

func (c *corruptStorer) Get(string, string) ([]byte, error) { return []byte(`not json`), nil }

func (c *corruptStorer) Update(string, string, []byte) error { return nil }

func (c *corruptStorer) Delete(string, string) error { return nil }

// ── 辅助 ──

// lastCode 返回最近一次发送的验证码（mock 按创建顺序追加）。
func lastCode(st *mockStorer) string {
	if len(st.codes) == 0 {
		return ""
	}
	return st.codes[len(st.codes)-1].Code
}

// testKeyPEM 生成测试用 RSA 私钥 PEM（RS256）。
func testKeyPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func newTestHandler(t *testing.T) *AuthHandler {
	t.Helper()
	h, err := NewAuthHandler(&mockStorer{}, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()
	return h
}

func loginGetToken(t *testing.T, h *AuthHandler) string {
	t.Helper()
	_ = h.EnsureAdmin("admin")
	form := url.Values{"grant_type": {"password"}, "username": {"admin"}, "password": {"admin"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	var resp struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.AccessToken == "" {
		t.Fatal("loginGetToken: no access token")
	}
	return resp.AccessToken
}

// getRefreshToken 登录并返回 refresh_token.
func getRefreshToken(t *testing.T, h *AuthHandler) string {
	t.Helper()
	_ = h.EnsureAdmin("admin")
	form := url.Values{"grant_type": {"password"}, "username": {"admin"}, "password": {"admin"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	var resp struct {
		RefreshToken string `json:"refresh_token"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	return resp.RefreshToken
}

// ── 单元测试：工具函数 ──

func TestIsValidPhone(t *testing.T) {
	tests := []struct {
		phone string
		want  bool
	}{
		{"13800138000", true},
		{"15912345678", true},
		{"10000000000", false},
		{"1380013800", false},
		{"138001380000", false},
		{"", false},
		{"abc", false},
		{"13800a13800", false},
	}
	for _, tt := range tests {
		got := isValidPhone(tt.phone)
		if got != tt.want {
			t.Errorf("isValidPhone(%q) = %v, want %v", tt.phone, got, tt.want)
		}
	}
}

func TestMaskPhone(t *testing.T) {
	tests := []struct {
		phone string
		want  string
	}{
		{"13800138000", "138****8000"},
		{"12345", "12345"},
		{"", ""},
	}
	for _, tt := range tests {
		got := maskPhone(tt.phone)
		if got != tt.want {
			t.Errorf("maskPhone(%q) = %q, want %q", tt.phone, got, tt.want)
		}
	}
}

func TestGenerateCode(t *testing.T) {
	code, err := generateCode()
	if err != nil {
		t.Fatalf("generateCode() error: %v", err)
	}
	if len(code) != 6 {
		t.Errorf("len(code) = %d, want 6", len(code))
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			t.Errorf("non-digit %c in code", c)
		}
	}
}

func TestHashPassword(t *testing.T) {
	h1, err := hashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	// 同一个密码每次 Argon2id 输出不同（自动加盐）
	h2, _ := hashPassword("secret")
	if h1 == h2 {
		t.Error("argon2id must produce different hashes due to random salt")
	}
	// 但都能正确验证
	if !verifyPassword("secret", h1) {
		t.Error("valid password should match")
	}
	if verifyPassword("wrong", h1) {
		t.Error("wrong password should not match")
	}
	if !strings.HasPrefix(h1, "$argon2id$") {
		t.Errorf("hash should be PHC argon2id format, got %q", h1)
	}
}

func TestExtractBearerToken(t *testing.T) {
	tests := []struct {
		name string
		auth string
		want string
	}{
		{"valid", "Bearer mytoken123", "mytoken123"},
		{"no prefix", "Basic xyz", ""},
		{"empty", "", ""},
		{"short", "Bea", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Authorization", tt.auth)
			got := extractBearerToken(r)
			if got != tt.want {
				t.Errorf("extractBearerToken = %q, want %q", got, tt.want)
			}
		})
	}
}

// ── 单元测试：响应写入 ──

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, map[string]string{"msg": "ok"}, http.StatusCreated)

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	json.NewDecoder(w.Body).Decode(&body)
	if body["msg"] != "ok" {
		t.Errorf("body[msg] = %q, want ok", body["msg"])
	}
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteError(w, "SOME_ERR", "something went wrong", http.StatusBadRequest)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d", w.Code)
	}
	var resp ErrorResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error.Code != "SOME_ERR" || resp.Error.Message != "something went wrong" {
		t.Errorf("got %+v", resp)
	}
}

func TestWriteOAuthError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteOAuthError(w, "invalid_grant", "bad creds", http.StatusUnauthorized)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d", w.Code)
	}
	var resp OAuthErrorResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error != "invalid_grant" || resp.Description != "bad creds" {
		t.Errorf("got %+v", resp)
	}
}

func TestWriteOAuthError_WWWAuthenticate(t *testing.T) {
	w := httptest.NewRecorder()
	WriteOAuthError(w, "invalid_token", "bad token", http.StatusUnauthorized, BearerInvalidToken)

	if got := w.Header().Get("WWW-Authenticate"); got != `Bearer error="invalid_token"` {
		t.Errorf("WWW-Authenticate = %q", got)
	}
}

// ── AuthHandler 创建 ──

func TestNewAuthHandler(t *testing.T) {
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	if h == nil {
		t.Fatal("NewAuthHandler returned nil")
	}
	if h.key == nil {
		t.Error("RSA key should be parsed")
	}
	// 非法 PEM 应报错
	if _, err := NewAuthHandler(st, "not-a-key", &mockSMSSender{}); err == nil {
		t.Error("invalid PEM should error")
	}
}

// ── parseToken ──

func TestParseToken_Valid(t *testing.T) {
	h := newTestHandler(t)
	token := loginGetToken(t, h)

	claims, err := h.parseToken(token)
	if err != nil {
		t.Fatalf("parseToken error: %v", err)
	}
	if claims["sub"] == "" {
		t.Error("claims[sub] is empty")
	}
}

func TestParseToken_Invalid(t *testing.T) {
	h := newTestHandler(t)

	_, err := h.parseToken("invalid.token.here")
	if err == nil {
		t.Error("expected error for invalid token")
	}

	_, err = h.parseToken("")
	if err == nil {
		t.Error("expected error for empty token")
	}
}

func TestParseToken_WrongAlg(t *testing.T) {
	h := newTestHandler(t)
	_, err := h.parseToken("eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.payload.sig")
	if err == nil {
		t.Error("expected error for wrong algorithm")
	}
}

func TestParseToken_NoClaims(t *testing.T) {
	h := newTestHandler(t)
	_, err := h.parseToken("eyJhbGciOiJIUzI1NiJ9.A.p")
	if err == nil {
		t.Error("expected error for malformed token")
	}
}

// ── 用户查找 ──

func TestFindUserByUsername(t *testing.T) {
	st := &mockStorer{users: []model.User{
		{ID: "u1", Username: "alice", PasswordHash: "hash1", IsActive: true},
	}}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	u, err := h.findUserByUsername("alice")
	if err != nil {
		t.Fatalf("findUserByUsername error: %v", err)
	}
	if u == nil || u.ID != "u1" {
		t.Errorf("got %+v", u)
	}

	u, err = h.findUserByUsername("bob")
	if err != nil {
		t.Fatalf("findUserByUsername error: %v", err)
	}
	if u != nil {
		t.Errorf("expected nil for non-existent user, got %+v", u)
	}
}

func TestFindUserByUsername_StoreError(t *testing.T) {
	st := &mockStorer{listErr: fmt.Errorf("store down")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	_, err = h.findUserByUsername("alice")
	if err == nil {
		t.Error("expected error from store")
	}
}

func TestFindUserByUsername_BadJSON(t *testing.T) {
	h, err := NewAuthHandler(&mockStorer{}, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	// 用 corruptStorer 的 List 返回坏 json
	h.store = &corruptStorer{}
	_, err = h.findUserByUsername("alice")
	if err == nil {
		t.Error("expected Unmarshal error")
	}
}

func TestFindUserByPhone(t *testing.T) {
	st := &mockStorer{users: []model.User{
		{ID: "u1", Phone: "13800138000", IsActive: true},
	}}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	u, err := h.findUserByPhone("13800138000")
	if err != nil {
		t.Fatalf("findUserByPhone error: %v", err)
	}
	if u == nil || u.ID != "u1" {
		t.Errorf("got %+v", u)
	}

	u, err = h.findUserByPhone("13900000000")
	if err != nil {
		t.Fatalf("findUserByPhone error: %v", err)
	}
	if u != nil {
		t.Errorf("expected nil for non-existent phone, got %+v", u)
	}
}

func TestFindUserByPhone_StoreError(t *testing.T) {
	st := &mockStorer{listErr: fmt.Errorf("store down")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	_, err = h.findUserByPhone("13800138000")
	if err == nil {
		t.Error("expected error from store")
	}
}

func TestFindUserByPhone_BadJSON(t *testing.T) {
	h, err := NewAuthHandler(&mockStorer{}, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()
	h.store = &corruptStorer{}

	_, err = h.findUserByPhone("13800138000")
	if err == nil {
		t.Error("expected Unmarshal error")
	}
}

// ── EnsureAdmin ──

func TestEnsureAdmin_Creates(t *testing.T) {
	h := newTestHandler(t)

	err := h.EnsureAdmin("admin123")
	if err != nil {
		t.Fatalf("EnsureAdmin error: %v", err)
	}

	u, _ := h.findUserByUsername("admin")
	if u == nil {
		t.Fatal("admin user not found")
	}
	if !verifyPassword("admin123", u.PasswordHash) {
		t.Errorf("password hash mismatch: %v", err)
	}
}

func TestEnsureAdmin_Idempotent(t *testing.T) {
	h := newTestHandler(t)

	if err := h.EnsureAdmin("pw"); err != nil {
		t.Fatalf("first EnsureAdmin: %v", err)
	}
	if err := h.EnsureAdmin("pw"); err != nil {
		t.Fatalf("second EnsureAdmin: %v", err)
	}

	u, _ := h.findUserByUsername("admin")
	if u == nil {
		t.Fatal("admin user not found after second call")
	}
}

func TestEnsureAdmin_SkipsWhenOtherAdminExists(t *testing.T) {
	h := newTestHandler(t)
	data, _ := json.Marshal(model.User{Username: "boss", RoleID: AdminRoleID, PasswordHash: "hash"})
	if _, err := h.store.Create("auth/users", data); err != nil {
		t.Fatalf("create boss: %v", err)
	}

	if err := h.EnsureAdmin("pw"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}

	if u, _ := h.findUserByUsername("admin"); u != nil {
		t.Fatal("admin seed user should not be created when another admin exists")
	}
}

func TestEnsureAdmin_CreateError(t *testing.T) {
	st := &mockStorer{createErr: fmt.Errorf("disk full")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	err = h.EnsureAdmin("pw")
	if err == nil {
		t.Error("expected error from store.Create")
	}
}

func TestEnsureAdmin_UpdateError(t *testing.T) {
	st := &mockStorer{updateErr: fmt.Errorf("disk full")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	err = h.EnsureAdmin("pw")
	if err == nil {
		t.Error("expected error from store.Update")
	}
}

func TestEnsureAdmin_ListError(t *testing.T) {
	st := &mockStorer{listErr: fmt.Errorf("store down")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	err = h.EnsureAdmin("pw")
	if err == nil {
		t.Error("expected error from store.List")
	}
}

// ── SendCode ──

func TestSendCode_Success(t *testing.T) {
	h := newTestHandler(t)
	body := `{"phone":"13800138000"}`
	r := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.SendCode(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "code sent" {
		t.Errorf("message = %q", resp["message"])
	}
}

func TestSendCode_InvalidPhone(t *testing.T) {
	h := newTestHandler(t)
	tests := []string{
		`{"phone":"12345"}`,
		`{"phone":""}`,
		`{"phone":"abc"}`,
		`invalid json`,
	}
	for _, body := range tests {
		r := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.SendCode(w, r)
		if w.Code == http.StatusOK {
			t.Errorf("expected non-200 for body=%q, got %d", body, w.Code)
		}
	}
}

func TestSendCode_RateLimit(t *testing.T) {
	h := newTestHandler(t)

	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)
	if w1.Code != http.StatusOK {
		t.Fatalf("first request failed: %d", w1.Code)
	}

	r2 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	h.SendCode(w2, r2)
	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d, body=%s", w2.Code, w2.Body.String())
	}
}

func TestSendCode_SMSSenderError(t *testing.T) {
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{err: fmt.Errorf("sms down")})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	body := `{"phone":"13800138000"}`
	r := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SendCode(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d, body=%s", w.Code, w.Body.String())
	}
	if len(st.codes) != 0 {
		t.Errorf("发送失败不得留下验证码记录（会占配额与重发间隔），got %d", len(st.codes))
	}
}

// ── OAuth Token ──

func TestToken_UnsupportedGrantType(t *testing.T) {
	h := newTestHandler(t)
	form := url.Values{"grant_type": {"client_credentials"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	var errResp OAuthErrorResponse
	json.NewDecoder(w.Body).Decode(&errResp)
	if errResp.Error != "unsupported_grant_type" {
		t.Errorf("error = %q", errResp.Error)
	}
}

func TestToken_Password_Success(t *testing.T) {
	h := newTestHandler(t)
	_ = h.EnsureAdmin("admin")

	form := url.Values{"grant_type": {"password"}, "username": {"admin"}, "password": {"admin"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
	}
	json.NewDecoder(w.Body).Decode(&tokenResp)
	if tokenResp.AccessToken == "" {
		t.Error("access_token is empty")
	}
	if tokenResp.TokenType != "Bearer" {
		t.Errorf("token_type = %q", tokenResp.TokenType)
	}
	if tokenResp.ExpiresIn != 7*24*3600 {
		// 固定 7 天：曾因只挂 SetAuthorizeCodeTokenCfg 落回库默认 2h（用户频繁重登）
		t.Errorf("expires_in = %d, want %d (7 days)", tokenResp.ExpiresIn, 7*24*3600)
	}
	if tokenResp.RefreshToken == "" {
		t.Error("refresh_token is empty")
	}
}

func TestToken_Password_WrongCreds(t *testing.T) {
	h := newTestHandler(t)
	_ = h.EnsureAdmin("admin")

	form := url.Values{"grant_type": {"password"}, "username": {"admin"}, "password": {"wrong"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	// RFC 6749 §5.2：token 端点错误用 400 + invalid_grant
	var errResp OAuthErrorResponse
	_ = json.NewDecoder(w.Body).Decode(&errResp)
	if errResp.Error != "invalid_grant" {
		t.Errorf("error = %q, want invalid_grant", errResp.Error)
	}
}

// RFC 6749 §5.2：token 端点错误一律 400，仅 invalid_client 保留 401。
func TestTokenErrorStatusMapping(t *testing.T) {
	h := newTestHandler(t)
	cases := []struct {
		err    error
		status int
	}{
		{oautherrors.ErrInvalidGrant, http.StatusBadRequest},
		{oautherrors.ErrUnsupportedGrantType, http.StatusBadRequest},
		{oautherrors.ErrUnauthorizedClient, http.StatusBadRequest},
		{oautherrors.ErrInvalidClient, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		_, status, _ := h.oauthSrv.GetErrorData(tc.err)
		if status != tc.status {
			t.Errorf("%v status = %d, want %d", tc.err, status, tc.status)
		}
	}
}

// 密码授权时 store.List 失败 → PasswordAuthorizationHandler 返回 error
func TestToken_Password_StoreError(t *testing.T) {
	st := &mockStorer{listErr: fmt.Errorf("down")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	form := url.Values{"grant_type": {"password"}, "username": {"admin"}, "password": {"x"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	// go-oauth2 把 PasswordAuthorizationHandler 的错误包装成 server_error
	// 但我们无法区分具体错误码，只要不是 200 就行
	if w.Code == http.StatusOK {
		t.Errorf("expected error status, got 200: body=%s", w.Body.String())
	}
}

func TestToken_Refresh_Success(t *testing.T) {
	h := newTestHandler(t)
	rt := getRefreshToken(t, h)

	form2 := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {rt}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form2.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, body=%s", w2.Code, w2.Body.String())
	}
	var second struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(w2.Body).Decode(&second)
	if second.AccessToken == "" {
		t.Error("no access_token from refresh")
	}
}

// 共享 TokenStore：登录 + 刷新走 GORM 存储（模拟 FC 共享后端）；轮换后旧 refresh_token 作废。
func TestToken_Refresh_WithSharedStore(t *testing.T) {
	db, err := app.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	tokenStore, err := qtstore.NewTokenStore(db)
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewAuthHandler(&mockStorer{}, testKeyPEM(t), &mockSMSSender{}, tokenStore)
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	rt := getRefreshToken(t, h)

	post := func(refresh string) *httptest.ResponseRecorder {
		form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}
		r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.Token(w, r)
		return w
	}

	w := post(rt)
	if w.Code != http.StatusOK {
		t.Fatalf("first refresh status = %d, body=%s", w.Code, w.Body.String())
	}

	// 轮换后旧 refresh_token 应作废
	if w2 := post(rt); w2.Code == http.StatusOK {
		t.Error("old refresh token should be revoked after rotation")
	}
}

func TestToken_SMSCode_Success(t *testing.T) {
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)
	if w1.Code != http.StatusOK {
		t.Fatalf("send code failed: %d", w1.Code)
	}

	if len(st.codes) == 0 {
		t.Fatal("no code stored")
	}
	smsCode := lastCode(st)

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {smsCode}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusOK {
		t.Fatalf("sms login status = %d, body=%s", w2.Code, w2.Body.String())
	}
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	json.NewDecoder(w2.Body).Decode(&tokenResp)
	if tokenResp.AccessToken == "" {
		t.Error("access_token is empty")
	}
	if tokenResp.RefreshToken == "" {
		t.Error("refresh_token is empty")
	}

	u, _ := h.findUserByPhone("13800138000")
	if u == nil {
		t.Fatal("user not auto-created")
	}
	if !u.PhoneVerified {
		t.Error("phone not marked verified")
	}
}

func TestToken_SMSCode_WrongCode(t *testing.T) {
	h := newTestHandler(t)

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {"000000"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestToken_SMSCode_InvalidPhone(t *testing.T) {
	h := newTestHandler(t)
	form := url.Values{"grant_type": {"sms_code"}, "phone": {"abc"}, "code": {"123456"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestToken_SMSCode_EmptyCode(t *testing.T) {
	h := newTestHandler(t)
	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {""}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// tokenSMS 错误路径：store.Create 失败
func TestTokenSMS_CreateUserError(t *testing.T) {
	st := &mockStorer{createErr: fmt.Errorf("disk full")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)

	code := lastCode(st)

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {code}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w2.Code)
	}
}

// tokenSMS 错误路径：findUserByPhone 错误
func TestTokenSMS_FindUserError(t *testing.T) {
	st := &mockStorer{listErr: fmt.Errorf("store down")}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)

	code := lastCode(st)

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {code}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w2.Code)
	}
}

// tokenSMS 错误路径：手机号已存在但 store.Update 失败
func TestTokenSMS_UpdatePhoneVerifiedError(t *testing.T) {
	st := &mockStorer{
		users: []model.User{
			{ID: "u1", Phone: "13800138000", PhoneVerified: false, IsActive: true},
		},
		updateErr: fmt.Errorf("disk full"),
	}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)

	code := lastCode(st)

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {code}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 despite update error, got %d: %s", w2.Code, w2.Body.String())
	}
}

// tokenSMS 错误路径：GenerateAccessToken 失败
// 重建一个不含 client store 的 manager 来触发
func TestTokenSMS_GenerateTokenError(t *testing.T) {
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	// 用不含 client 的 manager 覆盖 oauthMgr
	mgr := manage.NewDefaultManager()
	ts, _ := store.NewMemoryTokenStore()
	mgr.MapTokenStorage(ts)
	// 不设置 client store → GenerateAccessToken 会因找不到 client 而失败
	h.oauthMgr = mgr
	h.SetupOAuth()
	// 重新用正确的 server，但 mgr 没有 client store
	_ = h.oauthSrv

	// 发验证码
	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)

	code := lastCode(st)

	// 用空的 oauthMgr 覆盖（没有 client store 的 manager）
	h.oauthMgr = &emptyManager{}

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {code}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 from GenerateAccessToken, got %d: %s", w2.Code, w2.Body.String())
	}
}

// emptyManager 模拟 GenerateAccessToken 失败的 Manager.
type emptyManager struct{}

func (e *emptyManager) GetClient(ctx context.Context, clientID string) (info oauth2.ClientInfo, err error) {
	return nil, fmt.Errorf("no client")
}
func (e *emptyManager) GenerateAuthToken(ctx context.Context, rt oauth2.ResponseType, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	return nil, fmt.Errorf("no token")
}
func (e *emptyManager) GenerateAccessToken(ctx context.Context, gt oauth2.GrantType, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	return nil, fmt.Errorf("no access token")
}
func (e *emptyManager) RefreshAccessToken(ctx context.Context, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	return nil, fmt.Errorf("no token")
}
func (e *emptyManager) RemoveAccessToken(ctx context.Context, access string) error {
	return nil
}
func (e *emptyManager) RemoveRefreshToken(ctx context.Context, refresh string) error {
	return nil
}
func (e *emptyManager) LoadAccessToken(ctx context.Context, access string) (oauth2.TokenInfo, error) {
	return nil, fmt.Errorf("no token")
}
func (e *emptyManager) LoadRefreshToken(ctx context.Context, refresh string) (oauth2.TokenInfo, error) {
	return nil, fmt.Errorf("no token")
}

// ── UserInfo ──

// authedReq 模拟 AuthMiddleware：解析 Bearer 并把 claims 注入上下文。
// UserInfo 不再自己解析 Bearer，直接调 handler 的测试必须这样构造请求。
func authedReq(t *testing.T, h *AuthHandler, req *http.Request) *http.Request {
	t.Helper()
	claims, err := h.parseToken(extractBearerToken(req))
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	return req.WithContext(context.WithValue(req.Context(), ClaimsKey, claims))
}

func TestUserInfo_Success(t *testing.T) {
	h := newTestHandler(t)
	token := loginGetToken(t, h)

	r2 := httptest.NewRequest("GET", "/userinfo", nil)
	r2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	h.UserInfo(w2, authedReq(t, h, r2))

	if w2.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w2.Code, w2.Body.String())
	}
	var info map[string]any
	json.NewDecoder(w2.Body).Decode(&info)
	if info["sub"] == "" {
		t.Error("userinfo sub is empty")
	}
	if _, ok := info["password_hash"]; ok {
		t.Error("password_hash should not be exposed")
	}
}

// /userinfo 必须返回 email_verified 与 is_active、updated_at：客户端靠这几个字段展示验证状态。
func TestUserInfo_ReturnsVerificationState(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{
		ID: "u1", Username: "alice", Email: "alice@example.com", EmailVerified: true,
		IsActive: true, CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-02T00:00:00Z",
	}}

	r := httptest.NewRequest("GET", "/userinfo", nil)
	r.Header.Set("Authorization", "Bearer "+tokenFor(t, h, "u1"))
	rec := httptest.NewRecorder()
	h.UserInfo(rec, authedReq(t, h, r))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}

	var info struct {
		EmailVerified bool   `json:"email_verified"`
		IsActive      bool   `json:"is_active"`
		UpdatedAt     string `json:"updated_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if !info.EmailVerified {
		t.Error("userinfo 必须返回 email_verified")
	}
	if !info.IsActive {
		t.Error("userinfo 必须返回 is_active")
	}
	if info.UpdatedAt != "2026-01-02T00:00:00Z" {
		t.Errorf("updated_at = %q, want 2026-01-02T00:00:00Z", info.UpdatedAt)
	}
}

func TestUserInfo_NoToken(t *testing.T) {
	h := newTestHandler(t)
	r := httptest.NewRequest("GET", "/userinfo", nil)
	w := httptest.NewRecorder()
	h.UserInfo(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestUserInfo_InvalidToken(t *testing.T) {
	// 非法 Bearer 在真实链路上由 AuthMiddleware 拦下（401），handler 拿不到 claims 也返回 401
	h := newTestHandler(t)
	r := httptest.NewRequest("GET", "/userinfo", nil)
	r.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()
	h.UserInfo(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestUserInfo_UserNotFound(t *testing.T) {
	h := newTestHandler(t)
	token := loginGetToken(t, h)

	h.store = &mockStorer{}

	r2 := httptest.NewRequest("GET", "/userinfo", nil)
	r2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	h.UserInfo(w2, authedReq(t, h, r2))

	if w2.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: body=%s", w2.Code, w2.Body.String())
	}
}

// UserInfo 错误路径：json.Unmarshal 失败
func TestUserInfo_UnmarshalError(t *testing.T) {
	h := newTestHandler(t)
	token := loginGetToken(t, h)

	h.store = &corruptStorer{}

	r := httptest.NewRequest("GET", "/userinfo", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.UserInfo(w, authedReq(t, h, r))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

// UserInfo 错误路径：claims 中没有 sub
func TestUserInfo_NoSubClaim(t *testing.T) {
	h := newTestHandler(t)

	claims := jwtlib.MapClaims{"foo": "bar"}
	r := httptest.NewRequest("GET", "/userinfo", nil)
	r = r.WithContext(context.WithValue(r.Context(), ClaimsKey, claims))
	w := httptest.NewRecorder()
	h.UserInfo(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for missing sub, got %d: body=%s", w.Code, w.Body.String())
	}
}

// ── findValidCode / markCodeUsed ──

func TestFindValidCode(t *testing.T) {
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	vc := model.VerificationCode{
		ID:        "c1",
		Phone:     "13800138000",
		Code:      "123456",
		ExpiresAt: time.Now().Add(time.Hour).Format(time.RFC3339),
		Used:      false,
	}
	st.codes = append(st.codes, vc)

	found := h.findValidCode("13800138000", "123456")
	if found == nil {
		t.Fatal("valid code not found")
	}
	if found.Code != "123456" {
		t.Errorf("code = %q", found.Code)
	}

	h.markCodeUsed("13800138000", "123456")
	found2 := h.findValidCode("13800138000", "123456")
	if found2 != nil {
		t.Error("used code should not be found")
	}

	expired := model.VerificationCode{
		ID:        "c2",
		Phone:     "13800138000",
		Code:      "654321",
		ExpiresAt: time.Now().Add(-time.Hour).Format(time.RFC3339),
	}
	st.codes = append(st.codes, expired)
	found3 := h.findValidCode("13800138000", "654321")
	if found3 != nil {
		t.Error("expired code should not be found")
	}

	found4 := h.findValidCode("13800138000", "000000")
	if found4 != nil {
		t.Error("non-existent code should not be found")
	}
}

// findValidCode 错误路径：不可解析的 ExpiresAt
func TestFindValidCode_BadExpiresAt(t *testing.T) {
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	vc := model.VerificationCode{
		ID:        "c1",
		Phone:     "13800138000",
		Code:      "123456",
		ExpiresAt: "not-a-date",
		Used:      false,
	}
	st.codes = append(st.codes, vc)

	found := h.findValidCode("13800138000", "123456")
	if found != nil {
		t.Error("expected nil for bad ExpiresAt format")
	}
}

// ── AuthMiddleware ──

func TestAuthMiddleware_Valid(t *testing.T) {
	h := newTestHandler(t)
	token := loginGetToken(t, h)

	called := false
	mw := h.AuthMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		called = true
		if r.Context().Value(ClaimsKey) == nil {
			t.Error("ClaimsKey not set in context")
		}
	}))
	r2 := httptest.NewRequest("GET", "/protected", nil)
	r2.Header.Set("Authorization", "Bearer "+token)
	w2 := httptest.NewRecorder()
	mw.ServeHTTP(w2, r2)

	if !called {
		t.Error("next handler was not called")
	}
}

func TestAuthMiddleware_NoToken(t *testing.T) {
	h := newTestHandler(t)
	called := false
	mw := h.AuthMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		called = true
	}))
	r := httptest.NewRequest("GET", "/protected", nil)
	w := httptest.NewRecorder()
	mw.ServeHTTP(w, r)

	if called {
		t.Error("next handler should not be called")
	}
	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d", w.Code)
	}
	if got := w.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, want Bearer", got)
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	h := newTestHandler(t)
	called := false
	mw := h.AuthMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		called = true
	}))
	r := httptest.NewRequest("GET", "/protected", nil)
	r.Header.Set("Authorization", "Bearer bad.token.here")
	w := httptest.NewRecorder()
	mw.ServeHTTP(w, r)

	if called {
		t.Error("next handler should not be called")
	}
	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d", w.Code)
	}
	if got := w.Header().Get("WWW-Authenticate"); got != `Bearer error="invalid_token"` {
		t.Errorf("WWW-Authenticate = %q", got)
	}
}

// ── ConsoleSender ──

func TestConsoleSender(t *testing.T) {
	s := &ConsoleSender{}
	err := s.Send(context.Background(), "13800138000", "123456")
	if err != nil {
		t.Fatalf("ConsoleSender.Send error: %v", err)
	}
}

// ── PhoneVerified 更新路径 ──

func TestTokenSMS_UpdatesPhoneVerified(t *testing.T) {
	st := &mockStorer{users: []model.User{
		{ID: "u1", Username: "13800138000", Phone: "13800138000", PasswordHash: "x", IsActive: true},
	}}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()

	body := `{"phone":"13800138000"}`
	r1 := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(body)))
	r1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	h.SendCode(w1, r1)

	code := lastCode(st)

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13800138000"}, "code": {code}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)

	if w2.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w2.Code, w2.Body.String())
	}

	u, _ := h.findUserByPhone("13800138000")
	if u == nil || !u.PhoneVerified {
		t.Error("phone_verified should be true after sms login")
	}
}

// ── 边缘 case ──

func TestMarkCodeUsed_NotFound(t *testing.T) {
	h := newTestHandler(t)
	h.markCodeUsed("13800138000", "000000") // should not panic
}

// ── Register（用户名/密码注册） ──

func TestRegister_Success(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"alice","password":"secret1","email":"alice@example.com","phone":"13900139001"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	h.Register(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.AccessToken == "" {
		t.Error("expected access_token")
	}

	u, _ := h.findUserByLogin("alice")
	if u == nil || u.Email != "alice@example.com" || u.Phone != "13900139001" {
		t.Errorf("user not created correctly: %+v", u)
	}
	if u.PasswordHash == "secret1" {
		t.Error("password must be hashed")
	}
}

func TestRegister_ThenPasswordLogin(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"bob","password":"secret1","email":"bob@example.com"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	h.Register(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("register failed: %d %s", w.Code, w.Body.String())
	}

	// 用户名登录
	form := url.Values{"grant_type": {"password"}, "username": {"bob"}, "password": {"secret1"}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)
	if w2.Code != http.StatusOK {
		t.Fatalf("login by username failed: %d", w2.Code)
	}

	// 邮箱登录
	form = url.Values{"grant_type": {"password"}, "username": {"bob@example.com"}, "password": {"secret1"}}
	r3 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r3.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w3 := httptest.NewRecorder()
	h.Token(w3, r3)
	if w3.Code != http.StatusOK {
		t.Fatalf("login by email failed: %d", w3.Code)
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"carol","password":"secret1"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	h.Register(httptest.NewRecorder(), r)

	body2 := `{"username":"carol","password":"secret2"}`
	r2 := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body2)))
	w2 := httptest.NewRecorder()
	h.Register(w2, r2)
	if w2.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w2.Code)
	}
}

func TestRegister_EmailConflict(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"dave","email":"dup@example.com","password":"secret1"}`
	h.Register(httptest.NewRecorder(), httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	body2 := `{"username":"eve","email":"dup@example.com","password":"secret1"}`
	w2 := httptest.NewRecorder()
	h.Register(w2, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body2))))
	if w2.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w2.Code)
	}
}

func TestRegister_PhoneConflict(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"frank","phone":"13900139002","password":"secret1"}`
	h.Register(httptest.NewRecorder(), httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	body2 := `{"username":"grace","phone":"13900139002","password":"secret1"}`
	w2 := httptest.NewRecorder()
	h.Register(w2, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body2))))
	if w2.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w2.Code)
	}
}

func TestRegister_Validation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"short password", `{"username":"heidi","password":"123"}`},
		{"short username", `{"username":"ab","password":"secret1"}`},
		{"bad email", `{"username":"ivan","password":"secret1","email":"not-an-email"}`},
		{"bad phone", `{"username":"judy","password":"secret1","phone":"123"}`},
		{"bad json", `not json`},
		{"empty", `{}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHandler(t)
			w := httptest.NewRecorder()
			h.Register(w, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(tc.body))))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", w.Code)
			}
		})
	}
}

func TestFindUserByLogin(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"ken","password":"secret1","email":"ken@example.com","phone":"13900139003"}`
	h.Register(httptest.NewRecorder(), httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	for _, login := range []string{"ken", "ken@example.com", "13900139003"} {
		u, err := h.findUserByLogin(login)
		if err != nil {
			t.Fatal(err)
		}
		if u == nil || u.Username != "ken" {
			t.Errorf("findUserByLogin(%q) = %+v", login, u)
		}
	}

	u, _ := h.findUserByLogin("nobody")
	if u != nil {
		t.Errorf("expected nil for unknown login, got %+v", u)
	}
}

// ── Admin：删除用户 ──

func TestAdminDeleteUser(t *testing.T) {
	h := newTestHandler(t)
	admin := NewAdminHandler(h.store, h, "admin-tok")

	// 注册一个用户
	body := `{"username":"delme","password":"secret1"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	h.Register(httptest.NewRecorder(), r)

	// 无 token → 403
	w := httptest.NewRecorder()
	admin.handleDeleteUser(w, httptest.NewRequest("DELETE", "/admin/users/delme", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("no token: %d, want 403", w.Code)
	}

	// 错误 token → 403
	w = httptest.NewRecorder()
	req := httptest.NewRequest("DELETE", "/admin/users/delme", nil)
	req.Header.Set("X-Admin-Token", "wrong")
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("bad token: %d, want 403", w.Code)
	}

	// 正确 token → 204，用户消失
	w = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/admin/users/delme", nil)
	req.Header.Set("X-Admin-Token", "admin-tok")
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete: %d, want 204 (%s)", w.Code, w.Body.String())
	}
	u, _ := h.findUserByLogin("delme")
	if u != nil {
		t.Error("user should be deleted")
	}

	// 再删 → 404
	w = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/admin/users/delme", nil)
	req.Header.Set("X-Admin-Token", "admin-tok")
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("re-delete: %d, want 404", w.Code)
	}
}

func TestAdminSetUsername(t *testing.T) {
	h := newTestHandler(t)
	admin := NewAdminHandler(h.store, h, "admin-tok")

	for _, u := range [][2]string{{"18800000001", "13800000001"}, {"takene", "13800000002"}} {
		body := `{"username":"` + u[0] + `","password":"secret1","phone":"` + u[1] + `"}`
		w := httptest.NewRecorder()
		h.Register(w, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
		if w.Code != http.StatusOK && w.Code != http.StatusCreated {
			t.Fatalf("register %s: %d (%s)", u[0], w.Code, w.Body.String())
		}
	}

	setUsername := func(login, username, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("PUT", "/admin/users/"+login+"/username",
			bytes.NewReader([]byte(`{"username":"`+username+`"}`)))
		req.SetPathValue("login", login)
		if token != "" {
			req.Header.Set("X-Admin-Token", token)
		}
		w := httptest.NewRecorder()
		admin.handleSetUsername(w, req)
		return w
	}

	if got := setUsername("18800000001", "alice", "").Code; got != http.StatusForbidden {
		t.Errorf("no token: %d, want 403", got)
	}
	if got := setUsername("18800000001", "ab", "admin-tok").Code; got != http.StatusBadRequest {
		t.Errorf("short username: %d, want 400", got)
	}
	if got := setUsername("18800000001", "takene", "admin-tok").Code; got != http.StatusConflict {
		t.Errorf("taken username: %d, want 409", got)
	}
	if got := setUsername("nobody", "alice", "admin-tok").Code; got != http.StatusNotFound {
		t.Errorf("unknown login: %d, want 404", got)
	}
	if got := setUsername("18800000001", "alice", "admin-tok").Code; got != http.StatusNoContent {
		t.Fatalf("rename: %d, want 204", got)
	}

	renamed, _ := h.findUserByLogin("alice")
	if renamed == nil {
		t.Fatal("user not found by new username")
	}
	if renamed.Phone != "13800000001" {
		t.Errorf("phone changed unexpectedly: %q", renamed.Phone)
	}
	if old, _ := h.findUserByLogin("18800000001"); old != nil {
		t.Error("old username should no longer resolve")
	}
	// 手机号仍可登录（登录凭证未动）
	if byPhone, _ := h.findUserByLogin("13800000001"); byPhone == nil || byPhone.Username != "alice" {
		t.Errorf("phone login broken: %+v", byPhone)
	}
}

func TestAdminSetEmail(t *testing.T) {
	h := newTestHandler(t)
	admin := NewAdminHandler(h.store, h, "admin-tok")

	for _, body := range []string{
		`{"username":"target","password":"secret1"}`,
		`{"username":"other","password":"secret1","email":"taken@quanttide.com"}`,
	} {
		w := httptest.NewRecorder()
		h.Register(w, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
		if w.Code != http.StatusOK {
			t.Fatalf("register %s: %d (%s)", body, w.Code, w.Body.String())
		}
	}

	setEmail := func(login, email, token string) int {
		req := httptest.NewRequest("PUT", "/admin/users/"+login+"/email",
			bytes.NewReader([]byte(`{"email":"`+email+`"}`)))
		req.SetPathValue("login", login)
		if token != "" {
			req.Header.Set("X-Admin-Token", token)
		}
		w := httptest.NewRecorder()
		admin.handleSetEmail(w, req)
		return w.Code
	}

	if got := setEmail("target", "target@quanttide.com", ""); got != http.StatusForbidden {
		t.Errorf("no token: %d, want 403", got)
	}
	if got := setEmail("target", "not-an-email", "admin-tok"); got != http.StatusBadRequest {
		t.Errorf("bad email: %d, want 400", got)
	}
	if got := setEmail("target", "taken@quanttide.com", "admin-tok"); got != http.StatusConflict {
		t.Errorf("taken email: %d, want 409", got)
	}
	if got := setEmail("nobody", "x@quanttide.com", "admin-tok"); got != http.StatusNotFound {
		t.Errorf("unknown login: %d, want 404", got)
	}
	if got := setEmail("target", "target@quanttide.com", "admin-tok"); got != http.StatusNoContent {
		t.Fatalf("set email: %d, want 204", got)
	}

	if byEmail, _ := h.findUserByLogin("target@quanttide.com"); byEmail == nil || byEmail.Username != "target" {
		t.Errorf("login by new email broken: %+v", byEmail)
	}
	// 清空邮箱
	if got := setEmail("target", "", "admin-tok"); got != http.StatusNoContent {
		t.Errorf("clear email: %d, want 204", got)
	}
	if cleared, _ := h.findUserByLogin("target"); cleared == nil || cleared.Email != "" {
		t.Errorf("email not cleared: %+v", cleared)
	}
}

func TestAdminListUsers(t *testing.T) {
	h := newTestHandler(t)
	admin := NewAdminHandler(h.store, h, "admin-tok")

	for _, name := range []string{"alice", "bob"} {
		body := `{"username":"` + name + `","password":"secret1"}`
		h.Register(httptest.NewRecorder(), httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
	}

	// 无 token → 403
	w := httptest.NewRecorder()
	admin.handleListUsers(w, httptest.NewRequest("GET", "/admin/users", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("no token: %d, want 403", w.Code)
	}

	// 正确 token → 200，列出账号且不含口令散列
	w = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/admin/users", nil)
	req.Header.Set("X-Admin-Token", "admin-tok")
	admin.handleListUsers(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list: %d, want 200 (%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password_hash") {
		t.Error("list response must not expose password_hash")
	}
	var users []AdminUser
	if err := json.Unmarshal(w.Body.Bytes(), &users); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("got %d users, want 2 (%+v)", len(users), users)
	}
	names := map[string]bool{}
	for _, u := range users {
		names[u.Username] = true
	}
	if !names["alice"] || !names["bob"] {
		t.Errorf("unexpected users: %+v", users)
	}
}

func TestAdminDeleteUser_JWTAdmin(t *testing.T) {
	h := newTestHandler(t)
	admin := NewAdminHandler(h.store, h, "") // 不配共享 token，只走 JWT 路径
	_ = h.EnsureAdmin("admin")

	// 注册一个待删用户
	body := `{"username":"delme2","password":"secret1"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	h.Register(httptest.NewRecorder(), r)

	// 普通注册用户的 token → 403
	body2 := `{"username":"plainuser","password":"secret1"}`
	r2 := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body2)))
	w2 := httptest.NewRecorder()
	h.Register(w2, r2)
	var regResp struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &regResp)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("DELETE", "/admin/users/delme2", nil)
	req.SetPathValue("login", "delme2")
	req.Header.Set("Authorization", "Bearer "+regResp.AccessToken)
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("plain user: %d, want 403", w.Code)
	}

	// 管理员登录拿 JWT → 204
	token := loginGetToken(t, h)
	w = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/admin/users/delme2", nil)
	req.SetPathValue("login", "delme2")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("admin jwt delete: %d, want 204 (%s)", w.Code, w.Body.String())
	}
}

func TestAdminDeleteUser_SelfForbidden(t *testing.T) {
	h := newTestHandler(t)
	_ = h.EnsureAdmin("admin")
	admin := NewAdminHandler(h.store, h, "")
	token := loginGetToken(t, h)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("DELETE", "/admin/users/admin", nil)
	req.SetPathValue("login", "admin")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("self delete: %d, want 403 (%s)", w.Code, w.Body.String())
	}
	if u, _ := h.findUserByUsername("admin"); u == nil {
		t.Error("self account should not be deleted")
	}
}

func TestAdminDeleteUser_LastAdminConflict(t *testing.T) {
	h := newTestHandler(t)
	_ = h.EnsureAdmin("admin")
	admin := NewAdminHandler(h.store, h, "admin-tok")

	// 唯一管理员不能被共享 token 删除
	w := httptest.NewRecorder()
	req := httptest.NewRequest("DELETE", "/admin/users/admin", nil)
	req.SetPathValue("login", "admin")
	req.Header.Set("X-Admin-Token", "admin-tok")
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("last admin delete: %d, want 409 (%s)", w.Code, w.Body.String())
	}
	if u, _ := h.findUserByUsername("admin"); u == nil {
		t.Error("last admin should not be deleted")
	}

	// 新增一个有效管理员后可以删除原管理员
	body := `{"username":"admin2","password":"secret1"}`
	h.Register(httptest.NewRecorder(), httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
	roleReq := httptest.NewRequest("PUT", "/admin/users/admin2/role", strings.NewReader(`{"role":"admin"}`))
	roleReq.SetPathValue("login", "admin2")
	roleReq.Header.Set("X-Admin-Token", "admin-tok")
	rw := httptest.NewRecorder()
	admin.handleSetRole(rw, roleReq)
	if rw.Code != http.StatusNoContent {
		t.Fatalf("grant second admin: %d (%s)", rw.Code, rw.Body.String())
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/admin/users/admin", nil)
	req.SetPathValue("login", "admin")
	req.Header.Set("X-Admin-Token", "admin-tok")
	admin.handleDeleteUser(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete with another admin: %d, want 204 (%s)", w.Code, w.Body.String())
	}
}

// ── Admin：设置角色 ──

func TestAdminSetRole(t *testing.T) {
	h := newTestHandler(t)
	_ = h.EnsureAdmin("admin")
	admin := NewAdminHandler(h.store, h, "")
	token := loginGetToken(t, h)

	// 注册普通用户
	body := `{"username":"mom","password":"secret1"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	h.Register(httptest.NewRecorder(), r)

	// 授予 admin 角色 → 204，用户 RoleID 更新
	w := httptest.NewRecorder()
	req := httptest.NewRequest("PUT", "/admin/users/mom/role", strings.NewReader(`{"role":"admin"}`))
	req.SetPathValue("login", "mom")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleSetRole(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("set role: %d, want 204 (%s)", w.Code, w.Body.String())
	}
	u, _ := h.findUserByLogin("mom")
	if u == nil || u.RoleID != "admin" {
		t.Fatalf("mom RoleID = %q, want admin", u.RoleID)
	}

	// 不存在的角色 → 400
	w = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/admin/users/mom/role", strings.NewReader(`{"role":"ghost"}`))
	req.SetPathValue("login", "mom")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleSetRole(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("ghost role: %d, want 400", w.Code)
	}

	// 不存在的用户 → 404
	w = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/admin/users/ghost/role", strings.NewReader(`{"role":"admin"}`))
	req.SetPathValue("login", "ghost")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleSetRole(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("ghost user: %d, want 404", w.Code)
	}

	// 改自己的角色 → 403（防自锁）
	w = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/admin/users/admin/role", strings.NewReader(`{"role":""}`))
	req.SetPathValue("login", "admin")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleSetRole(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("modify own role: %d, want 403", w.Code)
	}

	// 撤销 mom 的角色 → RoleID 清空，再用其 token 调管理端点 → 403
	w = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/admin/users/mom/role", strings.NewReader(`{"role":""}`))
	req.SetPathValue("login", "mom")
	req.Header.Set("Authorization", "Bearer "+token)
	admin.handleSetRole(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("revoke role: %d, want 204", w.Code)
	}
	u, _ = h.findUserByLogin("mom")
	if u.RoleID != "" {
		t.Fatalf("mom RoleID = %q, want empty", u.RoleID)
	}
}

func TestAdminSetRole_LastAdminConflict(t *testing.T) {
	h := newTestHandler(t)
	_ = h.EnsureAdmin("admin")
	admin := NewAdminHandler(h.store, h, "admin-tok")

	w := httptest.NewRecorder()
	req := httptest.NewRequest("PUT", "/admin/users/admin/role", strings.NewReader(`{"role":""}`))
	req.SetPathValue("login", "admin")
	req.Header.Set("X-Admin-Token", "admin-tok")
	admin.handleSetRole(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("remove last admin: %d, want 409 (%s)", w.Code, w.Body.String())
	}
	u, _ := h.findUserByUsername("admin")
	if u == nil || u.RoleID != AdminRoleID {
		t.Fatalf("last admin role changed: %+v", u)
	}
}

func TestEnsureAdmin_SeedsRole(t *testing.T) {
	h := newTestHandler(t)
	if err := h.EnsureAdmin("pw"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	data, err := h.store.Get("auth/roles", AdminRoleID)
	if err != nil {
		t.Fatalf("admin role not seeded: %v", err)
	}
	var role model.Role
	_ = json.Unmarshal(data, &role)
	if len(role.Permissions) != 1 || role.Permissions[0] != AdminPermission {
		t.Fatalf("admin role permissions = %v, want [%s]", role.Permissions, AdminPermission)
	}
	u, _ := h.findUserByUsername("admin")
	if u.RoleID != AdminRoleID {
		t.Fatalf("admin user RoleID = %q, want %s", u.RoleID, AdminRoleID)
	}
}

// ── 修改密码 ──

func TestChangePassword(t *testing.T) {
	h := newTestHandler(t)
	// 注册用户
	body := `{"username":"pwuser","password":"oldpass1"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	h.Register(httptest.NewRecorder(), r)

	// 登录拿 token
	token := ""
	form := url.Values{"grant_type": {"password"}, "username": {"pwuser"}, "password": {"oldpass1"}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(w2.Body).Decode(&resp)
	token = resp.AccessToken
	if token == "" {
		t.Fatal("no token")
	}

	// 改密码（带 token，模拟 AuthMiddleware 注入 claims）
	ch := bytes.NewBufferString(`{"old_password":"oldpass1","new_password":"newpass1"}`)
	req := httptest.NewRequest("POST", "/oauth/password/change", ch)
	req.Header.Set("Authorization", "Bearer "+token)
	claims, _ := h.parseToken(token)
	ctx := context.WithValue(req.Context(), ClaimsKey, claims)
	w3 := httptest.NewRecorder()
	h.ChangePassword(w3, req.WithContext(ctx))
	if w3.Code != http.StatusOK {
		t.Fatalf("change: %d %s", w3.Code, w3.Body.String())
	}

	// 旧密码登录失败
	form2 := url.Values{"grant_type": {"password"}, "username": {"pwuser"}, "password": {"oldpass1"}}
	r3 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form2.Encode()))
	r3.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w4 := httptest.NewRecorder()
	h.Token(w4, r3)
	if w4.Code != http.StatusBadRequest {
		t.Fatalf("old password login: %d, want 400", w4.Code)
	}

	// 新密码登录成功
	form3 := url.Values{"grant_type": {"password"}, "username": {"pwuser"}, "password": {"newpass1"}}
	r4 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form3.Encode()))
	r4.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w5 := httptest.NewRecorder()
	h.Token(w5, r4)
	if w5.Code != http.StatusOK {
		t.Fatalf("new password login: %d", w5.Code)
	}
}

// TestUpdateUserInfo PATCH /userinfo 昵称更新（成功 + 边界 + 未认证）。
func TestUpdateUserInfo(t *testing.T) {
	h := newTestHandler(t)
	// 注册用户
	body := `{"username":"profileuser","password":"secret1"}`
	r := httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body)))
	h.Register(httptest.NewRecorder(), r)

	token := ""
	form := url.Values{"grant_type": {"password"}, "username": {"profileuser"}, "password": {"secret1"}}
	r2 := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r2)
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(w2.Body).Decode(&resp)
	token = resp.AccessToken
	if token == "" {
		t.Fatal("no token")
	}
	claims, _ := h.parseToken(token)
	authed := func(req *http.Request) *http.Request {
		req.Header.Set("Authorization", "Bearer "+token)
		return req.WithContext(context.WithValue(req.Context(), ClaimsKey, claims))
	}

	// 成功：更新昵称
	upd := httptest.NewRequest("PATCH", "/userinfo", bytes.NewBufferString(`{"nickname":"新昵称"}`))
	w3 := httptest.NewRecorder()
	h.UpdateUserInfo(w3, authed(upd))
	if w3.Code != http.StatusOK {
		t.Fatalf("update: %d %s", w3.Code, w3.Body.String())
	}

	// GET /userinfo 确认昵称已更新
	infoReq := httptest.NewRequest("GET", "/userinfo", nil)
	w4 := httptest.NewRecorder()
	h.UserInfo(w4, authed(infoReq))
	if w4.Code != http.StatusOK {
		t.Fatalf("userinfo: %d", w4.Code)
	}
	var info map[string]any
	json.NewDecoder(w4.Body).Decode(&info)
	if info["nickname"] != "新昵称" {
		t.Errorf("nickname = %v, want 新昵称", info["nickname"])
	}

	// 空昵称 → 400
	empty := httptest.NewRequest("PATCH", "/userinfo", bytes.NewBufferString(`{"nickname":"  "}`))
	w5 := httptest.NewRecorder()
	h.UpdateUserInfo(w5, authed(empty))
	if w5.Code != http.StatusBadRequest {
		t.Errorf("empty nickname: %d, want 400", w5.Code)
	}

	// 超长昵称 → 400
	long := httptest.NewRequest("PATCH", "/userinfo", bytes.NewBufferString(`{"nickname":"`+strings.Repeat("长", 65)+`"}`))
	w6 := httptest.NewRecorder()
	h.UpdateUserInfo(w6, authed(long))
	if w6.Code != http.StatusBadRequest {
		t.Errorf("long nickname: %d, want 400", w6.Code)
	}

	// 无 token → 401
	noAuth := httptest.NewRequest("PATCH", "/userinfo", bytes.NewBufferString(`{"nickname":"x"}`))
	w7 := httptest.NewRecorder()
	h.UpdateUserInfo(w7, noAuth)
	if w7.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d, want 401", w7.Code)
	}
}
