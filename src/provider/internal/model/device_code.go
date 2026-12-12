package model

import "time"

// DeviceCode 是设备授权（RFC 8628）的一次申请。
//
// 两个码分工：DeviceCode 是设备自己留着的长随机串，只存哈希，认的是「哪台设备」；
// UserCode 是给人敲的短码，不做保密，认的是「屏幕上这台设备」。一个短码只对应一条记录。
type DeviceCode struct {
	ID        string    `json:"id"`
	CodeHash  string    `json:"code_hash"` // sha256(device_code)，明文只返回一次
	UserCode  string    `json:"user_code"` // 形如 WDJB-MJHT
	ClientID  string    `json:"client_id"`
	Scope     string    `json:"scope"`
	Status    string    `json:"status"`  // pending / approved / denied
	Subject   string    `json:"subject"` // 确认后的用户 ID（JWT sub）
	ExpiresAt time.Time `json:"expires_at"`
	Interval  int       `json:"interval"` // 轮询间隔（秒）
	// LastPolledAt 上一次轮询时间：轮得比 Interval 快的按 slow_down 报，并把间隔加 5 秒。
	LastPolledAt *time.Time `json:"last_polled_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// 设备授权的三种状态。
const (
	DevicePending  = "pending"
	DeviceApproved = "approved"
	DeviceDenied   = "denied"
)
