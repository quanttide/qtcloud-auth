package api

// 密码登录失败锁定：同一账号连续 5 次密码错误锁定 15 分钟（docs/dev-guide/login.md）。
// 计数按用户 ID 记账：用户名/邮箱/手机号任一形式登录失败都计到同一处。
// 锁定期对外一律 invalid_grant，与停用账号同一口径，不泄露锁定状态。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

// passwordLogin 用给定的用户名/密码走一次密码授权，返回 HTTP 状态码。
func passwordLogin(t *testing.T, h *AuthHandler, username, password string) int {
	t.Helper()
	form := url.Values{"grant_type": {"password"}, "username": {username}, "password": {password}}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)
	return w.Code
}

func registerUser(t *testing.T, h *AuthHandler, username string) {
	t.Helper()
	body := `{"username":"` + username + `","password":"secret1"}`
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))
}

// 连续 5 次密码错误即锁定：锁定期内正确密码也拒绝，且错误码不变（invalid_grant）。
func TestPasswordLockout_LocksAfterFiveFailures(t *testing.T) {
	h := newTestHandler(t)
	registerUser(t, h, "lockme")

	for i := 1; i <= loginFailureLimit; i++ {
		if got := passwordLogin(t, h, "lockme", fmt.Sprintf("wrong%d", i)); got != http.StatusBadRequest {
			t.Fatalf("第 %d 次错误密码: status = %d, want 400", i, got)
		}
	}

	// 锁定已触发
	if !h.loginLocked(findUserID(t, h, "lockme")) {
		t.Fatal("5 次失败后应处于锁定期")
	}

	// 锁定期内正确密码同样拒绝，对外仍是 400 invalid_grant（状态码即口径）
	if got := passwordLogin(t, h, "lockme", "secret1"); got != http.StatusBadRequest {
		t.Fatalf("锁定期内正确密码: status = %d, want 400", got)
	}
}

// 锁定到期后正确密码恢复可用，且旧计数清零。
func TestPasswordLockout_ExpiresAndRecovers(t *testing.T) {
	h := newTestHandler(t)
	registerUser(t, h, "recover")
	uid := findUserID(t, h, "recover")

	for i := 0; i < loginFailureLimit; i++ {
		passwordLogin(t, h, "recover", "wrong")
	}
	if !h.loginLocked(uid) {
		t.Fatal("应处于锁定期")
	}

	// 把锁定截止时间拨到过去（模拟 15 分钟后）
	st := h.store.(*mockStorer)
	past := time.Now().Add(-time.Minute).Format(time.RFC3339)
	for i := range st.locks {
		st.locks[i].LockedUntil = past
	}

	// 到期后的第一次失败重新计数（从 1 开始），不立即再锁
	if got := passwordLogin(t, h, "recover", "wrong2"); got != http.StatusBadRequest {
		t.Fatalf("到期后首次失败: status = %d, want 400", got)
	}
	lock := h.findLoginLock(uid)
	if lock == nil || lock.FailedCount != 1 || lock.LockedUntil != "" {
		t.Fatalf("到期后应重新计数: %+v", lock)
	}

	// 正确密码登录成功
	if got := passwordLogin(t, h, "recover", "secret1"); got != http.StatusOK {
		t.Fatalf("到期后正确密码: status = %d, want 200", got)
	}
	if h.findLoginLock(uid) != nil {
		t.Error("成功登录后应清账")
	}
}

// 成功登录即清账：未达上限的失败不会累计到下一次。
func TestPasswordLockout_ResetOnSuccess(t *testing.T) {
	h := newTestHandler(t)
	registerUser(t, h, "resetme")
	uid := findUserID(t, h, "resetme")

	for i := 0; i < loginFailureLimit-1; i++ {
		passwordLogin(t, h, "resetme", "wrong")
	}
	if got := passwordLogin(t, h, "resetme", "secret1"); got != http.StatusOK {
		t.Fatalf("未锁定时正确密码: status = %d, want 200", got)
	}
	if h.findLoginLock(uid) != nil {
		t.Fatal("成功登录应清账")
	}

	// 清账后再失败 1 次：从 1 重新计，不锁定
	passwordLogin(t, h, "resetme", "wrong")
	if h.loginLocked(uid) {
		t.Fatal("清账后 1 次失败不应锁定")
	}
}

