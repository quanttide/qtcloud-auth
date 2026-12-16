package api

// 验证码日配额：同一手机号、同一来源 IP 各有每日上限，超限 429（docs/dev-guide/verification-code.md）。
// 发短信是花钱的动作，滥发即短信轰炸；阈值按人工速率校准，Agent 与人共用 IP 也不误伤日常使用。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

const testIP = "203.0.113.9"

// 在共享存储里预置 n 条 24h 窗口内的验证码记录。
func seedCodes(st *mockStorer, phone, ip string, n int, age time.Duration) {
	created := time.Now().Add(-age).Format(time.RFC3339)
	expires := time.Now().Add(codeTTL).Format(time.RFC3339)
	for i := 0; i < n; i++ {
		st.codes = append(st.codes, model.VerificationCode{
			Phone:     phone,
			Code:      "00000" + string(rune('0'+i%10)),
			IP:        ip,
			ExpiresAt: expires,
			CreatedAt: created,
		})
	}
}

func sendCodeRequest(phone string, withIP bool) *http.Request {
	req := httptest.NewRequest("POST", "/oauth/sms/send",
		bytes.NewReader([]byte(`{"phone":"`+phone+`"}`)))
	req.Header.Set("Content-Type", "application/json")
	if withIP {
		req.Header.Set("X-Forwarded-For", testIP)
	}
	return req
}

// 同一手机号达到日配额上限后再发即 429。
func TestSendCode_PhoneDailyLimit(t *testing.T) {
	h := newTestHandler(t)
	st := h.store.(*mockStorer)
	seedCodes(st, "13900139001", "198.51.100.1", smsPhoneDailyLimit, time.Hour)

	w := httptest.NewRecorder()
	h.SendCode(w, sendCodeRequest("13900139001", false))
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Error string `json:"error"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "rate_limit" {
		t.Errorf("error = %q, want rate_limit", resp.Error)
	}
}

// 未达上限时照常发送：9 条后第 10 条允许，之后才拦。
func TestSendCode_PhoneDailyLimitBoundary(t *testing.T) {
	h := newTestHandler(t)
	st := h.store.(*mockStorer)
	seedCodes(st, "13900139002", "198.51.100.2", smsPhoneDailyLimit-1, time.Hour)

	w := httptest.NewRecorder()
	h.SendCode(w, sendCodeRequest("13900139002", false))
	if w.Code != http.StatusOK {
		t.Fatalf("第 %d 条应放行: %d %s", smsPhoneDailyLimit, w.Code, w.Body.String())
	}

	w2 := httptest.NewRecorder()
	// 60s 重发间隔会先拦：预置一条更旧的码绕开 60s 检查再测日配额
	st.codes[len(st.codes)-1].CreatedAt = time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	h.SendCode(w2, sendCodeRequest("13900139002", false))
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("超过日配额应 429: %d %s", w2.Code, w2.Body.String())
	}
}

// 超出 24h 窗口的记录不计入日配额。
func TestSendCode_DailyWindowExpiry(t *testing.T) {
	h := newTestHandler(t)
	st := h.store.(*mockStorer)
	seedCodes(st, "13900139003", "198.51.100.3", smsPhoneDailyLimit, 25*time.Hour)

	w := httptest.NewRecorder()
	h.SendCode(w, sendCodeRequest("13900139003", false))
	if w.Code != http.StatusOK {
		t.Fatalf("窗口外的记录不应计数: %d %s", w.Code, w.Body.String())
	}
}

// 同一来源 IP 达到日配额上限后再发即 429（换手机号也拦——IP 是发码成本的控制阀）。
func TestSendCode_IPDailyLimit(t *testing.T) {
	h := newTestHandler(t)
	st := h.store.(*mockStorer)
	seedCodes(st, "13900139004", testIP, smsIPDailyLimit, time.Hour)

	w := httptest.NewRecorder()
	h.SendCode(w, sendCodeRequest("13900139100", true))
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 (%s)", w.Code, w.Body.String())
	}
}

// 发送成功时记录来源 IP（X-Forwarded-For 首跳优先）。
func TestSendCode_RecordsIP(t *testing.T) {
	h := newTestHandler(t)

	h.SendCode(httptest.NewRecorder(), sendCodeRequest("13900139006", true))
	st := h.store.(*mockStorer)
	if got := st.codes[len(st.codes)-1].IP; got != testIP {
		t.Errorf("code IP = %q, want %q", got, testIP)
	}

	// 无 X-Forwarded-For 时取 RemoteAddr 的 host 部分
	h.SendCode(httptest.NewRecorder(), sendCodeRequest("13900139007", false))
	got := st.codes[len(st.codes)-1].IP
	if got == "" || got == testIP {
		t.Errorf("RemoteAddr 分支 IP = %q, want httptest 默认主机", got)
	}
}
