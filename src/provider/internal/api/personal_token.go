package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

// 长期令牌（PAT）：浏览器之外的客户端（连接器、Agent、CI）持有的凭证。
//
// 为什么不用登录态 JWT：网页 JWT 带 TTL、无法即时撤销、也不该让第三方长期保存。
// 这里的令牌是不透明随机串，库里只存哈希，撤销立即生效；校验入口仍是同一个
// AuthMiddleware——Bearer 头既可以是 JWT，也可以是 PAT，调用方（如 MCP Server）
// 一律只调 /userinfo 即可，不必知道两种形态的区别。

const (
	// tokensCollection 集合名（与 store.ColTokens 一致，此处不引 store 包避免循环依赖）。
	tokensCollection = "auth/personal_tokens"
	// patPrefix 令牌明文前缀：一眼能认出是量潮个人访问令牌，便于日志与泄漏排查。
	patPrefix = "qtpat_"
	// patNameMaxLen 令牌名长度上限（仅用于辨认，不做语义校验）。
	patNameMaxLen = 64
	// patMaxExpiresInDays 有效期上限（10 年）：0 表示不过期，超过上限直接拒——
	// time.AddDate 能接受天文数字，但那种值没有意义，只会掩盖调用方写错单位。
	patMaxExpiresInDays = 3650
)

// createTokenRequest 创建令牌的请求体。
type createTokenRequest struct {
	Name          string `json:"name"`
	ExpiresInDays int    `json:"expires_in_days"` // 0 表示不过期
}