// 用户名/邮箱/手机号任一形式登录失败都计到同一账号。
func TestPasswordLockout_CountsAcrossLoginForms(t *testing.T) {
	h := newTestHandler(t)
	body := `{"username":"forms","password":"secret1","email":"forms@example.com","phone":"13900139008"}`
	h.Register(httptest.NewRecorder(),
		httptest.NewRequest("POST", "/oauth/register", bytes.NewReader([]byte(body))))

	// 用户名形式 3 次 + 邮箱形式 2 次 = 同一账号 5 次
	passwordLogin(t, h, "forms", "wrong1")
	passwordLogin(t, h, "forms", "wrong2")
	passwordLogin(t, h, "forms", "wrong3")
	passwordLogin(t, h, "forms@example.com", "wrong4")
	passwordLogin(t, h, "forms@example.com", "wrong5")

	uid := findUserID(t, h, "forms")
	if !h.loginLocked(uid) {
		t.Fatal("跨登录形式的失败应累计并触发锁定")
	}

	// 手机号形式登录同样被锁（错误口径不变，不泄露锁定状态）
	if got := passwordLogin(t, h, "13900139008", "secret1"); got != http.StatusBadRequest {
		t.Fatalf("锁定期内手机号形式登录: status = %d, want 400", got)
	}
}

// 成功登录清账同样覆盖锁定外的历史计数：失败 5 次前穿插成功，永不锁定。
func TestPasswordLockout_NeverLocksWithIntermittentSuccess(t *testing.T) {
	h := newTestHandler(t)
	registerUser(t, h, "intermit")

	for round := 0; round < 3; round++ {
		for i := 0; i < loginFailureLimit-1; i++ {
			passwordLogin(t, h, "intermit", "wrong")
		}
		if got := passwordLogin(t, h, "intermit", "secret1"); got != http.StatusOK {
			t.Fatalf("第 %d 轮成功登录: status = %d, want 200", round, got)
		}
	}
	if h.loginLocked(findUserID(t, h, "intermit")) {
		t.Fatal("穿插成功的失败不应触发锁定")
	}
}

// 停用账号优先级：锁定期与停用互不影响口径（都是 400）。
func TestPasswordLockout_DisabledAccountStillInvalidGrant(t *testing.T) {
	h := newTestHandler(t)
	registerUser(t, h, "deadacc")
	uid := findUserID(t, h, "deadacc")

	// 停用账号
	u, _ := h.findUserByID(uid)
	u.IsActive = false
	data, _ := json.Marshal(u)
	_ = h.store.Update("auth/users", uid, data)

	for i := 0; i < loginFailureLimit; i++ {
		passwordLogin(t, h, "deadacc", "wrong")
	}
	if got := passwordLogin(t, h, "deadacc", "secret1"); got != http.StatusBadRequest {
		t.Fatalf("停用 + 锁定: status = %d, want 400", got)
	}
}

func findUserID(t *testing.T, h *AuthHandler, username string) string {
	t.Helper()
	u, err := h.findUserByUsername(username)
	if err != nil || u == nil {
		t.Fatalf("find user %s: %v %+v", username, err, u)
	}
	return u.ID
}

// 防御性断言：模型字段序列化形状固定（共享存储里的 JSON 形状是跨实例契约）。
func TestLoginLock_JSONShape(t *testing.T) {
	lk := model.LoginLock{ID: "l1", UserID: "u1", FailedCount: 3,
		LastFailureAt: "2026-01-01T00:00:00Z", LockedUntil: "2026-01-01T00:15:00Z"}
	data, _ := json.Marshal(lk)
	want := `{"id":"l1","user_id":"u1","failed_count":3,"last_failure_at":"2026-01-01T00:00:00Z","locked_until":"2026-01-01T00:15:00Z"}`
	if string(data) != want {
		t.Errorf("JSON = %s, want %s", data, want)
	}
}
