package api

// OAuth 2.0 client_credentials 授权与服务账号 token。
//
// 服务账号复用机密客户端模型：client_id + client_secret 哈希，登记时声明
// grant_types=["client_credentials"]、服务 scope（如 pay:provider）与 audience（如 qtcloud-pay）。
// 服务 token 复用 RS256 签名密钥与 /jwks，不签发 refresh_token，短 TTL 过期后重新换取。

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

const serviceAccessTokenTTL = 15 * time.Minute

// tokenClientCredentials 处理 grant_type=client_credentials。
func (h *AuthHandler) tokenClientCredentials(w http.ResponseWriter, r *http.Request) {
	clientID, clientSecret, err := clientCredentialsFromRequest(r)
	if err != nil {
		WriteOAuthError(w, "invalid_request", err.Error(), http.StatusBadRequest)
		return
	}
	if clientID == "" || clientSecret == "" {
		WriteOAuthError(w, "invalid_client", "client_id and client_secret are required", http.StatusUnauthorized, `Basic realm="qtcloud-auth"`)
		return
	}
	client, err := h.findOAuthClient(clientID)
	if err != nil {
		slog.Error("client_credentials: find client", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if client == nil || client.Public || client.Disabled || !verifyClientSecret(client, clientSecret) {
		WriteOAuthError(w, "invalid_client", "invalid client credentials", http.StatusUnauthorized, `Basic realm="qtcloud-auth"`)
		return
	}
	if !clientAllowsGrant(client, GrantClientCredentials) {
		WriteOAuthError(w, "unauthorized_client", "client_credentials grant is not allowed for this client", http.StatusBadRequest)
		return
	}

	scopes, err := requestedServiceScopes(r.FormValue("scope"), client.Scopes)
	if err != nil {
		WriteOAuthError(w, "invalid_scope", err.Error(), http.StatusBadRequest)
		return
	}
	audience, err := requestedServiceAudience(r.FormValue("audience"), client.Audiences)
	if err != nil {
		WriteOAuthError(w, "invalid_target", err.Error(), http.StatusBadRequest)
		return
	}

	scope := strings.Join(scopes, " ")
	token, err := h.issueServiceAccessToken(client.ID, audience, scope)
	if err != nil {
		slog.Error("client_credentials: sign token", "error", err)
		WriteOAuthError(w, "server_error", "failed to issue access token", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	WriteJSON(w, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int(serviceAccessTokenTTL / time.Second),
		"scope":        scope,
	}, http.StatusOK)
}

// issueServiceAccessToken 签发服务间 access_token（RS256，与 id_token 共用私钥与 kid）。
func (h *AuthHandler) issueServiceAccessToken(clientID, audience, scope string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":   h.issuerURL(),
		"sub":   clientID,
		"aud":   audience,
		"scope": scope,
		"iat":   now.Unix(),
		"exp":   now.Add(serviceAccessTokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if h.kid != "" {
		token.Header["kid"] = h.kid
	}
	return token.SignedString(h.key)
}

// requestedServiceScopes 校验请求 scope：缺省使用客户端登记的全部服务 scope。
func requestedServiceScopes(raw string, allowed []string) ([]string, error) {
	allowedSet := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		if validServiceScope(s) {
			allowedSet[s] = true
		}
	}
	if strings.TrimSpace(raw) == "" {
		out := make([]string, 0, len(allowed))
		for _, s := range allowed {
			if validServiceScope(s) {
				out = append(out, s)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("client has no service scopes")
		}
		return out, nil
	}
	seen := make(map[string]bool)
	out := make([]string, 0, len(allowed))
	for _, s := range strings.Fields(raw) {
		if !validServiceScope(s) {
			return nil, fmt.Errorf("unsupported scope %q", s)
		}
		if !allowedSet[s] {
			return nil, fmt.Errorf("scope %q is not allowed for this client", s)
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("scope must not be empty")
	}
	return out, nil
}

// requestedServiceAudience 校验 audience：登记一个时缺省使用它，登记多个时请求必须显式指定。
func requestedServiceAudience(raw string, allowed []string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(allowed) == 0 {
		return "", fmt.Errorf("client has no audiences")
	}
	if raw == "" {
		if len(allowed) == 1 {
			return allowed[0], nil
		}
		return "", fmt.Errorf("audience is required")
	}
	if !sliceContains(allowed, raw) {
		return "", fmt.Errorf("audience %q is not allowed for this client", raw)
	}
	return raw, nil
}
