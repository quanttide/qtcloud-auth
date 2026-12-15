package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

// 设备授权（RFC 8628）：给没法开浏览器的命令行、连接器、CI 申请令牌。
//
// 两个码分工：device_code 是设备自己留着的长随机串（库里只存哈希），
// user_code 是给人敲的短码（不做保密，认的是「屏幕上这台设备」）。
// 设备轮询 /oauth/token；人在浏览器上确认，确认这件事要有登录态，走 /oauth/device/approve。

const (
	// deviceCodeExpire 短码与设备码的有效期：10 分钟够人在手机上完成确认。
	deviceCodeExpire = 10 * time.Minute
	// deviceCodeInterval 轮询间隔（秒）；轮太快的按 slow_down 报，并要求加倍。
	deviceCodeInterval = 5
	// userCodeAlphabet 排掉易混的 0/O/1/I，供人直接念或敲。
	userCodeAlphabet = "BCDFGHJKLMNPQRSTVWXZ"
	// deviceCodeGrant RFC 8628 定义的 grant_type。
	deviceCodeGrant = "urn:ietf:params:oauth:grant-type:device_code"
)

// deviceAuthorization 是 /oauth/device_authorization 的响应。
type deviceAuthorization struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// SetActivateURL 设置人确认授权用的页面地址；未设置时设备授权不可用。
func (h *AuthHandler) SetActivateURL(url string) { h.activateURL = url }

// DeviceAuthorize POST /oauth/device_authorization：设备领一组码。
func (h *AuthHandler) DeviceAuthorize(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		WriteOAuthError(w, "invalid_request", "cannot parse form", http.StatusBadRequest)
		return
	}
	if h.activateURL == "" {
		WriteOAuthError(w, "device_flow_unavailable", "确认页地址未配置", http.StatusServiceUnavailable)
		return
	}

	clientID := r.Form.Get("client_id")
	if clientID == "" {
		WriteOAuthError(w, "invalid_request", "client_id is required", http.StatusBadRequest)
		return
	}

	deviceCode, err := randomCode(32)
	if err != nil {
		WriteOAuthError(w, "server_error", "cannot generate device code", http.StatusInternalServerError)
		return
	}
	userCode, err := randomUserCode()
	if err != nil {
		WriteOAuthError(w, "server_error", "cannot generate user code", http.StatusInternalServerError)
		return
	}

	record := model.DeviceCode{
		CodeHash:  hashDeviceCode(deviceCode),
		UserCode:  userCode,
		ClientID:  clientID,
		Scope:     r.Form.Get("scope"),
		Status:    model.DevicePending,
		ExpiresAt: time.Now().Add(deviceCodeExpire),
		Interval:  deviceCodeInterval,
		CreatedAt: time.Now(),
	}
	data, err := json.Marshal(record)
	if err != nil {
		WriteOAuthError(w, "server_error", "cannot encode device code", http.StatusInternalServerError)
		return
	}
	if _, err := h.store.Create("auth/device_codes", data); err != nil {
		WriteOAuthError(w, "server_error", "cannot store device code", http.StatusInternalServerError)
		return
	}

	WriteJSON(w, deviceAuthorization{
		DeviceCode:              deviceCode,
		UserCode:                userCode,
		VerificationURI:         h.activateURL,
		VerificationURIComplete: h.activateURL + "?user_code=" + strings.ReplaceAll(userCode, "-", ""),
		ExpiresIn:               int(deviceCodeExpire.Seconds()),
		Interval:                deviceCodeInterval,
	}, http.StatusOK)
}

