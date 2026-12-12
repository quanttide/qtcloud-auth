package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

// requestDeviceCode 走一遍 /oauth/device_authorization，返回设备码与短码。
func requestDeviceCode(t *testing.T, h *AuthHandler) (string, string) {
	t.Helper()
	form := url.Values{"client_id": {"qtcloud-read-cli"}, "scope": {"records:write"}}
	r := httptest.NewRequest("POST", "/oauth/device_authorization", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.DeviceAuthorize(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("device_authorization = %d: %s", w.Code, w.Body.String())
	}
	var response deviceAuthorization
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.DeviceCode == "" || response.UserCode == "" || response.VerificationURI == "" {
		t.Fatalf("响应缺字段：%+v", response)
	}
	return response.DeviceCode, response.UserCode
}

// pollAfterInterval 清掉上次轮询时刻再轮，模拟等过一个间隔（测试里不等真的 5 秒）。
func pollAfterInterval(t *testing.T, h *AuthHandler, deviceCode string) *httptest.ResponseRecorder {
	t.Helper()
	if storer, ok := h.store.(*mockStorer); ok {
		for i := range storer.deviceCodes {
			storer.deviceCodes[i].LastPolledAt = nil
		}
	}
	return pollDeviceToken(t, h, deviceCode)
}

func pollDeviceToken(t *testing.T, h *AuthHandler, deviceCode string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{
		"grant_type":  {deviceCodeGrant},
		"device_code": {deviceCode},
	}
	r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Token(w, r)
	return w
}

// approveDevice 走中间件确认一次授权：claims 由 AuthMiddleware 注入。
func approveDevice(t *testing.T, h *AuthHandler, session, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/oauth/device/approve", strings.NewReader(body))
	if session != "" {
		r.Header.Set("Authorization", "Bearer "+session)
	}
	w := httptest.NewRecorder()
	h.AuthMiddleware(http.HandlerFunc(h.DeviceApprove)).ServeHTTP(w, r)
	return w
}

func TestDeviceFlowApprovesAndIssuesToken(t *testing.T) {
	h := newTestHandler(t)
	h.SetActivateURL("https://example.test/activate")
	session := loginGetToken(t, h)

	deviceCode, userCode := requestDeviceCode(t, h)

	if w := pollDeviceToken(t, h, deviceCode); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "authorization_pending") {
		t.Fatalf("未确认时应为 authorization_pending：%d %s", w.Code, w.Body.String())
	}

	body := `{"user_code":"` + strings.ToLower(strings.ReplaceAll(userCode, "-", "")) + `"}`
	if approved := approveDevice(t, h, session, body); approved.Code != http.StatusOK {
		t.Fatalf("approve = %d: %s", approved.Code, approved.Body.String())
	}

	w := pollAfterInterval(t, h, deviceCode)
	if w.Code != http.StatusOK {
		t.Fatalf("确认后应拿到令牌：%d %s", w.Code, w.Body.String())
	}
	var response struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
	}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.AccessToken == "" || response.TokenType != "Bearer" {
		t.Fatalf("响应不对：%+v", response)
	}

	// 设备码一次性：换过令牌就作废
	if w := pollAfterInterval(t, h, deviceCode); w.Code != http.StatusBadRequest {
		t.Fatalf("重放应为 400：%d %s", w.Code, w.Body.String())
	}
}

func TestDeviceFlowSlowsDown(t *testing.T) {
	h := newTestHandler(t)
	h.SetActivateURL("https://example.test/activate")
	deviceCode, _ := requestDeviceCode(t, h)

	// 第一次轮询记时刻，第二次紧接着再来就是过快
	pollDeviceToken(t, h, deviceCode)
	w := pollDeviceToken(t, h, deviceCode)
	if !strings.Contains(w.Body.String(), "slow_down") {
		t.Fatalf("应为 slow_down：%s", w.Body.String())
	}
}

func TestDeviceFlowDenied(t *testing.T) {
	h := newTestHandler(t)
	h.SetActivateURL("https://example.test/activate")
	session := loginGetToken(t, h)
	deviceCode, userCode := requestDeviceCode(t, h)

	body := `{"user_code":"` + userCode + `","deny":true}`
	approveDevice(t, h, session, body)

	w := pollAfterInterval(t, h, deviceCode)
	if !strings.Contains(w.Body.String(), "access_denied") {
		t.Fatalf("应为 access_denied：%s", w.Body.String())
	}
}

func TestDeviceApproveRequiresLogin(t *testing.T) {
	h := newTestHandler(t)
	h.SetActivateURL("https://example.test/activate")
	_, userCode := requestDeviceCode(t, h)

	body := `{"user_code":"` + userCode + `"}`
	if w := approveDevice(t, h, "", body); w.Code != http.StatusUnauthorized {
		t.Fatalf("没有登录态应为 401：%d", w.Code)
	}
}

func TestDeviceAuthorizeNeedsActivateURL(t *testing.T) {
	h := newTestHandler(t)
	form := url.Values{"client_id": {"qtcloud-read-cli"}}
	r := httptest.NewRequest("POST", "/oauth/device_authorization", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.DeviceAuthorize(w, r)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("未配确认页地址应为 503：%d %s", w.Code, w.Body.String())
	}
}

func TestDeviceCodeExpires(t *testing.T) {
	h := newTestHandler(t)
	h.SetActivateURL("https://example.test/activate")
	deviceCode, _ := requestDeviceCode(t, h)

	storer := h.store.(*mockStorer)
	for i := range storer.deviceCodes {
		storer.deviceCodes[i].Status = model.DevicePending
		storer.deviceCodes[i].ExpiresAt = storer.deviceCodes[i].ExpiresAt.Add(-24 * 60 * 60 * 1e9)
	}

	w := pollAfterInterval(t, h, deviceCode)
	if !strings.Contains(w.Body.String(), "expired_token") {
		t.Fatalf("应为 expired_token：%s", w.Body.String())
	}
}
