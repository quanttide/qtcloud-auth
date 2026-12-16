package api

// 注册开关：REGISTRATION_DISABLED 开启时免验证注册旁门关闭（docs/dev-guide/registration.md）。
// 建号统一走验证码首登（grant_type=sms_code），那条路径不受开关影响。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 开关开启：注册 403 access_denied，不建号、不发事件。
func TestRegister_Disabled(t *testing.T) {
	h, pub := newEventTestHandler(t)
	h.SetRegistrationDisabled(true)

	body := `{"username":"blocked","password":"secret1"}`
	w := httptest.NewRecorder()
	h.Register(w, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error != "access_denied" {
		t.Errorf("error = %q, want access_denied", resp.Error)
	}
	if st := h.store.(*mockStorer); len(st.users) != 0 {
		t.Errorf("开关开启时不得建号，got %d users", len(st.users))
	}
	if len(pub.got) != 0 {
		t.Errorf("拒绝注册不发事件, got %+v", pub.got)
	}
}

// 开关默认关闭：注册照常（防开关误伤默认行为）。
func TestRegister_EnabledByDefault(t *testing.T) {
	h := newTestHandler(t)

	body := `{"username":"openreg","password":"secret1"}`
	w := httptest.NewRecorder()
	h.Register(w, httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
}

// 开关不影响验证码首登建号：这是唯一保留的建号通路。
func TestRegister_DisabledDoesNotBlockSMSFirstLogin(t *testing.T) {
	h := newTestHandler(t)
	h.SetRegistrationDisabled(true)

	req := httptest.NewRequest("POST", "/oauth/sms/send", bytes.NewReader([]byte(`{"phone":"13900139005"}`)))
	req.Header.Set("Content-Type", "application/json")
	h.SendCode(httptest.NewRecorder(), req)
	code := lastCode(h.store.(*mockStorer))

	form := `grant_type=sms_code&phone=13900139005&code=` + code
	w := httptest.NewRecorder()
	tokenReq := httptest.NewRequest("POST", "/oauth/token", bytes.NewReader([]byte(form)))
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Token(w, tokenReq)
	if w.Code != http.StatusOK {
		t.Fatalf("验证码首登应不受开关影响: %d %s", w.Code, w.Body.String())
	}
	u, err := h.findUserByPhone("13900139005")
	if err != nil || u == nil {
		t.Fatalf("验证码首登应建号: %v %+v", err, u)
	}
}
