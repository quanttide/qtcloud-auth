package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

// 长期令牌（PAT）：连接器/Agent 持有的凭证，与登录态 JWT 共用同一个 AuthMiddleware。

// testHandlerWithStorer 返回处理器与它用的内存存储，便于断言库内状态。
func testHandlerWithStorer(t *testing.T) (*AuthHandler, *mockStorer) {
	t.Helper()
	st := &mockStorer{}
	h, err := NewAuthHandler(st, testKeyPEM(t), &mockSMSSender{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetupOAuth()
	return h, st
}

// withUser 造一个带已登录用户上下文的请求（模拟 AuthMiddleware 注入的 claims）。
func withUser(req *http.Request, userID string) *http.Request {
	claims := jwtlib.MapClaims{"sub": userID}
	return req.WithContext(context.WithValue(req.Context(), ClaimsKey, claims))
}

// ownTokens 造两条属于 u1、一条属于 u2 的令牌，覆盖列表与撤销的归属判断。
func ownTokens(t *testing.T, now time.Time) []model.PersonalToken {
	t.Helper()
	mk := func(id, user string, at time.Time) model.PersonalToken {
		return model.PersonalToken{
			ID: id, UserID: user, Name: id, Prefix: patPrefix + "AAAAAAA",
			Hash: hashCode(id), CreatedAt: at,
		}
	}
	return []model.PersonalToken{
		mk("p1", "u1", now.Add(-2*time.Hour)),
		mk("p2", "u1", now.Add(-time.Hour)),
		mk("p3", "u2", now),
	}
}

func TestCreateToken_ReturnsPlaintextOnceAndStoresHash(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	body := strings.NewReader(`{"name":"workbuddy 连接器","expires_in_days":365}`)
	rec := httptest.NewRecorder()

	h.CreateToken(rec, withUser(httptest.NewRequest(http.MethodPost, "/tokens", body), "u1"))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var resp tokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(resp.Token, patPrefix) {
		t.Fatalf("token = %q, want prefix %q", resp.Token, patPrefix)
	}
	if resp.Name != "workbuddy 连接器" || resp.ID == "" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.ExpiresAt == nil {
		t.Fatal("expires_at 未设置（请求了 365 天）")
	}
	if len(st.tokens) != 1 {
		t.Fatalf("库里令牌数 = %d, want 1", len(st.tokens))
	}
	saved := st.tokens[0]
	if saved.Hash == "" || saved.Hash == resp.Token {
		t.Fatal("库内必须存哈希而非明文")
	}
	if saved.Hash != hashCode(resp.Token) {
		t.Fatal("库内哈希与明文不匹配")
	}
	if saved.UserID != "u1" || saved.Prefix != resp.Token[:len(patPrefix)+8] {
		t.Fatalf("unexpected stored token: %+v", saved)
	}
}

func TestCreateToken_DefaultsAndRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		body string
		code int
	}{
		{"空体给默认名", "", http.StatusCreated},
		{"名过长", `{"name":"` + strings.Repeat("长", patNameMaxLen+1) + `"}`, http.StatusBadRequest},
		{"天数为负", `{"expires_in_days":-1}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := testHandlerWithStorer(t)
			rec := httptest.NewRecorder()
			h.CreateToken(rec, withUser(httptest.NewRequest(http.MethodPost, "/tokens", strings.NewReader(tc.body)), "u1"))
			if rec.Code != tc.code {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.code, rec.Body.String())
			}
		})
	}
}

func TestListTokens_OnlyOwnAndNoHash(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	now := time.Now()
	st.tokens = ownTokens(t, now)
	rec := httptest.NewRecorder()

	h.ListTokens(rec, withUser(httptest.NewRequest(http.MethodGet, "/tokens", nil), "u1"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	for _, banned := range []string{"hash", "user_id", "qtpat_AAAAAAAAAAAAAAAA"} {
		if strings.Contains(rec.Body.String(), banned) {
			t.Fatalf("列表不该出现 %q: %s", banned, rec.Body.String())
		}
	}
	var resp struct {
		Tokens []tokenListItem `json:"tokens"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Tokens) != 2 {
		t.Fatalf("返回 %d 条, want 2（只有本人的）", len(resp.Tokens))
	}
	// 按创建时间倒序：p2 比 p1 新
	if resp.Tokens[0].ID != "p2" || resp.Tokens[1].ID != "p1" {
		t.Fatalf("排序不对: %+v", resp.Tokens)
	}
}

func TestRevokeToken_OwnOnlyAndIdempotent(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.tokens = ownTokens(t, time.Now())

	// 撤他人的：当作不存在
	req := httptest.NewRequest(http.MethodDelete, "/tokens/p3", nil)
	req.SetPathValue("id", "p3")
	rec := httptest.NewRecorder()
	h.RevokeToken(rec, withUser(req, "u1"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("撤他人令牌 status = %d, want 404", rec.Code)
	}

	// 撤自己的
	req = httptest.NewRequest(http.MethodDelete, "/tokens/p1", nil)
	req.SetPathValue("id", "p1")
	rec = httptest.NewRecorder()
	h.RevokeToken(rec, withUser(req, "u1"))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204: %s", rec.Code, rec.Body.String())
	}
	if st.tokens[0].RevokedAt == nil {
		t.Fatal("撤销未落到库里")
	}

	// 再撤一次：幂等
	req = httptest.NewRequest(http.MethodDelete, "/tokens/p1", nil)
	req.SetPathValue("id", "p1")
	rec = httptest.NewRecorder()
	h.RevokeToken(rec, withUser(req, "u1"))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("重复撤销 status = %d, want 204", rec.Code)
	}
}

