package api

// 换邮箱：验证码发到新邮箱，验证通过后替换账号邮箱并置已验证。
// 邮箱是登录凭证，换绑属敏感操作：只认登录态（LoginOnly），长期令牌（PAT）一律拒绝。

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

const sendEmailChangeRateLimit = 60 * time.Second

// SendEmailChangeCode POST /oauth/email/change 给指定新邮箱发验证码。
// 请求体 {"email":"new@example.com"}；同目标邮箱 60 秒一次。
func (h *AuthHandler) SendEmailChangeCode(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFrom(r)
	if userID == "" {
		WriteOAuthError(w, "invalid_token", "missing user", http.StatusUnauthorized, BearerInvalidToken)
		return
	}

	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteOAuthError(w, "invalid_request", "invalid request body", http.StatusBadRequest)
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	if !isValidEmail(req.Email) {
		WriteOAuthError(w, "invalid_request", "invalid email", http.StatusBadRequest)
		return
	}

	user, err := h.findUserByID(userID)
	if err != nil {
		slog.Error("send email change code: find user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		WriteOAuthError(w, "invalid_token", "user not found", http.StatusUnauthorized, BearerInvalidToken)
		return
	}
	if strings.EqualFold(req.Email, user.Email) {
		WriteOAuthError(w, "invalid_request", "email unchanged", http.StatusBadRequest)
		return
	}

	other, err := h.findUserByLogin(req.Email)
	if err != nil {
		slog.Error("send email change code: conflict check", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if other != nil && other.ID != user.ID {
		WriteOAuthError(w, "email_taken", "邮箱已被其他账号使用", http.StatusConflict)
		return
	}

	// 频率限制：同一目标邮箱 60s 一次，与邮箱验证同口径
	if codes, lErr := h.listCodes(); lErr == nil {
		for i := len(codes) - 1; i >= 0; i-- {
			if !strings.EqualFold(codes[i].Email, req.Email) {
				continue
			}
			created, cerr := time.Parse(time.RFC3339, codes[i].CreatedAt)
			if cerr == nil && time.Since(created) < sendEmailChangeRateLimit {
				WriteOAuthError(w, "rate_limit",
					fmt.Sprintf("retry after %.0f seconds", sendEmailChangeRateLimit.Seconds()),
					http.StatusTooManyRequests)
				return
			}
			break
		}
	}

	code, err := generateCode()
	if err != nil {
		slog.Error("send email change code: generate", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	now := time.Now()
	vc := model.VerificationCode{
		Email:     req.Email,
		Code:      code,
		ExpiresAt: now.Add(codeTTL).Format(time.RFC3339),
		CreatedAt: now.Format(time.RFC3339),
	}
	data, _ := json.Marshal(vc)
	codeID, err := h.store.Create("auth/verification_codes", data)
	if err != nil {
		slog.Error("send email change code: store", "error", err)
		WriteOAuthError(w, "server_error", "failed to store code", http.StatusInternalServerError)
		return
	}
	if err := h.emailSender.Send(r.Context(), req.Email, code); err != nil {
		slog.Error("send email change code: send", "error", err)
		// 发送失败不留码：否则失败的尝试会占掉 60s 重发间隔
		if delErr := h.store.Delete("auth/verification_codes", codeID); delErr != nil {
			slog.Error("send email change code: cleanup", "error", delErr)
		}
		WriteOAuthError(w, "server_error", "failed to send email", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, map[string]string{"message": "code sent"}, http.StatusOK)
}

// VerifyEmailChange POST /oauth/email/change/verify 校验新邮箱验证码并切换邮箱。
// 请求体 {"email":"new@example.com","code":"123456"}；通过后邮箱置为新值且 verified=true。
func (h *AuthHandler) VerifyEmailChange(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFrom(r)
	if userID == "" {
		WriteOAuthError(w, "invalid_token", "missing user", http.StatusUnauthorized, BearerInvalidToken)
		return
	}

	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteOAuthError(w, "invalid_request", "invalid request body", http.StatusBadRequest)
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.Code = strings.TrimSpace(req.Code)
	if !isValidEmail(req.Email) {
		WriteOAuthError(w, "invalid_request", "invalid email", http.StatusBadRequest)
		return
	}
	if req.Code == "" {
		WriteOAuthError(w, "invalid_request", "code is required", http.StatusBadRequest)
		return
	}

	user, err := h.findUserByID(userID)
	if err != nil {
		slog.Error("verify email change: find user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		WriteOAuthError(w, "invalid_token", "user not found", http.StatusUnauthorized, BearerInvalidToken)
		return
	}
	if strings.EqualFold(req.Email, user.Email) {
		WriteOAuthError(w, "invalid_request", "email unchanged", http.StatusBadRequest)
		return
	}

	other, err := h.findUserByLogin(req.Email)
	if err != nil {
		slog.Error("verify email change: conflict check", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if other != nil && other.ID != user.ID {
		WriteOAuthError(w, "email_taken", "邮箱已被其他账号使用", http.StatusConflict)
		return
	}

	if h.findValidEmailCode(req.Email, req.Code) == nil {
		WriteOAuthError(w, "invalid_grant", "invalid or expired verification code", http.StatusBadRequest)
		return
	}
	h.markEmailCodeUsed(req.Email, req.Code)

	old := user.Email
	user.Email = req.Email
	user.EmailVerified = true
	touchUser(user)
	data, err := json.Marshal(user)
	if err != nil {
		slog.Error("verify email change: marshal", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if err := h.store.Update("auth/users", user.ID, data); err != nil {
		slog.Error("verify email change: update user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	slog.Info("email changed", "user_id", user.ID, "from", old, "to", req.Email)
	h.emit(events.Updated, user.ID)
	WriteJSON(w, map[string]any{"email": user.Email, "email_verified": true}, http.StatusOK)
}