// DeviceApprove POST /oauth/device/approve：已登录的人在浏览器上确认那台设备。
func (h *AuthHandler) DeviceApprove(w http.ResponseWriter, r *http.Request) {
	subject := UserIDFrom(r)
	if subject == "" {
		WriteOAuthError(w, "invalid_token", "需要登录态", http.StatusUnauthorized, BearerInvalidToken)
		return
	}

	var request struct {
		UserCode string `json:"user_code"`
		Deny     bool   `json:"deny"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		WriteOAuthError(w, "invalid_request", "cannot parse body", http.StatusBadRequest)
		return
	}

	record, id, err := h.findDeviceCodeByUserCode(request.UserCode)
	if err != nil {
		WriteOAuthError(w, "invalid_grant", "短码不存在", http.StatusBadRequest)
		return
	}
	if time.Now().After(record.ExpiresAt) {
		WriteOAuthError(w, "expired_token", "短码已过期，请重新发起", http.StatusBadRequest)
		return
	}
	if record.Status != model.DevicePending {
		WriteOAuthError(w, "invalid_grant", "这条申请已经确认过", http.StatusBadRequest)
		return
	}

	if request.Deny {
		record.Status = model.DeviceDenied
	} else {
		record.Status = model.DeviceApproved
		record.Subject = subject
	}
	data, err := json.Marshal(record)
	if err != nil {
		WriteOAuthError(w, "server_error", "cannot encode device code", http.StatusInternalServerError)
		return
	}
	if err := h.store.Update("auth/device_codes", id, data); err != nil {
		WriteOAuthError(w, "server_error", "cannot update device code", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, map[string]string{"status": record.Status}, http.StatusOK)
}

// tokenDevice 处理 grant_type=device_code：设备轮询取令牌。
func (h *AuthHandler) tokenDevice(w http.ResponseWriter, r *http.Request) {
	deviceCode := r.Form.Get("device_code")
	if deviceCode == "" {
		WriteOAuthError(w, "invalid_request", "device_code is required", http.StatusBadRequest)
		return
	}

	record, _, err := h.findDeviceCodeByHash(deviceCode)
	if err != nil {
		WriteOAuthError(w, "invalid_grant", "设备码无效", http.StatusBadRequest)
		return
	}
	if time.Now().After(record.ExpiresAt) {
		WriteOAuthError(w, "expired_token", "设备码已过期，请重新发起", http.StatusBadRequest)
		return
	}

	// 轮得太快：按 RFC 8628 报 slow_down，并把间隔加 5 秒；设备据此放慢，别再打服务器。
	if record.LastPolledAt != nil && time.Since(*record.LastPolledAt) < time.Duration(record.Interval)*time.Second {
		record.Interval += 5
		now := time.Now()
		record.LastPolledAt = &now
		if data, err := json.Marshal(record); err == nil {
			_ = h.store.Update("auth/device_codes", record.ID, data)
		}
		WriteOAuthError(w, "slow_down", "轮询过快，间隔加 5 秒", http.StatusBadRequest)
		return
	}
	now := time.Now()
	record.LastPolledAt = &now
	if data, err := json.Marshal(record); err == nil {
		_ = h.store.Update("auth/device_codes", record.ID, data)
	}

	switch record.Status {
	case model.DevicePending:
		WriteOAuthError(w, "authorization_pending", "等待用户确认", http.StatusBadRequest)
		return
	case model.DeviceDenied:
		WriteOAuthError(w, "access_denied", "用户拒绝了这次授权", http.StatusBadRequest)
		return
	}

	token, err := h.issueAccessToken(record.Subject)
	if err != nil {
		WriteOAuthError(w, "server_error", "cannot issue token", http.StatusInternalServerError)
		return
	}
	// 设备码一次性：换过令牌就作废，重放不再生效。
	if err := h.store.Delete("auth/device_codes", record.ID); err != nil {
		WriteOAuthError(w, "server_error", "cannot consume device code", http.StatusInternalServerError)
		return
	}

	WriteJSON(w, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int((7 * 24 * time.Hour).Seconds()),
		"scope":        record.Scope,
	}, http.StatusOK)
}

// issueAccessToken 按用户签发登录态 JWT（与网页登录同一把 RS256 私钥、同一 claims 口径）。
func (h *AuthHandler) issueAccessToken(subject string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": subject,
		"iat": now.Unix(),
		"exp": now.Add(7 * 24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(h.key)
}

// findDeviceCodeByUserCode 按短码找申请，返回记录与它自己的 ID。
func (h *AuthHandler) findDeviceCodeByUserCode(userCode string) (model.DeviceCode, string, error) {
	var record model.DeviceCode
	items, err := h.store.List("auth/device_codes")
	if err != nil {
		return record, "", err
	}
	var all []model.DeviceCode
	if err := json.Unmarshal(items, &all); err != nil {
		return record, "", err
	}
	want := normalizeUserCode(userCode)
	for _, item := range all {
		if normalizeUserCode(item.UserCode) == want {
			return item, item.ID, nil
		}
	}
	return record, "", errNoDeviceCode
}

// findDeviceCodeByHash 按设备码哈希找申请。
func (h *AuthHandler) findDeviceCodeByHash(deviceCode string) (model.DeviceCode, string, error) {
	var record model.DeviceCode
	items, err := h.store.List("auth/device_codes")
	if err != nil {
		return record, "", err
	}
	var all []model.DeviceCode
	if err := json.Unmarshal(items, &all); err != nil {
		return record, "", err
	}
	hash := hashDeviceCode(deviceCode)
	for _, item := range all {
		if item.CodeHash == hash {
			return item, item.ID, nil
		}
	}
	return record, "", errNoDeviceCode
}

type deviceCodeError string

func (e deviceCodeError) Error() string { return string(e) }

const errNoDeviceCode = deviceCodeError("device code not found")

// randomCode 生成 n 字节随机串的 base64url（无填充）。
func randomCode(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// randomUserCode 生成 8 位短码，四位一组用连字符分开，供人念与敲。
func randomUserCode() (string, error) {
	var builder strings.Builder
	for i := 0; i < 8; i++ {
		if i == 4 {
			builder.WriteByte('-')
		}
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(userCodeAlphabet))))
		if err != nil {
			return "", err
		}
		builder.WriteByte(userCodeAlphabet[index.Int64()])
	}
	return builder.String(), nil
}

// normalizeUserCode 把人敲的短码对齐成库里的写法：去空格、去连字符、转大写。
func normalizeUserCode(code string) string {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	if len(clean) == 8 {
		return clean[:4] + "-" + clean[4:]
	}
	return clean
}

// hashDeviceCode 设备码只存哈希：库被读走也换不出可用凭证。
func hashDeviceCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
