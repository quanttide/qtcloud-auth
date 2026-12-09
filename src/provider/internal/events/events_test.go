package events

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakePublisher 记录收到的事件，便于断言契约字段。
type fakePublisher struct {
	events []Event
	err    error
}

func (f *fakePublisher) Publish(_ context.Context, e Event) error {
	f.events = append(f.events, e)
	return f.err
}

func TestEmitFillsContract(t *testing.T) {
	pub := &fakePublisher{}
	before := time.Now().Add(-time.Second)
	New(pub).Emit(context.Background(), Created, "user-1")

	if len(pub.events) != 1 {
		t.Fatalf("want 1 event, got %d", len(pub.events))
	}
	e := pub.events[0]
	if e.ID == "" {
		t.Error("event_id 必须非空（投递是至少一次，消费方靠它去重）")
	}
	if e.Source != Source {
		t.Errorf("source = %q, want %q", e.Source, Source)
	}
	if e.Type != Created {
		t.Errorf("type = %q, want %q", e.Type, Created)
	}
	if e.Subject != "user-1" {
		t.Errorf("sub = %q, want user-1", e.Subject)
	}
	if e.OccurredAt.Before(before) || e.OccurredAt.After(time.Now().Add(time.Second)) {
		t.Errorf("occurred_at 异常: %v", e.OccurredAt)
	}
}

func TestEmitUniqueIDs(t *testing.T) {
	pub := &fakePublisher{}
	em := New(pub)
	em.Emit(context.Background(), Created, "user-1")
	em.Emit(context.Background(), Created, "user-1")
	if len(pub.events) != 2 {
		t.Fatalf("want 2 events, got %d", len(pub.events))
	}
	if pub.events[0].ID == pub.events[1].ID {
		t.Error("同一账号的两条事实必须有不同的 event_id")
	}
}

// 未接总线时是空操作：本地开发与测试不配 EVENTS_BUS 也能跑。
func TestEmitWithoutPublisher(t *testing.T) {
	New(nil).Emit(context.Background(), Created, "user-1")
	var nilEmitter *Emitter
	nilEmitter.Emit(context.Background(), Created, "user-1") // nil 接收者不 panic
}

// panicPublisher 模拟 SDK 内部崩（真实发生过：凭证未配 → nil 解引用）。
type panicPublisher struct{}

func (panicPublisher) Publish(context.Context, Event) error { panic("sdk crash") }

// 事件发布绝不拖垮写路径：panic 也收在 Emit 里，只记日志。
// 事故记录：2026-12-09 凭证未配导致 panic，线上注册/改昵称全部 502，
// 而写库早已成功——客户端看到失败、数据却变了。
func TestEmitSwallowsPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Emit 把 panic 放了出来: %v", r)
		}
	}()
	New(panicPublisher{}).Emit(context.Background(), Created, "user-1")
}

func TestEmitEmptySubject(t *testing.T) {
	pub := &fakePublisher{}
	New(pub).Emit(context.Background(), Created, "")
	if len(pub.events) != 0 {
		t.Fatalf("sub 为空不该发事件，got %d", len(pub.events))
	}
}

// 发布失败只记日志：不 panic、不向调用方返回错误（写库已经成功，事实以库为准）。
func TestEmitSwallowsPublishError(t *testing.T) {
	pub := &fakePublisher{err: errors.New("bus down")}
	New(pub).Emit(context.Background(), Created, "user-1")
	if len(pub.events) != 1 {
		t.Fatalf("want 1 publish attempt, got %d", len(pub.events))
	}
}

func TestCheckEntries(t *testing.T) {
	cases := []struct {
		name    string
		resp    map[string]any
		wantErr bool
	}{
		// 实测成功形态（CallApi 包装 + body JSON）
		{"包装内成功", map[string]any{"body": `{"Success":true,"Code":"Success","Data":{},"RequestId":"r1"}`}, false},
		{"包装内业务失败", map[string]any{"body": `{"Success":false,"Code":"Throttling"}`}, true},
		{"body 非 JSON", map[string]any{"body": `<html>502</html>`}, true},
		// 逐条结果形态
		{"顶层逐条成功", map[string]any{"EntryList": []any{map[string]any{"EventId": "e1"}}}, false},
		{"Data 内逐条报错", map[string]any{"Data": map[string]any{"EntryList": []any{map[string]any{
			"ErrorCode": "Throttling.User", "ErrorMessage": "too many",
		}}}}, true},
		{"空逐条列表", map[string]any{"EntryList": []any{}}, true},
		{"形态未知", map[string]any{}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := checkEntries(c.resp)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestNewBridgeRequiresConfig(t *testing.T) {
	if _, err := NewBridge("", "bus"); err == nil {
		t.Error("缺 region 应报错")
	}
	if _, err := NewBridge("cn-hangzhou", ""); err == nil {
		t.Error("缺 bus 应报错")
	}
}
