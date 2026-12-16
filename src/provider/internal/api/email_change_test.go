package api

// 换邮箱：发码到新邮箱 → 校验 → 替换邮箱并置已验证；邮箱被占用 409，只认登录态。

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

// sendEmailChange 走 LoginOnly 中间件调用「给新邮箱发码」。
func sendEmailChange(t *testing.T, h *AuthHandler, userID, email string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"email":"` + email + `"}`
	req := signedReq(t, h, userID, "POST", "/oauth/email/change", bytes.NewReader([]byte(body)))
	rec := httptest.NewRecorder()
	h.LoginOnlyMiddleware(http.HandlerFunc(h.SendEmailChangeCode)).ServeHTTP(rec, req)
	return rec
}

// verifyEmailChange 走 LoginOnly 中间件调用「校验并换邮箱」。
func verifyEmailChange(t *testing.T, h *AuthHandler, userID, email, code string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"email":"` + email + `","code":"` + code + `"}`
	req := signedReq(t, h, userID, "POST", "/oauth/email/change/verify", bytes.NewReader([]byte(body)))
	rec := httptest.NewRecorder()
	h.LoginOnlyMiddleware(http.HandlerFunc(h.VerifyEmailChange)).ServeHTTP(rec, req)
	return rec
}

func TestEmailChange_Flow(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{
		ID: "u1", Username: "alice", Email: "old@example.com", IsActive: true,
		CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-01T00:00:00Z",
	}}

	rec := sendEmailChange(t, h, "u1", "new@example.com")
	if rec.Code != http.StatusOK {
		t.Fatalf("send status = %d, body=%s", rec.Code, rec.Body.String())
	}
	codes, err := h.listCodes()
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 1 || codes[0].Email != "new@example.com" || codes[0].Code == "" {
		t.Fatalf("验证码未按新邮箱落库: %+v", codes)
	}

	wrong := verifyEmailChange(t, h, "u1", "new@example.com", "000000")
	if wrong.Code != http.StatusBadRequest {
		t.Fatalf("wrong code status = %d, body=%s", wrong.Code, wrong.Body.String())
	}

	ok := verifyEmailChange(t, h, "u1", "new@example.com", codes[0].Code)
	if ok.Code != http.StatusOK {
		t.Fatalf("verify status = %d, body=%s", ok.Code, ok.Body.String())
	}
	u, err := h.findUserByID("u1")
	if err != nil || u == nil {
		t.Fatalf("user not found: %v", err)
	}
	if u.Email != "new@example.com" {
		t.Errorf("email = %q, want new@example.com", u.Email)
	}
	if !u.EmailVerified {
		t.Error("换邮箱验证通过后 email_verified 必须为 true")
	}
	if u.UpdatedAt == "2026-01-01T00:00:00Z" {
		t.Error("换邮箱必须推进 updated_at")
	}
	if old, _ := h.findUserByLogin("old@example.com"); old != nil {
		t.Error("旧邮箱不应再能查到账号")
	}
	if got, _ := h.findUserByLogin("new@example.com"); got == nil || got.ID != "u1" {
		t.Error("新邮箱必须能查到账号")
	}
}

func TestEmailChange_EmailTaken(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{
		{ID: "u1", Username: "alice", Email: "old@example.com", IsActive: true},
		{ID: "u2", Username: "bob", Email: "taken@example.com", IsActive: true},
	}

	rec := sendEmailChange(t, h, "u1", "taken@example.com")
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "email_taken") {
		t.Errorf("body = %s, want email_taken", rec.Body.String())
	}
}

func TestEmailChange_UnchangedAndInvalid(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", Email: "old@example.com", IsActive: true}}

	same := sendEmailChange(t, h, "u1", "old@example.com")
	if same.Code != http.StatusBadRequest {
		t.Fatalf("unchanged status = %d, want 400: %s", same.Code, same.Body.String())
	}
	invalid := sendEmailChange(t, h, "u1", "nope")
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid email status = %d, want 400: %s", invalid.Code, invalid.Body.String())
	}
}

func TestEmailChange_SenderErrorCleansUpCode(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", Email: "old@example.com", IsActive: true}}
	h.SetEmailSender(&mockEmailSender{err: fmt.Errorf("mail down")})

	rec := sendEmailChange(t, h, "u1", "new@example.com")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	codes, _ := h.listCodes()
	if len(codes) != 0 {
		t.Fatalf("发送失败不得留下验证码记录，got %d", len(codes))
	}
}

func TestEmailChange_RejectsPersonalToken(t *testing.T) {
	h, st := testHandlerWithStorer(t)
	st.users = []model.User{{ID: "u1", Username: "alice", Email: "old@example.com", IsActive: true}}
	session := tokenFor(t, h, "u1")
	pat := createPAT(t, h, session)

	body := `{"email":"new@example.com"}`
	req := httptest.NewRequest("POST", "/oauth/email/change", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+pat)
	rec := httptest.NewRecorder()
	h.LoginOnlyMiddleware(http.HandlerFunc(h.SendEmailChangeCode)).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("PAT 换邮箱应 401: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "login_required") {
		t.Errorf("body = %s, want login_required", rec.Body.String())
	}
}
