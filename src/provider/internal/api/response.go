package api

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// OAuthErrorResponse OAuth 2.0 标准错误格式.
type OAuthErrorResponse struct {
	Error       string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

func WriteError(w http.ResponseWriter, code string, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: ErrorDetail{Code: code, Message: message}})
}

// BearerInvalidToken 受保护资源 401 的 WWW-Authenticate 头值（RFC 6750 §3）。
const BearerInvalidToken = `Bearer error="invalid_token"`

// WriteOAuthError 写 OAuth 2.0 标准错误响应.
// wwwAuth 可选：非空时写入 WWW-Authenticate 头（受保护资源返回 401 时用）。
func WriteOAuthError(w http.ResponseWriter, errCode, description string, status int, wwwAuth ...string) {
	if len(wwwAuth) > 0 && wwwAuth[0] != "" {
		w.Header().Set("WWW-Authenticate", wwwAuth[0])
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(OAuthErrorResponse{Error: errCode, Description: description})
}

func WriteJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
