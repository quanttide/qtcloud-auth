package api

// 绑定手机号：存量账号补验手机的唯一通路（docs/dev-guide/legacy-accounts.md）。
// 验证码是人机门；换绑登录凭证属敏感操作，只认登录态（LoginOnly）。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

// sendCodeFor 走发送端点拿一条真实验证码（校验只认存储里已发的码）。
func sendCodeFor(t *testing.T, h *AuthHandler, phone string) string {
	t.Helper()
	req := httptest.NewRequest("POST", "/oauth/sms/send",
		bytes.NewReader([]byte(`{"phone":"`+phone+`"}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SendCode(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("发送验证码: %d %s", w.Code, w.Body.String())
	}
	st := h.store.(*mockStorer)
	for i := len(st.codes) - 1; i >= 0; i-- {
		if st.codes[i].Phone == phone && !st.codes[i].Used {
			return st.codes[i].Code
		}
	}
	t.Fatal("未拿到验证码")
	return ""
}

func bindRequest(token, phone, code string) *http.Request {
	body := `{"phone":"` + phone + `","code":"` + code + `"}`
	req := httptest.NewRequest("POST", "/oauth/phone/bind", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

// 成功绑定：写 phone、phone_verified 置真、验证码一次性消费、发 Updated 事件。
func TestBindPhone_Success(t *testing.T) {
	h, pub := newEventTestHandler(t)
	token, uid := registerAndLogin(t, h, "bindme")
	code := sendCodeFor(t, h, "13900139010")

	// 注册事件已验过（events_test.go），这里只看绑定这一笔
	pub.got = nil

	w := httptest.NewRecorder()
	h.BindPhone(w, authedRequest(bindRequest(token, "13900139010", code), h, token))
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (%s)", w.Code, w.Body.String())
	}

	u, err := h.findUserByID(uid)
	if err != nil || u == nil {
		t.Fatalf("find user: %v %+v", err, u)
	}
	if u.Phone != "13900139010" || !u.PhoneVerified {
		t.Errorf("phone = %q verified = %v, want 绑定并已验证", u.Phone, u.PhoneVerified)
	}

	// 验证码一次性：同一个码第二次绑定失败
	w2 := httptest.NewRecorder()
	h.BindPhone(w2, authedRequest(bindRequest(token, "13900139010", code), h, token))
	if w2.Code != http.StatusBadRequest {
		t.Errorf("同一验证码复用: status = %d, want 400", w2.Code)
	}

	assertEvents(t, pub, []struct{ Type, Sub string }{{events.Updated, uid}})
}

// 验证码错误 400。
func TestBindPhone_WrongCode(t *testing.T) {
	h := newTestHandler(t)
	token, _ := registerAndLogin(t, h, "bindwrong")
	sendCodeFor(t, h, "13900139011")

	w := httptest.NewRecorder()
	h.BindPhone(w, authedRequest(bindRequest(token, "13900139011", "000000"), h, token))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (%s)", w.Code, w.Body.String())
	}
}

// 手机号被其他账号占用 409 phone_taken。
func TestBindPhone_PhoneTaken(t *testing.T) {
	h := newTestHandler(t)
	// 占号账号：注册时就带手机号
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register",
			bytes.NewReader([]byte(`{"username":"owner","password":"secret1","phone":"13900139012"}`))))

	token, _ := registerAndLogin(t, h, "bindertaken")
	sendCodeFor(t, h, "13900139012")

	w := httptest.NewRecorder()
	h.BindPhone(w, authedRequest(bindRequest(token, "13900139012", lastCode(h.store.(*mockStorer))), h, token))
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409 (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "phone_taken" {
		t.Errorf("error = %q, want phone_taken", resp.Error)
	}
}

// 绑定自己当前的手机号（重绑同号）不冲突，允许。
func TestBindPhone_RebindSamePhone(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"rebind","password":"secret1","phone":"13900139013"}`
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
	token, _ := registerAndLogin(t, h, "rebind")
	code := sendCodeFor(t, h, "13900139013")

	w := httptest.NewRecorder()
	h.BindPhone(w, authedRequest(bindRequest(token, "13900139013", code), h, token))
	if w.Code != http.StatusNoContent {
		t.Fatalf("重绑同号: status = %d, want 204 (%s)", w.Code, w.Body.String())
	}
}

// 只认登录态：长期令牌（PAT）401 login_required。走完整中间件链（LoginOnly 在路由层挂）。
func TestBindPhone_RejectsPersonalToken(t *testing.T) {
	h := newTestHandler(t)
	_, uid := registerAndLogin(t, h, "patuser")

	plain := "qtpat_" + "bindpat-token-plain"
	hash := hashCode(plain)
	st := h.store.(*mockStorer)
	st.tokens = append(st.tokens, model.PersonalToken{
		ID: "p1", UserID: uid, Name: "test", Prefix: plain[:10], Hash: hash,
	})

	sendCodeFor(t, h, "13900139014")
	chain := h.LoginOnlyMiddleware(http.HandlerFunc(h.BindPhone))
	w := httptest.NewRecorder()
	chain.ServeHTTP(w, bindRequest(plain, "13900139014", lastCode(st)))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("PAT 绑定: status = %d, want 401 (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "login_required" {
		t.Errorf("error = %q, want login_required", resp.Error)
	}
}

// 未认证 401。
func TestBindPhone_Unauthenticated(t *testing.T) {
	h := newTestHandler(t)
	w := httptest.NewRecorder()
	h.BindPhone(w, bindRequest("", "13900139015", "123456"))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

// 手机号格式非法 400。
func TestBindPhone_InvalidPhone(t *testing.T) {
	h := newTestHandler(t)
	token, _ := registerAndLogin(t, h, "bindbad")

	w := httptest.NewRecorder()
	h.BindPhone(w, authedRequest(bindRequest(token, "12345", "123456"), h, token))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

// 绑定成功的账号立即可以用手机验证码登录（补验的闭环）。
func TestBindPhone_ThenSMSLogin(t *testing.T) {
	h := newTestHandler(t)
	token, _ := registerAndLogin(t, h, "bindlogin")
	code := sendCodeFor(t, h, "13900139016")

	w := httptest.NewRecorder()
	h.BindPhone(w, authedRequest(bindRequest(token, "13900139016", code), h, token))
	if w.Code != http.StatusNoContent {
		t.Fatalf("绑定: %d %s", w.Code, w.Body.String())
	}

	// 该手机号此前不属于任何账号，绑定后验证码登录应命中既有账号而不是新建
	// （60s 重发间隔：把上一条码的创建时间拨回窗口外）
	st := h.store.(*mockStorer)
	st.codes[len(st.codes)-1].CreatedAt = time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	code2 := sendCodeFor(t, h, "13900139016")
	form := `grant_type=sms_code&phone=13900139016&code=` + code2
	w2 := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/oauth/token", bytes.NewReader([]byte(form)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Token(w2, req)
	if w2.Code != http.StatusOK {
		t.Fatalf("验证码登录: %d %s", w2.Code, w2.Body.String())
	}
	u, _ := h.findUserByUsername("bindlogin")
	if u == nil || u.PhoneVerified != true {
		t.Errorf("登录应命中绑定后的账号: %+v", u)
	}
	if _, err := h.findUserByPhone("13900139016"); err != nil {
		t.Errorf("findUserByPhone: %v", err)
	}
	if st := h.store.(*mockStorer); len(st.users) != 1 {
		t.Errorf("不应新建账号, users = %d", len(st.users))
	}
}