// tokenListItem 列表项：不含明文与哈希，也不含 user_id（客户端只知道自己的）。
type tokenListItem struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// tokenResponse 创建令牌的响应：明文 token 只在这里出现一次。
type tokenResponse struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Token     string     `json:"token"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// CreateToken 创建个人访问令牌（需登录态）。
// POST /tokens {"name":"workbuddy 连接器","expires_in_days":365} → 返回明文一次。
func (h *AuthHandler) CreateToken(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFrom(r)
	if userID == "" {
		WriteOAuthError(w, "invalid_token", "missing user", http.StatusUnauthorized, BearerInvalidToken)
		return
	}

	var req createTokenRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req) // 允许空体：全部取默认值
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		req.Name = "未命名令牌"
	}
	if len([]rune(req.Name)) > patNameMaxLen {
		WriteOAuthError(w, "invalid_request", "令牌名过长（最多 64 字）", http.StatusBadRequest)
		return
	}
	if req.ExpiresInDays < 0 {
		WriteOAuthError(w, "invalid_request", "expires_in_days 不能为负", http.StatusBadRequest)
		return
	}
	if req.ExpiresInDays > patMaxExpiresInDays {
		WriteOAuthError(w, "invalid_request", "expires_in_days 最多 3650 天（不传或 0 表示不过期）", http.StatusBadRequest)
		return
	}

	plain, hash, prefix, err := newPersonalToken()
	if err != nil {
		WriteOAuthError(w, "server_error", "生成令牌失败", http.StatusInternalServerError)
		return
	}
	now := time.Now()
	pt := model.PersonalToken{
		UserID:    userID,
		Name:      req.Name,
		Prefix:    prefix,
		Hash:      hash,
		CreatedAt: now,
	}
	if req.ExpiresInDays > 0 {
		exp := now.AddDate(0, 0, req.ExpiresInDays)
		pt.ExpiresAt = &exp
	}
	data, err := json.Marshal(pt)
	if err != nil {
		WriteOAuthError(w, "server_error", "序列化令牌失败", http.StatusInternalServerError)
		return
	}
	id, err := h.store.Create(tokensCollection, data)
	if err != nil {
		WriteOAuthError(w, "server_error", "保存令牌失败", http.StatusInternalServerError)
		return
	}

	WriteJSON(w, tokenResponse{
		ID:        id,
		Name:      pt.Name,
		Prefix:    pt.Prefix,
		Token:     plain,
		CreatedAt: pt.CreatedAt,
		ExpiresAt: pt.ExpiresAt,
	}, http.StatusCreated)
}

// ListTokens 列出本人的令牌（需登录态）。不含明文，只给前缀与状态。
// GET /tokens
func (h *AuthHandler) ListTokens(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFrom(r)
	tokens, err := h.listPersonalTokens()
	if err != nil {
		WriteOAuthError(w, "server_error", "读取令牌失败", http.StatusInternalServerError)
		return
	}
	own := make([]tokenListItem, 0, len(tokens))
	for _, t := range tokens {
		if t.UserID != userID {
			continue
		}
		own = append(own, tokenListItem{
			ID: t.ID, Name: t.Name, Prefix: t.Prefix,
			CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt,
			RevokedAt: t.RevokedAt, LastUsedAt: t.LastUsedAt,
		})
	}
	sort.Slice(own, func(i, j int) bool { return own[i].CreatedAt.After(own[j].CreatedAt) })
	WriteJSON(w, map[string]any{"tokens": own}, http.StatusOK)
}

// RevokeToken 撤销本人的令牌（需登录态）。撤销即时生效：校验路径每次都查库。
// DELETE /tokens/{id}
func (h *AuthHandler) RevokeToken(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFrom(r)
	id := r.PathValue("id")
	if id == "" {
		WriteOAuthError(w, "invalid_request", "缺少令牌 id", http.StatusBadRequest)
		return
	}
	data, err := h.store.Get(tokensCollection, id)
	if err != nil {
		WriteOAuthError(w, "not_found", "令牌不存在", http.StatusNotFound)
		return
	}
	var pt model.PersonalToken
	if err := json.Unmarshal(data, &pt); err != nil {
		WriteOAuthError(w, "server_error", "令牌数据损坏", http.StatusInternalServerError)
		return
	}
	// 不区分「不存在」与「不是你的」：避免按 id 探测他人令牌
	if pt.UserID != userID {
		WriteOAuthError(w, "not_found", "令牌不存在", http.StatusNotFound)
		return
	}
	if pt.Revoked() {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	now := time.Now()
	pt.RevokedAt = &now
	data, err = json.Marshal(pt)
	if err != nil {
		WriteOAuthError(w, "server_error", "序列化令牌失败", http.StatusInternalServerError)
		return
	}
	if err := h.store.Update(tokensCollection, pt.ID, data); err != nil {
		WriteOAuthError(w, "server_error", "撤销令牌失败", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// tokenStatus 是 PAT 校验的结论：调用方据此区分「无效」「已撤销」「已过期」。
type tokenStatus int

const (
	tokenInvalid tokenStatus = iota // 不存在 / 格式不对 / 哈希不匹配
	tokenRevoked
	tokenExpired
	tokenOK
)

// PersonalTokenLookup 由支持按哈希直查的存储实现（store.Store）；未实现时退化为列表扫描。
type PersonalTokenLookup interface {
	FindPersonalToken(hash string) ([]byte, error)
}

// verifyPersonalToken 校验 PAT 明文：命中未撤销、未过期的一条则返回持有者 user_id 与 tokenOK。
// 撤销/过期要分开报，前端与 MCP Server 才能给出不同提示（「已撤销，请重新创建」vs「无效」）。
func (h *AuthHandler) verifyPersonalToken(plain string) (string, tokenStatus) {
	if len(plain) <= len(patPrefix) || plain[:len(patPrefix)] != patPrefix {
		return "", tokenInvalid
	}
	hash := hashCode(plain)
	now := time.Now()

	var pt model.PersonalToken
	if lk, ok := h.store.(PersonalTokenLookup); ok {
		data, err := lk.FindPersonalToken(hash)
		if err != nil {
			return "", tokenInvalid
		}
		if err := json.Unmarshal(data, &pt); err != nil {
			return "", tokenInvalid
		}
	} else {
		// 退化路径：存储没实现哈希直查（如测试替身），退回列表扫描
		tokens, err := h.listPersonalTokens()
		if err != nil {
			return "", tokenInvalid
		}
		found := false
		for _, t := range tokens {
			if t.Hash == hash {
				pt, found = t, true
				break
			}
		}
		if !found {
			return "", tokenInvalid
		}
	}

	switch {
	case pt.Revoked():
		return "", tokenRevoked
	case pt.Expired(now):
		return "", tokenExpired
	}
	h.touchToken(pt, now)
	return pt.UserID, tokenOK
}

// touchToken 记录最近使用时间；失败不影响鉴权（只是统计信息）。
func (h *AuthHandler) touchToken(t model.PersonalToken, now time.Time) {
	if t.LastUsedAt != nil && now.Sub(*t.LastUsedAt) < time.Minute {
		return // 一分钟内不重复写
	}
	t.LastUsedAt = &now
	data, err := json.Marshal(t)
	if err != nil {
		return
	}
	_ = h.store.Update(tokensCollection, t.ID, data)
}

func (h *AuthHandler) listPersonalTokens() ([]model.PersonalToken, error) {
	data, err := h.store.List(tokensCollection)
	if err != nil {
		return nil, err
	}
	var tokens []model.PersonalToken
	if err := json.Unmarshal(data, &tokens); err != nil {
		return nil, err
	}
	return tokens, nil
}

// newPersonalToken 生成令牌：返回明文、sha256 哈希、用于辨认的前缀。
func newPersonalToken() (plain, hash, prefix string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	plain = patPrefix + base64.RawURLEncoding.EncodeToString(buf)
	hash = hashCode(plain)
	prefix = plain[:len(patPrefix)+8]
	return plain, hash, prefix, nil
}

func hashCode(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
