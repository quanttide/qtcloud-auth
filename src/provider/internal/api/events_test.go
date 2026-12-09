package api

// 事件埋点测试：验证六条写路径各自发出正确的事件类型与 subject。
// 只验「发了什么」，不验传输——传输归 internal/events 包的测试。

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-auth/internal/events"
)

// recordingPublisher 收集事件，断言用。
type recordingPublisher struct {
	got []events.Event
}

func (p *recordingPublisher) Publish(_ context.Context, e events.Event) error {
	p.got = append(p.got, e)
	return nil
}

// newEventTestHandler 建 handler 并接上记录型发布器。
func newEventTestHandler(t *testing.T) (*AuthHandler, *recordingPublisher) {
	t.Helper()
	h := newTestHandler(t)
	pub := &recordingPublisher{}
	h.SetEmitter(events.New(pub))
	return h, pub
}

// assertEvents 断言事件序列的类型与 subject。
func assertEvents(t *testing.T, pub *recordingPublisher, want []struct{ Type, Sub string }) {
	t.Helper()
	if len(pub.got) != len(want) {
		t.Fatalf("事件条数 = %d, want %d (%+v)", len(pub.got), len(want), pub.got)
	}
	for i, w := range want {
		if pub.got[i].Type != w.Type || pub.got[i].Subject != w.Sub {
			t.Errorf("事件[%d] = (%s, %s), want (%s, %s)",
				i, pub.got[i].Type, pub.got[i].Subject, w.Type, w.Sub)
		}
	}
}

func TestEventOnRegister(t *testing.T) {
	h, pub := newEventTestHandler(t)

	body := `{"username":"evreg","password":"secret1"}`
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	u, err := h.findUserByUsername("evreg")
	if err != nil || u == nil {
		t.Fatalf("find user: %v %+v", err, u)
	}
	assertEvents(t, pub, []struct{ Type, Sub string }{{events.Created, u.ID}})
}

// 注册失败不发事件。
func TestNoEventOnRegisterConflict(t *testing.T) {
	h, pub := newEventTestHandler(t)
	body := `{"username":"evdup","password":"secret1"}`
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
	pub.got = nil
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
	if len(pub.got) != 0 {
		t.Fatalf("注册冲突不该发事件, got %+v", pub.got)
	}
}

