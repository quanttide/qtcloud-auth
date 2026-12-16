package api

// 密码登录失败锁定（docs/dev-guide/login.md）：
// 同一账号连续 loginFailureLimit 次密码错误，锁定 loginLockDuration。
// 计数走共享存储（FC 多实例一致），按用户 ID 记账——用户名/邮箱/手机号任一形式
// 登录失败都计到同一处，轮换登录形式绕不过去。
// 锁定期对外一律 invalid_grant，与停用账号同一口径，不泄露锁定状态。

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/quanttide/qtcloud-auth/internal/model"
)

const (
	loginFailureLimit = 5                // 连续失败次数上限
	loginLockDuration = 15 * time.Minute // 锁定时长
)

// listLoginLocks 从共享存储读取全部锁定记账。
func (h *AuthHandler) listLoginLocks() ([]model.LoginLock, error) {
	data, err := h.store.List("auth/login_locks")
	if err != nil {
		return nil, err
	}
	var locks []model.LoginLock
	if err := json.Unmarshal(data, &locks); err != nil {
		return nil, err
	}
	return locks, nil
}

// findLoginLock 取某账号的锁定记账；不存在返回 nil。
func (h *AuthHandler) findLoginLock(userID string) *model.LoginLock {
	locks, err := h.listLoginLocks()
	if err != nil {
		slog.Error("list login locks", "error", err)
		return nil
	}
	for i := range locks {
		if locks[i].UserID == userID {
			return &locks[i]
		}
	}
	return nil
}

// loginLocked 判断账号是否在锁定期内。
func (h *AuthHandler) loginLocked(userID string) bool {
	lock := h.findLoginLock(userID)
	if lock == nil || lock.LockedUntil == "" {
		return false
	}
	until, err := time.Parse(time.RFC3339, lock.LockedUntil)
	if err != nil {
		return false
	}
	return time.Now().Before(until)
}

// recordLoginFailure 记一次密码失败；达到上限即写入锁定截止时间。
// 到期的旧锁定视为过期，计数从 1 重新开始（只计连续失败）。
func (h *AuthHandler) recordLoginFailure(userID string) {
	lock := h.findLoginLock(userID)
	now := time.Now()
	if lock == nil {
		lock = &model.LoginLock{
			UserID:        userID,
			FailedCount:   1,
			LastFailureAt: now.Format(time.RFC3339),
		}
		data, err := json.Marshal(lock)
		if err != nil {
			slog.Error("marshal login lock", "error", err)
			return
		}
		if _, err := h.store.Create("auth/login_locks", data); err != nil {
			slog.Error("create login lock", "error", err)
		}
		return
	}

	// 旧锁定已到期：重新计数
	if lock.LockedUntil != "" {
		if until, err := time.Parse(time.RFC3339, lock.LockedUntil); err == nil && !now.Before(until) {
			lock.FailedCount = 0
			lock.LockedUntil = ""
		}
	}

	lock.FailedCount++
	lock.LastFailureAt = now.Format(time.RFC3339)
	if lock.FailedCount >= loginFailureLimit {
		lock.LockedUntil = now.Add(loginLockDuration).Format(time.RFC3339)
		slog.Warn("login lockout triggered", "user_id", userID, "until", lock.LockedUntil)
	}
	data, err := json.Marshal(lock)
	if err != nil {
		slog.Error("marshal login lock", "error", err)
		return
	}
	if err := h.store.Update("auth/login_locks", lock.ID, data); err != nil {
		slog.Error("update login lock", "error", err)
	}
}

// clearLoginFailures 登录成功即清账：连续失败从零开始。
func (h *AuthHandler) clearLoginFailures(userID string) {
	lock := h.findLoginLock(userID)
	if lock == nil {
		return
	}
	if err := h.store.Delete("auth/login_locks", lock.ID); err != nil {
		slog.Error("delete login lock", "error", err)
	}
}
