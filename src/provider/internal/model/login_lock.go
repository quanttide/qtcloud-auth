package model

// LoginLock 是密码登录失败锁定的记账（docs/dev-guide/login.md）。
// 按用户 ID 记账：用户名/邮箱/手机号任一形式登录，失败都计到同一处，避免轮换登录形式绕过锁定。
// LockedUntil 为空表示未在锁定期；到期后下一次失败把计数重置为 1（重新计连续失败）。
type LoginLock struct {
	ID            string `json:"id"`
	UserID        string `json:"user_id"`
	FailedCount   int    `json:"failed_count"`
	LastFailureAt string `json:"last_failure_at"`
	LockedUntil   string `json:"locked_until"`
}