func TestAuthMiddleware_AcceptsPersonalToken(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	plain, hash, prefix, err := newPersonalToken()
	if err != nil {
		t.Fatal(err)
	}
	// 中间件现在回查账号是否启用，测试数据要有这个用户
	st.users = []model.User{{ID: "u1", Username: "alice", IsActive: true}}
	st.tokens = []model.PersonalToken{{
		ID: "p1", UserID: "u1", Name: "连接器", Prefix: prefix, Hash: hash, CreatedAt: time.Now(),
	}}

	var gotSub string
	h2 := h
	handler := h2.AuthMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotSub = UserIDFrom(r)
	}))
	req := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+plain)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if gotSub != "u1" {
		t.Fatalf("sub = %q, want u1", gotSub)
	}
	if st.tokens[0].LastUsedAt == nil {
		t.Fatal("last_used_at 未更新")
	}
}

func TestAuthMiddleware_RejectsRevokedExpiredAndGarbage(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	plain, hash, prefix, _ := newPersonalToken()

	cases := []struct {
		name    string
		token   model.PersonalToken
		wantErr string
	}{
		{"已撤销", model.PersonalToken{ID: "p1", UserID: "u1", Prefix: prefix, Hash: hash, CreatedAt: now, RevokedAt: &now}, "token_revoked"},
		{"已过期", model.PersonalToken{ID: "p1", UserID: "u1", Prefix: prefix, Hash: hash, CreatedAt: now, ExpiresAt: &past}, "token_expired"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, st := testHandlerWithStorer(t)
			st.tokens = []model.PersonalToken{tc.token}
			handler := h.AuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
			req := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
			req.Header.Set("Authorization", "Bearer "+plain)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
			var body struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error != tc.wantErr {
				t.Fatalf("error = %q, want %q: %s", body.Error, tc.wantErr, rec.Body.String())
			}
		})
	}

	t.Run("不存在的令牌", func(t *testing.T) {
		h, _ := testHandlerWithStorer(t)
		handler := h.AuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		req := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
		req.Header.Set("Authorization", "Bearer "+patPrefix+"NopeNopeNope")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		var body struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Error != "invalid_token" {
			t.Fatalf("error = %q, want invalid_token", body.Error)
		}
	})

	t.Run("随机串不是 PAT 也不是 JWT", func(t *testing.T) {
		h, _ := testHandlerWithStorer(t)
		handler := h.AuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		req := httptest.NewRequest(http.MethodGet, "/userinfo", nil)
		req.Header.Set("Authorization", "Bearer whatever")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})
}

// 有效期：不传或 0 = 不过期；超过 3650 天直接拒（AddDate 能吃天文数字，掩盖单位写错）
func TestCreateToken_ExpiryBounds(t *testing.T) {
	cases := []struct {
		name string
		body string
		code int
		want *bool // nil = 不关心；false = 期望不过期
	}{
		{name: "不传天数即不过期", body: `{"name":"甲"}`, code: http.StatusCreated, want: boolPtr(false)},
		{name: "0 天即不过期", body: `{"name":"甲","expires_in_days":0}`, code: http.StatusCreated, want: boolPtr(false)},
		{name: "3650 天允许", body: `{"name":"甲","expires_in_days":3650}`, code: http.StatusCreated},
		{name: "3651 天拒绝", body: `{"name":"甲","expires_in_days":3651}`, code: http.StatusBadRequest},
		{name: "负数拒绝", body: `{"name":"甲","expires_in_days":-1}`, code: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := testHandlerWithStorer(t)
			rec := httptest.NewRecorder()
			h.CreateToken(rec, withUser(httptest.NewRequest(http.MethodPost, "/tokens", strings.NewReader(tc.body)), "u1"))
			if rec.Code != tc.code {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.code, rec.Body.String())
			}
			if tc.want != nil {
				var resp tokenResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if (resp.ExpiresAt != nil) != *tc.want {
					t.Fatalf("expires_at = %v, want 无过期时间", resp.ExpiresAt)
				}
			}
		})
	}
}

func boolPtr(v bool) *bool { return &v }
