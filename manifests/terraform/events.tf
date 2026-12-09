# 事件总线（应用级）：身份事实的出口。
#
# 为什么建自定义总线而不是让订阅方读库：账号事实（建号、改密、删号、角色变更）要在
# 别的应用里触发失效动作（清身份缓存、刷名单），跨库读等于把 auth 的表结构变成公共契约；
# 发事件则只把「谁、发生了什么、什么时候」播出去，订阅方按类型接。
#
# 事件契约见 src/provider/internal/events/events.go：载荷只带 sub / event_id / occurred_at。

resource "alicloud_event_bridge_event_bus" "this" {
  event_bus_name = local.app_name_prefix
  description    = "qtcloud-auth 身份事件（user.created / user.updated / user.password_changed / user.deleted）"
}

data "alicloud_account" "current" {}

# 发事件只需要 PutEvents 一个动作，且只限本总线；不挂 EventBridge 全量系统策略。
resource "alicloud_ram_policy" "fc_put_events" {
  policy_name = "${local.app_name_prefix}-put-events"

  policy_document = jsonencode({
    Version = "1"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["eventbridge:PutEvents"]
        Resource = ["acs:eventbridge:${var.region}:${data.alicloud_account.current.id}:eventbus/${alicloud_event_bridge_event_bus.this.event_bus_name}"]
      }
    ]
  })

  description = "允许 FC 角色向 qtcloud-auth 事件总线写事件"
}

resource "alicloud_ram_role_policy_attachment" "fc_put_events" {
  policy_name = alicloud_ram_policy.fc_put_events.policy_name
  policy_type = "Custom"
  role_name   = alicloud_ram_role.fc.role_name
}
