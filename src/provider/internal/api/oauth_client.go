package api

// OAuth 2.0 / OIDC 客户端登记与管理端点。
//
// 权限沿用 AdminHandler 的 fail-closed 鉴权（管理员 JWT 或已配置的 X-Admin-Token）。
// client_secret 明文只在创建响应里返回一次，库里只存 sha256 哈希。

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/model"
	"gorm.io/gorm"
)

const (
	colOAuthClients = "auth/oauth_clients"
	colOAuthCodes   = "auth/oauth_codes"
	colSessions     = "auth/sessions"
)

// 支持的 OIDC scope（id_token / userinfo 的 claim 目前按客户已登记的 scope 记录，不做裁剪）。
var supportedOIDCScopes = map[string]bool{
	"openid":  true,
	"profile": true,
	"email":   true,
	"phone":   true,
}

// OAuthClientView 是客户端列表/详情视图（不含 secret 哈希）。
type OAuthClientView struct {
	ClientID     string    `json:"client_id"`
	Name         string    `json:"name"`
	RedirectURIs []string  `json:"redirect_uris"`
	Scopes       []string  `json:"scopes"`
	Public       bool      `json:"public"`
	CreatedAt    time.Time `json:"created_at"`
}

func clientView(c *model.OAuthClient) OAuthClientView {
	return OAuthClientView{
		ClientID:     c.ID,
		Name:         c.Name,
		RedirectURIs: c.RedirectURIs,
		Scopes:       c.Scopes,
		Public:       c.Public,
		CreatedAt:    c.CreatedAt,
	}
}

// findOAuthClient 按 client_id 查登记客户端；不存在返回 nil, nil。
func findOAuthClient(st Storer, id string) (*model.OAuthClient, error) {
	if id == "" {
		return nil, nil
	}
	data, err := st.Get(colOAuthClients, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var c model.OAuthClient
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (h *AuthHandler) findOAuthClient(id string) (*model.OAuthClient, error) {
	return findOAuthClient(h.store, id)
}

// verifyClientSecret 校验机密客户端的 client_secret（常数时间比较哈希）。
// 公共客户端不持有 secret，传空即通过。
func verifyClientSecret(c *model.OAuthClient, secret string) bool {
	if c == nil {
		return false
	}
	if c.Public {
		return true
	}
	if c.SecretHash == "" || secret == "" {
		return false
	}
	sum := hashToken(secret)
	return subtle.ConstantTimeCompare([]byte(sum), []byte(c.SecretHash)) == 1
}

// errInvalidClientAuth 表示客户端凭证同时出现在 Basic 头与表单中（RFC 6749 §2.3.1 禁止）。
var errInvalidClientAuth = errors.New("client credentials provided in multiple places")

// clientCredentialsFromRequest 从请求中取 client_id / client_secret。
// 支持 HTTP Basic（RFC 6749 §2.3.1）与表单两种方式；两者同时出现返回错误。
func clientCredentialsFromRequest(r *http.Request) (id, secret string, err error) {
	if basicID, basicSecret, ok := r.BasicAuth(); ok {
		if r.FormValue("client_id") != "" || r.FormValue("client_secret") != "" {
			return "", "", errInvalidClientAuth
		}
		return basicID, basicSecret, nil
	}
	return r.FormValue("client_id"), r.FormValue("client_secret"), nil
}

// validateRedirectURI 校验登记的重定向地址：绝对 URL、http(s)、无 fragment；
// 除本机回环地址外不允许明文 http。
func validateRedirectURI(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("redirect_uri is empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid redirect_uri: %w", err)
	}
	if !u.IsAbs() || u.Host == "" {
		return fmt.Errorf("redirect_uri must be an absolute URL")
	}
	if u.Fragment != "" {
		return fmt.Errorf("redirect_uri must not contain a fragment")
	}
	if u.User != nil {
		return fmt.Errorf("redirect_uri must not contain userinfo")
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			return nil
		}
		return fmt.Errorf("http redirect_uri is only allowed for loopback hosts")
	default:
		return fmt.Errorf("redirect_uri scheme must be http or https")
	}
}

// normalizeScopes 去空白、去重并校验 scope 是否在支持集合内。
func normalizeScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		return []string{"openid", "profile", "email"}, nil
	}
	seen := make(map[string]bool, len(scopes))
	out := make([]string, 0, len(scopes))
	for _, raw := range scopes {
		for _, s := range strings.Fields(raw) {
			if !supportedOIDCScopes[s] {
				return nil, fmt.Errorf("unsupported scope %q", s)
			}
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("scopes must not be empty")
	}
	return out, nil
}

// scopeAllowed 判断请求的 scope 是否全部在该客户端登记范围内。
func scopeAllowed(requested string, allowed []string) bool {
	if strings.TrimSpace(requested) == "" {
		return true
	}
	set := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		set[s] = true
	}
	for _, s := range strings.Fields(requested) {
		if !set[s] {
			return false
		}
	}
	return true
}

