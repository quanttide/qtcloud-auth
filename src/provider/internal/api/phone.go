package api

// 绑定手机号：存量账号补验手机的唯一通路（docs/dev-guide/legacy-accounts.md）。
// 验证码是人机门：只有真实手机收到验证码才能完成绑定；
// 换绑登录凭证属敏感操作，只认登录态（LoginOnly），长期令牌（PAT）一律拒绝。

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-auth/internal/events"
)

// BindPhone POST /oauth/phone/bind 给当前登录账号绑定手机号。
// 请求体 {"phone":"...","code":"..."}，验证码先经 /oauth/sms/send 发到该手机号。
// 成功 204；手机号被其他账号占用 409 phone_taken；验证码无效 400 invalid_grant。
func (h *AuthHandler) BindPhone(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFrom(r)
	if userID == "" {
		WriteOAuthError(w, "invalid_token", "missing user", http.StatusUnauthorized, BearerInvalidToken)
		return
	}

	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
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

	// 唯一性：手机号是登录凭证，被其他账号占用即拒绝（照运维端点改邮箱的既有模式）。
	// 已知边界：绑定前发的验证码若先被验证码登录用掉，会按首登建号新建账号占住手机号，
	// 这里随即 409——两个账号需人工合并，属文档记录的接受项。
	existing, err := h.findUserByLogin(req.Phone)
	if err != nil {
		slog.Error("bind phone: find user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if existing != nil && existing.ID != userID {
		WriteOAuthError(w, "phone_taken", "手机号已被其他账号使用", http.StatusConflict)
		return
	}

	// 验证码校验：与验证码登录同一条规则（5 分钟 TTL、一次性）
	if h.findValidCode(req.Phone, req.Code) == nil {
		WriteOAuthError(w, "invalid_grant", "invalid or expired verification code", http.StatusBadRequest)
		return
	}
	h.markCodeUsed(req.Phone, req.Code)

	user, err := h.findUserByID(userID)
	if err != nil {
		slog.Error("bind phone: load user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		WriteOAuthError(w, "invalid_token", "user not found", http.StatusUnauthorized, BearerInvalidToken)
		return
	}

	old := user.Phone
	user.Phone = req.Phone
	user.PhoneVerified = true
	touchUser(user)
	data, mErr := json.Marshal(user)
	if mErr != nil {
		slog.Error("bind phone: marshal", "error", mErr)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if err := h.store.Update("auth/users", user.ID, data); err != nil {
		slog.Error("bind phone: update user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	slog.Info("phone bound", "user_id", user.ID, "from", old, "to", req.Phone)
	h.emit(events.Updated, user.ID)
	w.WriteHeader(http.StatusNoContent)
}
