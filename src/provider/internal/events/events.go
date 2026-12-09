// Package events 把身份事实发布到事件总线，供其他平台订阅。
//
// 三条边界（改代码前先读）：
//
//  1. 只发「谁、发生了什么、什么时候」。载荷不带昵称/邮箱/手机——事件是通知不是数据，
//     消费方要详情自行回查 /userinfo。这样给载荷加字段不会破坏订阅方，也不会把档案撒到总线上。
//  2. 发布失败只记日志，不回滚、不阻塞写库。事实以数据库为准；事件丢了消费方靠自己
//     的回查与缓存 TTL 兜底，所以这里是「尽力而为」，不做 outbox。
//  3. 事件类型是与下游的契约，只增不改。新增鉴权结论（如撤销/过期）另立类型，不复用旧类型改语义。
package events

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// Source 事件来源标识，写入总线的 source 字段。
const Source = "qtcloud.auth"

// 事件类型（冻结契约：只增不改）。
const (
	Created         = "auth:user.created"          // 建号（注册、验证码首登、管理员建号）
	Updated         = "auth:user.updated"          // 档案或角色变更（昵称、用户名、邮箱、角色）
	PasswordChanged = "auth:user.password_changed" // 改密
	Deleted         = "auth:user.deleted"          // 管理员删号
)

// Event 是发到总线上的最小事实。
type Event struct {
	ID         string    `json:"event_id"`
	Source     string    `json:"source"`
	Type       string    `json:"type"`
	Subject    string    `json:"sub"`
	OccurredAt time.Time `json:"occurred_at"`
}

// Publisher 投递一条事件。实现负责实际传输（EventBridge）；返回的错误由 Emitter 记日志。
type Publisher interface {
	Publish(ctx context.Context, e Event) error
}

// Emitter 生成事件并交给 Publisher。
// Publisher 为 nil 表示未接总线，所有调用都是空操作——本地开发与测试不需要总线。
type Emitter struct {
	pub Publisher
}

// New 创建发布器；pub 为 nil 时退化为空操作。
func New(pub Publisher) *Emitter { return &Emitter{pub: pub} }

// Emit 发布一条身份事实。
// subject 用账号 ID（token 的 sub），不用用户名——用户名可改，ID 不变。
func (e *Emitter) Emit(ctx context.Context, eventType, subject string) {
	if e == nil || e.pub == nil || subject == "" {
		return
	}
	// 契约：事件发布绝不影响写路径。错误要记，但 panic 也是失败的一种——
	// SDK 内部崩过一次（凭证未配 → nil 解引用），当场把注册/改昵称全打成 502，
	// 而写库早已成功，客户端看到失败、数据却变了。这类意外一律收在这里。
	defer func() {
		if r := recover(); r != nil {
			slog.Error("发布事件崩溃（已吞）", "type", eventType, "sub", subject, "panic", r)
		}
	}()
	ev := Event{
		ID:         uuid.NewString(),
		Source:     Source,
		Type:       eventType,
		Subject:    subject,
		OccurredAt: time.Now().UTC(),
	}
	if err := e.pub.Publish(ctx, ev); err != nil {
		// 尽力而为：事实已落库，事件丢失由消费方回查兜底，不向上抛
		slog.Error("发布事件失败", "type", eventType, "sub", subject, "error", err)
	}
}
