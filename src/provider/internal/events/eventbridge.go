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
	credential "github.com/aliyun/credentials-go/credentials"
)

// apiVersion 是 EventBridge 的 OpenAPI 版本（固定，不随事件契约变化）。
const apiVersion = "2020-04-01"

// Bridge 用阿里云 EventBridge 发布事件。
type Bridge struct {
	client *openapi.Client
	bus    string
}

// NewBridge 创建总线发布器：region 决定数据面 endpoint（eventbridge-console.<region>.aliyuncs.com，
// 数据面走 console 域名，与管控面不同），
// bus 是自定义总线名。
// 凭证走阿里云默认凭证链（依次尝试）：环境变量 AK → 实例/函数计算 RAM 角色 → 配置文件。
// 在 FC 上由环境变量 ALIBABA_CLOUD_ECS_METADATA 指向角色名即可，不需要把 AK 塞进容器。
// 注意：必须显式创建凭证——openapi.NewClient 不会自动配，Credential 为 nil 时
// CallApi 在签名处空指针（实测：线上写路径全部 502）。
func NewBridge(region, bus string) (*Bridge, error) {
	if region == "" || bus == "" {
		return nil, fmt.Errorf("events: region 与 bus 都必须配置")
	}
	cred, err := credential.NewCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("events: 初始化凭证失败: %w", err)
	}
	c, err := openapi.NewClient(&openapi.Config{
		Endpoint:   tea.String("eventbridge-console." + region + ".aliyuncs.com"),
		RegionId:   tea.String(region),
		Credential: cred,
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

	// PutEvents：RPC 风格 POST /，Action/Version 走 query——形态以官方 CLI 插件
	// dry-run 为准（endpoint 是 eventbridge-console.*，不是普通 eventbridge.*）。
	// 条目按 CloudEvents 1.0 命名；Data 是 JSON 字符串而不是嵌套对象。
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

// checkEntries 检查 PutEvents 响应。CallApi 返回 {body, headers, statusCode} 包装，
// 报文在 body 里；成功形态 {Success, Code, Data, RequestId}，逐条结果（若有）在 Data.EntryList。
func checkEntries(resp map[string]any) error {
	payload := resp
	if raw, ok := resp["body"]; ok {
		switch b := raw.(type) {
		case string:
			parsed := map[string]any{}
			if err := json.Unmarshal([]byte(b), &parsed); err != nil {
				return fmt.Errorf("events: PutEvents 响应体不是 JSON: %w", err)
			}
			payload = parsed
		case map[string]any:
			payload = b
		default:
			return fmt.Errorf("events: PutEvents 响应体类型未知: %T", raw)
		}
	}
	// 顶层 Success/Code（实测成功形态）：HTTP 200 也可能业务失败
	if success, ok := payload["Success"].(bool); ok {
		if !success {
			code, _ := payload["Code"].(string)
			return fmt.Errorf("events: PutEvents 失败（%s）", code)
		}
	} else if list := entryListOf(payload); len(list) == 0 {
		// 既无 Success 也无 EntryList：响应形态未知，不当成功
		keys := make([]string, 0, len(payload))
		for k := range payload {
			keys = append(keys, k)
		}
		return fmt.Errorf("events: PutEvents 响应形态未知（键: %v）", keys)
	}
	// 逐条结果：EntryList 可能在顶层或 Data 内；有就逐条查错误
	list := entryListOf(payload)
	for _, raw := range list {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if code, _ := entry["ErrorCode"].(string); code != "" {
			msg, _ := entry["ErrorMessage"].(string)
			return fmt.Errorf("events: PutEvents 逐条失败 %s: %s", code, msg)
		}
	}
	return nil
}

// entryListOf 取逐条结果列表（顶层或 Data 内），没有则 nil。
func entryListOf(payload map[string]any) []any {
	if list, ok := payload["EntryList"].([]any); ok {
		return list
	}
	if data, ok := payload["Data"].(map[string]any); ok {
		if list, ok := data["EntryList"].([]any); ok {
			return list
		}
	}
	return nil
}
