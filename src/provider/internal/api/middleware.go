package api

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
	"net/http"
)

type contextKey string

const ClaimsKey contextKey = "auth_claims"

// UserIDFrom 从请求上下文提取当前用户 ID（JWT sub）。
func UserIDFrom(r *http.Request) string {
	if claims, ok := r.Context().Value(ClaimsKey).(jwt.MapClaims); ok {
		if sub, ok := claims["sub"].(string); ok {
			return sub
		}
	}
	return ""
}

// WithCORS 跨域支持（浏览器 Web 客户端，如账号中心 Flutter Web）：
// 回显 Origin，允许 Authorization / X-Admin-Token 头，OPTIONS 预检直接 204。
// 注：鉴权仍靠 JWT/Token 本身，CORS 只是浏览器同源策略的配套，不是安全边界。
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Admin-Token")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// AuthMiddleware 解析 Bearer JWT 并注入 claims 到请求上下文.
func (h *AuthHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := extractBearerToken(r)
		if tokenStr == "" {
			// RFC 6750 §3：未携带凭证时不给 error 码，只给挑战类型
			WriteOAuthError(w, "invalid_token", "missing or invalid authorization header", http.StatusUnauthorized, "Bearer")
			return
		}

		claims, err := h.parseToken(tokenStr)
		if err != nil {
			// 不是登录态 JWT，再按长期令牌（PAT）校验：连接器/Agent 持有的是这种。
			// 三种结论给三个稳定错误码（HTTP 一律 401），调用方据此区分提示：
			//   invalid_token  不存在/格式不对（也含网页 JWT 无效）
			//   token_revoked  已撤销——让用户重新创建，而不是怀疑密码
			//   token_expired  已过期——同上
			userID, status := h.verifyPersonalToken(tokenStr)
			switch status {
			case tokenOK:
				claims = jwt.MapClaims{"sub": userID, "scope": PATScope}
			case tokenRevoked:
				WriteOAuthError(w, "token_revoked", "令牌已撤销，请重新创建", http.StatusUnauthorized, BearerInvalidToken)
				return
			case tokenExpired:
				WriteOAuthError(w, "token_expired", "令牌已过期，请重新创建", http.StatusUnauthorized, BearerInvalidToken)
				return
			default:
				WriteOAuthError(w, "invalid_token", "invalid or expired token", http.StatusUnauthorized, BearerInvalidToken)
				return
			}
		}

		// 停用账号：已签出的令牌立即失效，不等到过期。
		if sub, _ := claims["sub"].(string); sub != "" {
			u, uErr := h.loadActiveUser(sub)
			if uErr != nil {
				WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
				return
			}
			if u == nil {
				WriteOAuthError(w, "account_disabled", "账号已停用", http.StatusUnauthorized, BearerInvalidToken)
				return
			}
		}

		ctx := context.WithValue(r.Context(), ClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// PATScope 长期令牌的 claims 标记：AuthMiddleware 的 PAT 分支注入 scope=pat。
const PATScope = "pat"

// IsPersonalToken 判断本次请求是否由长期令牌（PAT）鉴权。
// 区分依据是 AuthMiddleware 注入的 scope，而非令牌明文前缀——调用方不必知道形态。
func IsPersonalToken(r *http.Request) bool {
	if claims, ok := r.Context().Value(ClaimsKey).(jwt.MapClaims); ok {
		scope, _ := claims["scope"].(string)
		return scope == PATScope
	}
	return false
}

// LoginOnlyMiddleware 只认登录态 JWT：长期令牌（PAT）一律 401 login_required。
//
// 为什么需要这道门：AuthMiddleware 把登录态与 PAT 抹平成同一个入口，下游只看 sub。
// 对读取这是便利，对凭证治理与租户写操作是口子——PAT 有效期可达 10 年、散在连接器与
// CI 手里，拿它铸新 PAT 或换一套登录态，等于长期持有账号。挂在这道门后的端点，
// 持 PAT 者必须走用户交互重新登录。
func (h *AuthHandler) LoginOnlyMiddleware(next http.Handler) http.Handler {
	return h.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if IsPersonalToken(r) {
			WriteOAuthError(w, "login_required", "该操作只接受登录态，请用账号登录后重试", http.StatusUnauthorized, BearerInvalidToken)
			return
		}
		next.ServeHTTP(w, r)
	}))
}
