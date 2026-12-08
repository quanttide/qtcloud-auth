package model

import "time"

// PersonalToken 是长期访问令牌，供浏览器之外的客户端持有：连接器、Agent、CI 等。
// 网页登录态的 JWT 只有几分钟，撤不掉也续不长，长期客户端用它。
// 明文只在创建时返回一次；库里只留 sha256 哈希与前缀，列表可见前缀、可即时撤销。
type PersonalToken struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	Name       string     `json:"name"`   // 人给令牌起的名字，用于辨认（如「workbuddy 连接器」）
	Prefix     string     `json:"prefix"` // 明文前若干位，列表里用于区分，不可用于鉴权
	Hash       string     `json:"hash"`   // sha256(明文) 十六进制
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"` // 空表示不过期
	RevokedAt  *time.Time `json:"revoked_at,omitempty"` // 非空即已撤销
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// Expired 判断令牌在给定时刻是否已过期。
func (t PersonalToken) Expired(now time.Time) bool {
	return t.ExpiresAt != nil && now.After(*t.ExpiresAt)
}

// Revoked 判断令牌是否已撤销。
func (t PersonalToken) Revoked() bool { return t.RevokedAt != nil }