// ── 管理端点 ──

// registerClientRoutes 注册客户端登记端点（由 AdminHandler.Register 调用）。
func (h *AdminHandler) registerClientRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /admin/clients", h.handleCreateClient)
	mux.HandleFunc("GET /admin/clients", h.handleListClients)
	mux.HandleFunc("DELETE /admin/clients/{id}", h.handleDeleteClient)
}

// handleCreateClient POST /admin/clients：登记客户端，client_secret 仅返回一次。
func (h *AdminHandler) handleCreateClient(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorize(w, r); !ok {
		return
	}
	var req struct {
		Name         string   `json:"name"`
		RedirectURIs []string `json:"redirect_uris"`
		Scopes       []string `json:"scopes"`
		Public       bool     `json:"public"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteOAuthError(w, "invalid_request", "invalid request body", http.StatusBadRequest)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		req.Name = "OAuth client"
	}
	if len(req.RedirectURIs) == 0 {
		WriteOAuthError(w, "invalid_request", "redirect_uris is required", http.StatusBadRequest)
		return
	}
	uris := make([]string, 0, len(req.RedirectURIs))
	seen := make(map[string]bool, len(req.RedirectURIs))
	for _, raw := range req.RedirectURIs {
		u := strings.TrimSpace(raw)
		if err := validateRedirectURI(u); err != nil {
			WriteOAuthError(w, "invalid_request", err.Error(), http.StatusBadRequest)
			return
		}
		if !seen[u] {
			seen[u] = true
			uris = append(uris, u)
		}
	}
	scopes, err := normalizeScopes(req.Scopes)
	if err != nil {
		WriteOAuthError(w, "invalid_request", err.Error(), http.StatusBadRequest)
		return
	}

	clientID, err := randomClientID()
	if err != nil {
		slog.Error("create client id", "error", err)
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	secret := ""
	secretHash := ""
	if !req.Public {
		secret, err = randomCode(32)
		if err != nil {
			slog.Error("create client secret", "error", err)
			WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
			return
		}
		secretHash = hashToken(secret)
	}

	client := model.OAuthClient{
		ID:           clientID,
		Name:         req.Name,
		SecretHash:   secretHash,
		RedirectURIs: uris,
		Scopes:       scopes,
		Public:       req.Public,
		CreatedAt:    time.Now().UTC(),
	}
	data, err := json.Marshal(client)
	if err != nil {
		WriteOAuthError(w, "server_error", "internal error", http.StatusInternalServerError)
		return
	}
	if _, err := h.store.Create(colOAuthClients, data); err != nil {
		slog.Error("create oauth client", "error", err)
		WriteOAuthError(w, "server_error", "failed to store client", http.StatusInternalServerError)
		return
	}

	resp := struct {
		OAuthClientView
		ClientSecret string `json:"client_secret,omitempty"`
	}{
		OAuthClientView: clientView(&client),
		ClientSecret:    secret,
	}
	WriteJSON(w, resp, http.StatusCreated)
}

// handleListClients GET /admin/clients：列出客户端（不含 secret）。
func (h *AdminHandler) handleListClients(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorize(w, r); !ok {
		return
	}
	data, err := h.store.List(colOAuthClients)
	if err != nil {
		slog.Error("list oauth clients", "error", err)
		WriteOAuthError(w, "server_error", "failed to list clients", http.StatusInternalServerError)
		return
	}
	var clients []model.OAuthClient
	if err := json.Unmarshal(data, &clients); err != nil {
		WriteOAuthError(w, "server_error", "failed to parse clients", http.StatusInternalServerError)
		return
	}
	views := make([]OAuthClientView, 0, len(clients))
	for i := range clients {
		views = append(views, clientView(&clients[i]))
	}
	WriteJSON(w, map[string]any{"clients": views}, http.StatusOK)
}

// handleDeleteClient DELETE /admin/clients/{id}：注销客户端。
func (h *AdminHandler) handleDeleteClient(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorize(w, r); !ok {
		return
	}
	id := r.PathValue("id")
	if id == "" {
		WriteOAuthError(w, "invalid_request", "client id is required", http.StatusBadRequest)
		return
	}
	if _, err := h.store.Get(colOAuthClients, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			WriteOAuthError(w, "not_found", "client not found", http.StatusNotFound)
			return
		}
		WriteOAuthError(w, "server_error", "failed to load client", http.StatusInternalServerError)
		return
	}
	if err := h.store.Delete(colOAuthClients, id); err != nil {
		slog.Error("delete oauth client", "error", err)
		WriteOAuthError(w, "server_error", "failed to delete client", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func randomClientID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "qtc_" + hex.EncodeToString(buf), nil
}
