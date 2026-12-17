package api

// 短信验证码注册：独立注册流程（POST /oauth/sms/register）。
// 建号必须过手机验证码（docs/dev-guide/provider/registration.md）：验证码校验通过后
// 以手机号为用户名建号并写入密码，注册成功即签发令牌。
// 与免验证注册旁门 POST /oauth/register 分离，不受 REGISTRATION_DISABLED 开关影响。

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-oauth2/oauth2/v4"
	"github.com/quanttide/qtcloud-auth/internal/events"
)

// RegisterBySMS POST /oauth/sms/register 手机号验证码 + 密码注册。
// 请求体 {"phone":"...","code":"...","password":"..."}，验证码先经 /oauth/sms/send 发到该手机号。
// 成功 200 返回令牌（与 /oauth/token 相同结构）；参数非法或密码少于 6 位 400 invalid_request；
// 验证码无效/过期或已用 400 invalid_grant；手机号已注册 409 phone_taken。
func (h *AuthHandler) RegisterBySMS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone    string `json:"phone"`
		Code     string `json:"code"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteOAuthError(w, "invalid_request", "invalid request body", http.StatusBadRequest)
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	if !isValidPhone(req.Phone) {
		WriteOAuthError(w, "invalid_request", "invalid phone number", http.StatusBadRequest)
		return
	}
	if req.Code == "" {
		WriteOAuthError(w, "invalid_request", "code is required", http.StatusBadRequest)
		return
	}
	if len(req.Password) < 6 {
		WriteOAuthError(w, "invalid_request", "password must be at least 6 characters", http.StatusBadRequest)
		return
	}

	// 验证码校验先于唯一性检查：先证明手机号归属，再回应已注册，
	// 避免未持验证码者拿注册端点枚举手机号是否已注册。验证码同登录规则（5 分钟 TTL、一次性）。
	if h.findValidCode(req.Phone, req.Code) == nil {
		WriteOAuthError(w, "invalid_grant", "invalid or expired verification code", http.StatusBadRequest)
		return
	}
	h.markCodeUsed(req.Phone, req.Code)

	// 手机号是登录凭证：任一账号已用该手机号（用户名/邮箱/手机号登录标识）即拒绝
	existing, err := h.findUserByLogin(req.Phone)
	if err != nil {
		slog.Error("sms register: find user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if existing != nil {
		WriteOAuthError(w, "phone_taken", "手机号已注册", http.StatusConflict)
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		slog.Error("sms register: hash", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	user, _ := newUser()
	user.Username = req.Phone
	user.Phone = req.Phone
	user.PhoneVerified = true
	user.PasswordHash = hash
	user.Nickname = maskPhone(req.Phone)
	data, mErr := json.Marshal(user)
	if mErr != nil {
		slog.Error("sms register: marshal", "error", mErr)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	id, cErr := h.store.Create("auth/users", data)
	if cErr != nil {
		slog.Error("sms register: create user", "error", cErr)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	user.ID = id
	// 建号事实（注册）
	h.emit(events.Created, user.ID)

	// 注册成功即签发令牌（与 /oauth/register、验证码登录体验一致）
	tgr := &oauth2.TokenGenerateRequest{
		ClientID: "qtcloud-auth",
		UserID:   user.ID,
	}
	ti, tErr := h.oauthMgr.GenerateAccessToken(r.Context(), oauth2.PasswordCredentials, tgr)
	if tErr != nil {
		slog.Error("sms register: generate token", "error", tErr)
		WriteOAuthError(w, "server_error", "failed to generate token", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, h.oauthSrv.GetTokenData(ti), http.StatusOK)
}
