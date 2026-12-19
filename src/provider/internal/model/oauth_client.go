package model

import "time"

// OAuthClient 是登记在身份云上的 OAuth 2.0 / OpenID Connect 客户端。
// client_id 就是客户端 ID；机密客户端只保存 client_secret 的 sha256 哈希，
// 明文只在创建响应里出现一次。Public 为 true 的公共客户端不持有 secret。
type OAuthClient struct {
	ID           string    `gorm:"primaryKey;column:client_id" json:"client_id"`
	Name         string    `json:"name"`
	SecretHash   string    `json:"secret_hash"`
	RedirectURIs []string  `gorm:"serializer:json" json:"redirect_uris"`
	Scopes       []string  `gorm:"serializer:json" json:"scopes"`
	Audiences    []string  `gorm:"serializer:json" json:"audiences,omitempty"`
	GrantTypes   []string  `gorm:"serializer:json" json:"grant_types,omitempty"`
	Public       bool      `json:"public"`
	Disabled     bool      `json:"disabled,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// OAuthCode 是一次 authorization code 授权申请（/oauth/authorize 签发，/oauth/token 兑换）。
// 授权码只存哈希，明文只在 302 重定向里出现一次；一次性使用，兑换后删除。
type OAuthCode struct {
	ID                  string    `json:"id"`
	CodeHash            string    `json:"code_hash"` // sha256(code) 十六进制
	ClientID            string    `json:"client_id"`
	UserID              string    `json:"user_id"`
	RedirectURI         string    `json:"redirect_uri"`
	Scope               string    `json:"scope"`
	Nonce               string    `json:"nonce"`
	CodeChallenge       string    `json:"code_challenge"`
	CodeChallengeMethod string    `json:"code_challenge_method"`
	ExpiresAt           time.Time `json:"expires_at"`
	CreatedAt           time.Time `json:"created_at"`
}

// LoginSession 是浏览器在身份云上的 SSO 会话（/oauth/authorize 登录后写入）。
// Cookie 里是随机令牌，库里只存哈希。
type LoginSession struct {
	ID        string    `json:"id"`
	TokenHash string    `json:"token_hash"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
