# 事件总线：**一个体系一条**（quanttide），不按服务分。
#
# 为什么不分服务：命名空间由事件自带的 source/type 字段管，总线只当传输介质；
# 按服务分总线后，M 个订阅方 × N 个生产者 = M×N 条规则，新服务上线所有订阅方
# 都要补规则，耦合从代码搬进控制台。权限不靠总线隔离：每服务一个角色、策略里
# Resource 指向本总线、动作只给 PutEvents（见下）。
#
# 事件契约见 src/provider/internal/events/events.go：载荷只带 sub / event_id / occurred_at，
# source 为 qtcloud.auth。

resource "alicloud_event_bridge_event_bus" "this" {
  count          = var.create_event_bus ? 1 : 0
  event_bus_name = var.events_bus_name
  description    = "量潮体系事件总线（事件自带 source 命名空间，如 qtcloud.auth）"
}

data "alicloud_account" "current" {}

# 发事件只需要 PutEvents 一个动作，且只限本总线；不挂 EventBridge 全量系统策略。
# 总线是体系级共享的，但这条策略只绑在 qtcloud-auth 的角色上——别人拿不到。
resource "alicloud_ram_policy" "fc_put_events" {
  policy_name = "${local.app_name_prefix}-put-events"

  policy_document = jsonencode({
    Version = "1"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["eventbridge:PutEvents"]
        Resource = ["acs:eventbridge:${var.region}:${data.alicloud_account.current.id}:eventbus/${var.events_bus_name}"]
      }
    ]
  })

  description = "允许 qtcloud-auth 的 FC 角色向体系总线 quanttide 写事件"
}

resource "alicloud_ram_role_policy_attachment" "fc_put_events" {
  policy_name = alicloud_ram_policy.fc_put_events.policy_name
  policy_type = "Custom"
  role_name   = alicloud_ram_role.fc.role_name
}
