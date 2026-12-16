package api

// 邮箱验证：验证码发到账号已填的邮箱，验证通过置 email_verified。
//
// 只认登录态：邮箱取自当前账号自己的记录，调用方不能指定收件地址——
// 否则任何人都能让服务给别人发验证码。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/events"
	"github.com/quanttide/qtcloud-auth/internal/model"
)

// EmailSender 邮件发送抽象。
type EmailSender interface {
	Send(ctx context.Context, to, code string) error
}

// ConsoleEmailSender 开发调试用：把验证码打到日志，不真的发信。
type ConsoleEmailSender struct{}

func (s *ConsoleEmailSender) Send(_ context.Context, to, code string) error {
	slog.Info("email code", "to", to, "code", code)
	return nil
}

// SetEmailSender 替换邮件发送器。不调用时用 ConsoleEmailSender。
func (h *AuthHandler) SetEmailSender(es EmailSender) {
	h.emailSender = es
}

const sendEmailRateLimit = 60 * time.Second

// SendEmailCode POST /oauth/email/send 给当前账号的邮箱发验证码。
func (h *AuthHandler) SendEmailCode(w http.ResponseWriter, r *http.Request) {
	user, err := h.findUserByID(UserIDFrom(r))
	if err != nil {
		slog.Error("send email code: find user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		WriteOAuthError(w, "invalid_token", "user not found", http.StatusUnauthorized, BearerInvalidToken)
		return
	}
	if user.Email == "" || !isValidEmail(user.Email) {
		WriteOAuthError(w, "invalid_request", "账号未填可用邮箱", http.StatusBadRequest)
		return
	}
	if user.EmailVerified {
		WriteOAuthError(w, "already_verified", "邮箱已验证", http.StatusConflict)
		return
	}

	// 频率限制：同一邮箱 60s 一次，与短信同口径
	if codes, lErr := h.listCodes(); lErr == nil {
		for i := len(codes) - 1; i >= 0; i-- {
			if !strings.EqualFold(codes[i].Email, user.Email) {
				continue
			}
			created, cerr := time.Parse(time.RFC3339, codes[i].CreatedAt)
			if cerr == nil && time.Since(created) < sendEmailRateLimit {
				WriteOAuthError(w, "rate_limit",
					fmt.Sprintf("retry after %.0f seconds", sendEmailRateLimit.Seconds()),
					http.StatusTooManyRequests)
				return
			}
			break
		}
	}

	code, err := generateCode()
	if err != nil {
		slog.Error("send email code: generate", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	now := time.Now()
	vc := model.VerificationCode{
		Email:     user.Email,
		Code:      code,
		ExpiresAt: now.Add(codeTTL).Format(time.RFC3339),
		CreatedAt: now.Format(time.RFC3339),
	}
	data, _ := json.Marshal(vc)
	codeID, err := h.store.Create("auth/verification_codes", data)
	if err != nil {
		slog.Error("send email code: store", "error", err)
		WriteOAuthError(w, "server_error", "failed to store code", http.StatusInternalServerError)
		return
	}
	if err := h.emailSender.Send(r.Context(), user.Email, code); err != nil {
		slog.Error("send email code: send", "error", err)
		// 发送失败不留码：否则失败的尝试会占掉 60s 重发间隔
		if delErr := h.store.Delete("auth/verification_codes", codeID); delErr != nil {
			slog.Error("send email code: cleanup", "error", delErr)
		}
		WriteOAuthError(w, "server_error", "failed to send email", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, map[string]string{"message": "code sent"}, http.StatusOK)
}

// VerifyEmail POST /oauth/email/verify 用验证码确认当前账号的邮箱。
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteOAuthError(w, "invalid_request", "invalid request body", http.StatusBadRequest)
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		WriteOAuthError(w, "invalid_request", "code is required", http.StatusBadRequest)
		return
	}

	user, err := h.findUserByID(UserIDFrom(r))
	if err != nil {
		slog.Error("verify email: find user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		WriteOAuthError(w, "invalid_token", "user not found", http.StatusUnauthorized, BearerInvalidToken)
		return
	}
	if user.Email == "" {
		WriteOAuthError(w, "invalid_request", "账号未填邮箱", http.StatusBadRequest)
		return
	}

	vc := h.findValidEmailCode(user.Email, req.Code)
	if vc == nil {
		WriteOAuthError(w, "invalid_grant", "invalid or expired verification code", http.StatusBadRequest)
		return
	}
	h.markEmailCodeUsed(user.Email, req.Code)

	user.EmailVerified = true
	touchUser(user)
	data, _ := json.Marshal(user)
	if err := h.store.Update("auth/users", user.ID, data); err != nil {
		slog.Error("verify email: update user", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	h.emit(events.Updated, user.ID)
	slog.Info("email verified", "user", user.ID)
	WriteJSON(w, map[string]bool{"email_verified": true}, http.StatusOK)
}

// findValidEmailCode 找一条未使用且未过期的邮箱验证码。邮箱比对不区分大小写。
func (h *AuthHandler) findValidEmailCode(email, code string) *model.VerificationCode {
	codes, err := h.listCodes()
	if err != nil {
		return nil
	}
	now := time.Now()
	for i := len(codes) - 1; i >= 0; i-- {
		vc := codes[i]
		if vc.Email == "" || !strings.EqualFold(vc.Email, email) || vc.Code != code || vc.Used {
			continue
		}
		exp, err := time.Parse(time.RFC3339, vc.ExpiresAt)
		if err != nil || now.After(exp) {
			continue
		}
		return &vc
	}
	return nil
}

func (h *AuthHandler) markEmailCodeUsed(email, code string) {
	codes, err := h.listCodes()
	if err != nil {
		return
	}
	for _, vc := range codes {
		if vc.Email != "" && strings.EqualFold(vc.Email, email) && vc.Code == code && !vc.Used {
			vc.Used = true
			data, err := json.Marshal(vc)
			if err != nil {
				return
			}
			_ = h.store.Update("auth/verification_codes", vc.ID, data)
			return
		}
	}
}
