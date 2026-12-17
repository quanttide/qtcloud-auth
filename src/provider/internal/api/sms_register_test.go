package api

// 短信验证码注册（POST /oauth/sms/register）：手机号 + 验证码 + 密码，验证码首登建号并写入密码。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

func smsRegisterRequest(phone, code, password string) *http.Request {
	body, _ := json.Marshal(map[string]string{"phone": phone, "code": code, "password": password})
	req := httptest.NewRequest("POST", "/oauth/sms/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// 成功注册：建号写密码、手机已验证、返回令牌、发 Created 事件，随后可密码登录。
func TestRegisterBySMS_Success(t *testing.T) {
	h, pub := newEventTestHandler(t)
	code := sendCodeFor(t, h, "13900139020")

	w := httptest.NewRecorder()
	h.RegisterBySMS(w, smsRegisterRequest("13900139020", code, "secret1"))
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
		t.Fatal("access_token is empty")
	}

	u, err := h.findUserByPhone("13900139020")
	if err != nil || u == nil {
		t.Fatalf("find user: %v %+v", err, u)
	}
	if u.Username != "13900139020" || !u.PhoneVerified || u.PasswordHash == "" {
		t.Errorf("user = %+v, want 手机号为用户名、已验证、有密码哈希", u)
	}
	if !verifyPassword("secret1", u.PasswordHash) {
		t.Error("password hash 不匹配")
	}
	assertEvents(t, pub, []struct{ Type, Sub string }{{events.Created, u.ID}})

	// 注册后可密码登录：手机号 + 密码
	form := url.Values{"grant_type": {"password"}, "username": {"13900139020"}, "password": {"secret1"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	h.Token(w2, r)
	if w2.Code != http.StatusOK {
		t.Errorf("password login after register: status = %d, body=%s", w2.Code, w2.Body.String())
	}

	// 验证码一次性：同一个码再次注册失败（已消费 → invalid_grant）
	w3 := httptest.NewRecorder()
	h.RegisterBySMS(w3, smsRegisterRequest("13900139020", code, "secret1"))
	if w3.Code != http.StatusBadRequest {
		t.Errorf("code reuse: status = %d, want 400", w3.Code)
	}
}

// 验证码错误/过期 400 invalid_grant，且不建号。
func TestRegisterBySMS_WrongCode(t *testing.T) {
	h := newTestHandler(t)
	w := httptest.NewRecorder()
	h.RegisterBySMS(w, smsRegisterRequest("13900139021", "000000", "secret1"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	if u, _ := h.findUserByPhone("13900139021"); u != nil {
		t.Error("验证码错误不应建号")
	}
}

// 手机号已注册 409 phone_taken（验证码先验证再查重，不泄露注册状态）。
func TestRegisterBySMS_PhoneTaken(t *testing.T) {
	h := newTestHandler(t)
	code := sendCodeFor(t, h, "13900139022")
	w := httptest.NewRecorder()
	h.RegisterBySMS(w, smsRegisterRequest("13900139022", code, "secret1"))
	if w.Code != http.StatusOK {
		t.Fatalf("first register: status = %d, body=%s", w.Code, w.Body.String())
	}

	// 新验证码直接写入 mock 存储（避开 60 秒重发间隔）
	st := h.store.(*mockStorer)
	st.codes = append(st.codes, model.VerificationCode{
		ID:        "c-taken",
		Phone:     "13900139022",
		Code:      "654321",
		ExpiresAt: time.Now().Add(time.Hour).Format(time.RFC3339),
	})
	w2 := httptest.NewRecorder()
	h.RegisterBySMS(w2, smsRegisterRequest("13900139022", "654321", "secret1"))
	if w2.Code != http.StatusConflict {
		t.Fatalf("phone taken: status = %d, want 409 (body=%s)", w2.Code, w2.Body.String())
	}
	if !strings.Contains(w2.Body.String(), "phone_taken") {
		t.Errorf("body = %s, want phone_taken", w2.Body.String())
	}
}

// 密码少于 6 位 400。
func TestRegisterBySMS_PasswordTooShort(t *testing.T) {
	h := newTestHandler(t)
	w := httptest.NewRecorder()
	h.RegisterBySMS(w, smsRegisterRequest("13900139023", "123456", "123"))
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

// 手机号格式无效 400。
func TestRegisterBySMS_InvalidPhone(t *testing.T) {
	h := newTestHandler(t)
	w := httptest.NewRecorder()
	h.RegisterBySMS(w, smsRegisterRequest("abc", "123456", "secret1"))
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

// 验证码注册是正门，不受 REGISTRATION_DISABLED（免验证旁门开关）影响。
func TestRegisterBySMS_NotBlockedByRegistrationDisabled(t *testing.T) {
	h := newTestHandler(t)
	h.SetRegistrationDisabled(true)
	code := sendCodeFor(t, h, "13900139024")
	w := httptest.NewRecorder()
	h.RegisterBySMS(w, smsRegisterRequest("13900139024", code, "secret1"))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
}
