package events

// EventBridge 发布器：调用 EventBridge 的 PutEvents（数据面）把事件投到自定义总线。
//
// 为什么走 openapi 通用调用而不是官方 SDK：官方 Go SDK（eventbridge-20200401）只封装了
// 管控面（建总线、建规则、建目标），PutEvents 在数据面，SDK 里没有。因此用
// darabonba-openapi 的 CallApi 直接调：签名、endpoint、重试仍由 SDK 负责，我们只出请求体。

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

// apiVersion 是 EventBridge 的 OpenAPI 版本（固定，不随事件契约变化）。
const apiVersion = "2020-04-01"

// Bridge 用阿里云 EventBridge 发布事件。
type Bridge struct {
	client *openapi.Client
	bus    string
}

// NewBridge 创建总线发布器：region 决定数据面 endpoint（eventbridge.<region>.aliyuncs.com），
// bus 是自定义总线名。
// 凭证走阿里云默认凭证链（依次尝试）：环境变量 AK → 实例/函数计算 RAM 角色 → 配置文件。
// 在 FC 上由环境变量 ALIBABA_CLOUD_ECS_METADATA 指向角色名即可，不需要把 AK 塞进容器。
func NewBridge(region, bus string) (*Bridge, error) {
	if region == "" || bus == "" {
		return nil, fmt.Errorf("events: region 与 bus 都必须配置")
	}
	c, err := openapi.NewClient(&openapi.Config{
		Endpoint: tea.String("eventbridge." + region + ".aliyuncs.com"),
		RegionId: tea.String(region),
	})
	if err != nil {
		return nil, err
	}
	return &Bridge{client: c, bus: bus}, nil
}

// Publish 投递一条事件。同步调用：写路径 QPS 很低，换来确定性（失败能立即记日志）。
// 超时 1s 连接 + 3s 读取、不自动重试——总线抖动时最多拖慢 4s，不叠加指数退避。
func (b *Bridge) Publish(_ context.Context, e Event) error {
	// 载荷固定三字段：sub 供去重与回查定位，event_id 供投递去重，occurred_at 供消费方排序。
	// 不放昵称/邮箱/手机——事实以库为准，消费方需要时回查 /userinfo。
	data, err := json.Marshal(map[string]string{
		"sub":         e.Subject,
		"event_id":    e.ID,
		"occurred_at": e.OccurredAt.Format(time.RFC3339),
	})
	if err != nil {
		return err
	}

	// PutEvents 的条目按 CloudEvents 1.0 命名；Data 是 JSON 字符串而不是嵌套对象。
	body := map[string]any{
		"EventBusName": b.bus,
		"EventList": []map[string]any{{
			"Specversion":     "1.0",
			"Id":              e.ID,
			"Source":          e.Source,
			"Type":            e.Type,
			"Subject":         e.Subject,
			"Time":            e.OccurredAt.Format(time.RFC3339),
			"Datacontenttype": "application/json",
			"Data":            string(data),
		}},
	}

	resp, err := b.client.CallApi(&openapi.Params{
		Action:      tea.String("PutEvents"),
		Version:     tea.String(apiVersion),
		Protocol:    tea.String("HTTPS"),
		Pathname:    tea.String("/"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		BodyType:    tea.String("json"),
		ReqBodyType: tea.String("json"),
		Style:       tea.String("RPC"),
	}, &openapi.OpenApiRequest{Body: body}, &util.RuntimeOptions{
		ConnectTimeout: tea.Int(1000),
		ReadTimeout:    tea.Int(3000),
	})
	if err != nil {
		return err
	}
	// HTTP 200 也可能逐条带错误（总线不存在、无权限、序列化失败），必须看 EntryList。
	return checkEntries(resp)
}

// checkEntries 检查 PutEvents 响应的逐条结果。
func checkEntries(resp map[string]any) error {
	entries, ok := resp["EntryList"].([]any)
	if !ok || len(entries) == 0 {
		return fmt.Errorf("events: PutEvents 响应缺少 EntryList")
	}
	for _, raw := range entries {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if code, _ := entry["ErrorCode"].(string); code != "" {
			msg, _ := entry["ErrorMessage"].(string)
			return fmt.Errorf("events: PutEvents 失败 %s: %s", code, msg)
		}
	}
	return nil
}
