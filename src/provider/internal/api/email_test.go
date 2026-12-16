package api

// 邮箱验证：发码只到自己账号的邮箱，验证通过置 email_verified 并推进 updated_at。

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

type mockEmailSender struct{ err error }

func (m *mockEmailSender) Send(_ context.Context, _, _ string) error {
	return m.err
}

// signedReq 造带登录态 Bearer 的请求，让中间件真的跑一遍。
func signedReq(t *testing.T, h *AuthHandler, userID, method, path string, body io.Reader) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Authorization", "Bearer "+tokenFor(t, h, userID))
	return req
}

func TestSendEmailCode_ToOwnAddress(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", Email: "alice@example.com", IsActive: true}}

	rec := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.SendEmailCode)).ServeHTTP(rec, signedReq(t, h, "u1", "POST", "/oauth/email/send", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	codes, err := h.listCodes()
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 1 || codes[0].Email != "alice@example.com" || codes[0].Code == "" {
		t.Fatalf("验证码未按邮箱落库: %+v", codes)
	}
}

func TestSendEmailCode_SenderErrorCleansUpCode(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", Email: "alice@example.com", IsActive: true}}
	h.SetEmailSender(&mockEmailSender{err: fmt.Errorf("mail down")})

	rec := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.SendEmailCode)).ServeHTTP(rec, signedReq(t, h, "u1", "POST", "/oauth/email/send", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	codes, err := h.listCodes()
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 0 {
		t.Fatalf("发送失败不得留下验证码记录（会占 60s 重发间隔），got %d", len(codes))
	}
}

func TestSendEmailCode_NoEmail(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", IsActive: true}}

	rec := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.SendEmailCode)).ServeHTTP(rec, signedReq(t, h, "u1", "POST", "/oauth/email/send", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestVerifyEmail_SetsFlagAndTouchesUpdatedAt(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{
		ID: "u1", Username: "alice", Email: "alice@example.com", IsActive: true,
		CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-01T00:00:00Z",
	}}

	// 发码 → 取码 → 验证
	rec := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.SendEmailCode)).ServeHTTP(rec, signedReq(t, h, "u1", "POST", "/oauth/email/send", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("send status = %d, body=%s", rec.Code, rec.Body.String())
	}
	codes, _ := h.listCodes()
	if len(codes) != 1 {
		t.Fatalf("期望一条验证码，实得 %d", len(codes))
	}

	body := `{"code":"` + codes[0].Code + `"}`
	rec2 := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.VerifyEmail)).ServeHTTP(rec2, signedReq(t, h, "u1", "POST", "/oauth/email/verify", bytes.NewReader([]byte(body))))
	if rec2.Code != http.StatusOK {
		t.Fatalf("verify status = %d, body=%s", rec2.Code, rec2.Body.String())
	}

	u, err := h.findUserByID("u1")
	if err != nil || u == nil {
		t.Fatalf("user not found: %v", err)
	}
	if !u.EmailVerified {
		t.Error("验证通过后 email_verified 必须为 true")
	}
	if u.UpdatedAt == "2026-01-01T00:00:00Z" {
		t.Error("验证邮箱必须推进 updated_at")
	}
}

func TestVerifyEmail_WrongCode(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", Email: "alice@example.com", IsActive: true}}

	rec := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.SendEmailCode)).ServeHTTP(rec, signedReq(t, h, "u1", "POST", "/oauth/email/send", nil))

	body := `{"code":"000000"}`
	rec2 := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.VerifyEmail)).ServeHTTP(rec2, signedReq(t, h, "u1", "POST", "/oauth/email/verify", bytes.NewReader([]byte(body))))
	if rec2.Code == http.StatusOK {
		t.Fatalf("错误验证码不能通过: %s", rec2.Body.String())
	}

	u, _ := h.findUserByID("u1")
	if u != nil && u.EmailVerified {
		t.Error("错误验证码不得置 email_verified")
	}
}