// 验证码首次登录即建号：也是 created。
func TestEventOnSMSFirstLogin(t *testing.T) {
	h, pub := newEventTestHandler(t)

	// 走发送验证码路径拿到真实 code（校验器只看内存中已发的码）
	req := httptest.NewRequest("POST", "/oauth/sms/send", strings.NewReader(`{"phone":"13900139001"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SendCode(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("发送验证码: %d %s", w.Code, w.Body.String())
	}
	code := ""
	for _, vc := range h.store.(*mockStorer).codes {
		if vc.Phone == "13900139001" {
			code = vc.Code
		}
	}
	if code == "" {
		t.Fatal("未拿到验证码")
	}

	form := url.Values{"grant_type": {"sms_code"}, "phone": {"13900139001"}, "code": {code}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Token(httptest.NewRecorder(), r)

	u, err := h.findUserByPhone("13900139001")
	if err != nil || u == nil {
		t.Fatalf("find user: %v %+v", err, u)
	}
	assertEvents(t, pub, []struct{ Type, Sub string }{{events.Created, u.ID}})
}

// 辅助：注册 + 登录，返回 token 与 userID。
func registerAndLogin(t *testing.T, h *AuthHandler, username string) (string, string) {
	t.Helper()
	body := `{"username":"` + username + `","password":"secret1"}`
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	form := url.Values{"grant_type": {"password"}, "username": {username}, "password": {"secret1"}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.AccessToken == "" {
		t.Fatal("登录失败，无 token")
	}
	claims, err := h.parseToken(resp.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		t.Fatal("token 缺 sub")
	}
	return resp.AccessToken, sub
}

func authedRequest(r *http.Request, h *AuthHandler, token string) *http.Request {
	claims, _ := h.parseToken(token)
	r.Header.Set("Authorization", "Bearer "+token)
	return r.WithContext(context.WithValue(r.Context(), ClaimsKey, claims))
}

func TestEventOnProfileUpdate(t *testing.T) {
	h, pub := newEventTestHandler(t)
	token, sub := registerAndLogin(t, h, "evprofile")
	pub.got = nil

	req := httptest.NewRequest("POST", "/userinfo", strings.NewReader(`{"nickname":"新名字"}`))
	w := httptest.NewRecorder()
	h.UpdateUserInfo(w, authedRequest(req, h, token))
	if w.Code != http.StatusOK {
		t.Fatalf("update: %d %s", w.Code, w.Body.String())
	}
	assertEvents(t, pub, []struct{ Type, Sub string }{{events.Updated, sub}})
}

func TestEventOnPasswordChange(t *testing.T) {
	h, pub := newEventTestHandler(t)
	token, sub := registerAndLogin(t, h, "evpass")
	pub.got = nil

	req := httptest.NewRequest("POST", "/oauth/password/change",
		strings.NewReader(`{"old_password":"secret1","new_password":"secret2"}`))
	w := httptest.NewRecorder()
	h.ChangePassword(w, authedRequest(req, h, token))
	if w.Code != http.StatusOK {
		t.Fatalf("change: %d %s", w.Code, w.Body.String())
	}
	assertEvents(t, pub, []struct{ Type, Sub string }{{events.PasswordChanged, sub}})
}

// 旧密码错：不发事件。
func TestNoEventOnWrongOldPassword(t *testing.T) {
	h, pub := newEventTestHandler(t)
	token, _ := registerAndLogin(t, h, "evpassbad")
	pub.got = nil

	req := httptest.NewRequest("POST", "/oauth/password/change",
		strings.NewReader(`{"old_password":"wrong","new_password":"secret2"}`))
	h.ChangePassword(httptest.NewRecorder(), authedRequest(req, h, token))
	if len(pub.got) != 0 {
		t.Fatalf("改密失败不该发事件, got %+v", pub.got)
	}
}

// 管理端点四条写路径：删号发 deleted，改角色/用户名/邮箱各发一条 updated。
func TestEventsOnAdminWrites(t *testing.T) {
	h, pub := newEventTestHandler(t)
	admin := NewAdminHandler(h.store, h, "admin-tok")

	_, sub := registerAndLogin(t, h, "evadm")
	pub.got = nil

	do := func(method, login, suffix, body string) {
		var req *http.Request
		path := "/admin/users/" + login + suffix
		if body == "" {
			req = httptest.NewRequest(method, path, nil)
		} else {
			req = httptest.NewRequest(method, path, strings.NewReader(body))
		}
		req.Header.Set("X-Admin-Token", "admin-tok")
		req.SetPathValue("login", login)
		w := httptest.NewRecorder()
		switch suffix {
		case "/role":
			admin.handleSetRole(w, req)
		case "/username":
			admin.handleSetUsername(w, req)
		case "/email":
			admin.handleSetEmail(w, req)
		case "":
			admin.handleDeleteUser(w, req)
		}
		if w.Code != http.StatusNoContent {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
	}

	do("PUT", "evadm", "/role", `{"role":""}`)
	do("PUT", "evadm", "/email", `{"email":"evadm@example.com"}`)
	// 改用户名后登录标识就变了，后续操作按新用户名
	do("PUT", "evadm", "/username", `{"username":"evadm2"}`)
	do("DELETE", "evadm2", "", "")

	want := []struct{ Type, Sub string }{
		{events.Updated, sub},
		{events.Updated, sub},
		{events.Updated, sub},
		{events.Deleted, sub},
	}
	assertEvents(t, pub, want)
}
