# 租户 API 参考

租户领域的 API 契约（v1，阶段一）。本文档定义契约，实现于量潮云 Provider；身份云（qtcloud-auth）不提供本页端点。领域模型与存储结构见[租户领域规范](../../dev-guide/provider/tenant.md)。

## 鉴权与租户上下文

用户请求携带 `Authorization: Bearer <access_token>`（登录态 JWT 或长期令牌 PAT，签发见 [Provider API 参考](index.md)）。服务端经身份云 `GET /userinfo` 解析 User，以 `sub` 查 Membership 建立 Tenant Context——用户即 TenantUser，授权判断只看 Membership 的有效权限集合（`permissions`），`role` 只是建成员所用模板。

多租户用户用 `X-Qtcloud-Tenant` 请求头选择当前 Tenant：

| 用户状态 | 请求 Header | 结果 |
|:--|:--|:--|
| 没有任何 Tenant | 未携带 | 403 `tenant_unavailable` |
| 只有一个 Tenant | 未携带 | 自动选择 |
| 只有一个 Tenant | 指定正确 | 正常 |
| 多个 Tenant | 未携带 | 400 `tenant_required` |
| 多个 Tenant | 指定有权访问的 Tenant | 正常 |
| 多个 Tenant | 指定无权访问的 Tenant | 403 `tenant_forbidden` |

项目令牌已绑定 Tenant 与 Project，自动确定租户，不需要 Membership；显式携带不匹配的 `X-Qtcloud-Tenant` 返回 403，不能通过修改请求头扩大项目令牌的访问范围。

## GET /tenants

当前 Principal 可访问的 Tenant 列表，不是平台上的全部 Tenant。v1 必须。

成功返回 200：

```json
{
  "tenants": [
    {
      "id": "quanttide-founder",
      "name": "Founder Space",
      "organization": {
        "id": "quanttide",
        "name": "量潮科技"
      },
      "role": "owner"
    },
    {
      "id": "quanttide-internal",
      "name": "Internal Space",
      "organization": {
        "id": "quanttide",
        "name": "量潮科技"
      },
      "role": "member"
    },
    {
      "id": "acme-production",
      "name": "Production",
      "organization": {
        "id": "acme",
        "name": "Acme"
      },
      "role": "member"
    }
  ]
}
```

- `role`：当前用户在该租户所用模板，`owner`（TenantOwner）或 `member`（TenantMember）；
- 列表不返回权限集合，成员权限经 `GET /tenants/{tenant}/members` 查看；
- 响应携带 Organization 归属，客户端可以按 Organization 分组展示。

## GET /tenants/{tenant}

Tenant 详情，v1 必须。

成功返回 200：

```json
{
  "id": "quanttide-founder",
  "organization": "quanttide",
  "name": "Founder Space",
  "description": "量潮创始人工作空间",
  "status": "active",
  "createdAt": "2026-12-17T08:00:00Z",
  "updatedAt": "2026-12-17T08:00:00Z"
}
```

用户不是该租户的 TenantUser 时返回 403 `tenant_forbidden`；租户不存在返回 404。

## GET /tenants/{tenant}/members

查看成员，v1 建议。返回该租户的 TenantUser 列表，每项由 Membership 记录展开：

```json
{
  "members": [
    {
      "sub": "2e427416-fd73-448c-bc72-cc46893e2e50",
      "role": "owner",
      "permissions": ["read", "write", "manage_members", "manage_tenant"],
      "status": "active",
      "createdAt": "2026-12-17T08:00:00Z"
    },
    {
      "sub": "u2",
      "role": "member",
      "permissions": ["read", "write"],
      "status": "active",
      "createdAt": "2026-12-17T09:00:00Z"
    }
  ]
}
```

- `sub`：身份云用户标识，展示名经身份云解析，本接口不重复存储；
- `role`：建成员所用模板，`owner` / `member`；
- `permissions`：最终有效权限集合（快照），词表为 `read` / `write` / `manage_members` / `manage_tenant`，语义见[租户领域规范](../../dev-guide/provider/tenant.md)；
- Membership 的 `id` 是存储结构内部标识，不在本接口暴露。

仅 TenantUser 可查看；无权访问返回 403 `tenant_forbidden`。

## PUT /tenants/{tenant}/members

整份维护成员列表（写 Membership 存储结构与有效权限集合），沿用现有设计。需持有 `manage_members`，无权返回 403 `tenant_forbidden`。

请求体为成员数组，整份替换：

```json
{
  "members": [
    {
      "sub": "2e427416-fd73-448c-bc72-cc46893e2e50",
      "role": "owner",
      "permissions": ["read", "write", "manage_members", "manage_tenant"],
      "status": "active"
    },
    {
      "sub": "u2",
      "role": "member",
      "permissions": ["read", "write"],
      "status": "active"
    }
  ]
}
```

- `role` ∈ `owner` / `member`，`permissions` 词表为 `read` / `write` / `manage_members` / `manage_tenant`，其他取值返回 400；
- 防权限提升：授予或撤销任何权限，操作者自身必须持有该权限——服务端校验最终有效权限，不是只校验请求里的权限字符串是否合法；试图授予或撤销自身未持有的权限返回 403；
- 每个 Tenant 必须至少保留一个持有 `manage_tenant` 的成员，否则返回 409（语义对齐身份云「最后一个管理员不可撤销」）；
- `sub` 必须是身份云已有用户，未知用户返回 400。

成功返回 204，Membership 变更（含权限集合）即时生效。

## Organization API

- `GET /organizations`：当前用户可见的组织列表，v1 可选——只返回用户经 Tenant Membership 可关联到的组织，不返回仅因企业员工身份而关联的组织；
- `GET /organizations/{organization}`：组织详情，v1 建议；
- `GET /organizations/{organization}/tenants`：组织下的 Tenant 列表，v1 建议。

v1 不引入 OrganizationMembership。暂无组织选择界面时，`GET /organizations` 可以后置。

## PUT /tenants/{tenant}

修改 Tenant 信息，后续实现（阶段二）。

## Projects API

路径不带 Organization 或 Tenant 前缀，保持现有设计：Tenant Context 决定数据范围，Project 决定租户内部的内容组织范围。路径清单与资源契约见云 API 规范，不在本页展开。
