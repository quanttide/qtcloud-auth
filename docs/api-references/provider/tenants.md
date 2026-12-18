# 租户 API 参考

租户领域的 API 契约（v1，阶段一）。本文档定义契约，实现于量潮云 Provider；身份云（qtcloud-auth）不提供本页端点。领域模型与存储结构见[租户领域规范](../../dev-guide/provider/tenant.md)。

## 鉴权与租户上下文

认证与租户解析是两个独立的过程：认证确定 Principal 是谁，租户解析确定 Principal 能进入哪个 Tenant。

- **认证**：User 凭证（登录态 JWT 或长期令牌 PAT，签发见 [Provider API 参考](index.md)）经身份云 `GET /userinfo` 解析 User；项目令牌直接解析出绑定的 Project 与 Tenant，不进入 User / Membership 模型；
- **租户解析**：User Principal 以 `sub` 查 Membership（`status` 非 `active` 的 Membership 不建立 Tenant Context，按无权访问处理），结合 `X-Qtcloud-Tenant` 选择当前 Tenant；Project Principal 直接绑定，不允许切换。

用户即 TenantUser，授权判断只看 Membership 的有效权限集合（`permissions`），`role` 只是建成员所用模板，不参与运行时授权。完整流程与 Tenant Context 定义见[租户领域规范](../../dev-guide/provider/tenant.md)。

多租户用户用 `X-Qtcloud-Tenant` 请求头选择当前 Tenant：

| 用户状态 | 请求 Header | 结果 |
|:--|:--|:--|
| 没有任何 Tenant | 未携带 | 403 `tenant_unavailable` |
| 只有一个 Tenant | 未携带 | 自动选择 |
| 只有一个 Tenant | 指定正确 | 正常 |
| 多个 Tenant | 未携带 | 400 `tenant_required` |
| 多个 Tenant | 指定有权访问的 Tenant | 正常 |
| 多个 Tenant | 指定无权访问的 Tenant | 403 `tenant_forbidden` |

项目令牌的边界：

- 不出现在 `GET /tenants` 的用户租户列表中；
- 不拥有 Membership；
- 不允许调用成员管理接口；
- 不能通过修改 `X-Qtcloud-Tenant` 切换租户，显式携带不匹配的请求头返回 403；
- 只能访问绑定 Tenant 内其 `permissions` 允许的 Project 资源。

## 错误语义

| 场景 | 状态码 |
|---|---|
| 未认证（无凭证或凭证无效） | 401 |
| Tenant 不存在 | 404 |
| Tenant 存在但当前 Principal 无权访问 | 403 `tenant_forbidden` |
| 业务 API 需要 Tenant Context 但用户无任何 Tenant 且未携带选择头 | 403 `tenant_unavailable` |
| 多个 Tenant 未携带选择头 | 400 `tenant_required` |
| Membership 非 `active` | 不建立 Tenant Context，按无权访问处理（403） |
| `role` / `permissions` 词表外取值 | 400 |
| 违反最低管理保障（无 `manage_tenant` 持有者） | 409 |
| 成员列表版本冲突（`If-Match` 不匹配） | 412 |
| 成员维护缺失 `If-Match` | 428 |
| 操作者未持有被授予或撤销的权限 | 403 |

## GET /tenants

当前 Principal 可访问的 Tenant 列表，不是平台上的全部 Tenant。v1 必须。

本接口是租户发现入口，不需要 `X-Qtcloud-Tenant`；用户没有任何 Tenant 时返回空集合，不返回 403——空集合是正常业务状态，`tenant_unavailable` 只属于需要 Tenant Context 的业务 API。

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
      "role": "owner",
      "permissions": ["read", "write", "manage_members", "manage_tenant"]
    },
    {
      "id": "quanttide-internal",
      "name": "Internal Space",
      "organization": {
        "id": "quanttide",
        "name": "量潮科技"
      },
      "role": "member",
      "permissions": ["read", "write"]
    },
    {
      "id": "acme-production",
      "name": "Production",
      "organization": {
        "id": "acme",
        "name": "Acme"
      },
      "role": "member",
      "permissions": ["read", "write"]
    }
  ]
}
```

- `role`：当前用户在该租户所用模板，`owner`（TenantOwner）或 `member`（TenantMember），仅作展示；
- `permissions`：当前用户在该租户的有效权限集合——租户切换器与工作区首页据此判断管理能力，不需要为拿自己的权限拉取成员列表；
- **客户端不得将 `role` 作为授权依据**：管理界面的可见性依据 `permissions` 判断，服务端始终执行最终授权校验；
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

查看成员，v1 建议。返回该租户的 TenantUser 列表，每项由 Membership 记录展开。

成功返回 200，响应头携带 `ETag`（成员列表当前版本，如 `"members-v12"`，列表任何变更后递增）：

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
- `role`：建成员所用模板，`owner` / `member`，仅作展示；
- `permissions`：最终有效权限集合（快照），词表为 `read` / `write` / `manage_members` / `manage_tenant`，语义见[租户领域规范](../../dev-guide/provider/tenant.md)；
- Membership 的 `id` 是存储结构内部标识，不在本接口暴露。

仅 TenantUser 可查看；无权访问返回 403 `tenant_forbidden`。

## PUT /tenants/{tenant}/members

整份维护成员列表（写 Membership 存储结构与有效权限集合），沿用现有设计。需持有 `manage_members`，无权返回 403 `tenant_forbidden`。

**并发控制（必填）**：请求必须携带 `If-Match`，取自最近一次 `GET` 响应的 `ETag`。版本不匹配返回 412 Precondition Failed；缺失 `If-Match` 返回 428 Precondition Required——必填是为了杜绝静默覆盖其他管理员的修改。成功替换返回 204，响应携带新 `ETag`。

**原子性**：词表校验、防提升检查、租户不变量与版本比对全部通过后一次性写入，任何一项失败都不落盘。

**权限校验按差异进行**：服务端比对当前成员列表与请求列表，对每一条新增或撤销的权限做授权检查——操作者自身必须持有该权限，试图授予或撤销自身未持有的权限返回 403；未变化的权限不重复校验，因此只持 `manage_members` 的操作者可以提交包含 Owner 条目的完整列表，只要 Owner 的权限未被改动。服务端校验的是最终有效权限，不是只校验请求里的权限字符串是否合法。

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
- 每个 Tenant 必须至少保留一个持有 `manage_tenant` 的成员，否则返回 409（语义对齐身份云「最后一个管理员不可撤销」）；
- `sub` 必须是身份云已有用户，未知用户返回 400。

成功返回 204，Membership 变更（含权限集合）即时生效。

## Organization API

- `GET /organizations`：当前用户可见的组织列表，v1 可选——只返回用户经 Tenant Membership 可以关联到的组织，不返回仅因企业员工身份而关联的组织；
- `GET /organizations/{organization}`：组织详情，v1 建议；
- `GET /organizations/{organization}/tenants`：组织下的 Tenant 列表，v1 建议——只返回当前 Principal 有权访问的 Tenant。

Organization 的可见性不自动授予其下 Tenant 的访问权：一个用户可见某 Organization，不代表能访问该组织下他未加入的 Tenant。Organization 是归属关系，Tenant Membership 才是访问关系，不要把 Organization 误用成新的授权边界。v1 不引入 OrganizationMembership。暂无组织选择界面时，`GET /organizations` 可以后置。

## PUT /tenants/{tenant}

修改 Tenant 信息，后续实现（阶段二）。

## Projects API

路径不带 Organization 或 Tenant 前缀，保持现有设计：Tenant Context 决定数据范围，Project 决定租户内部的内容组织范围。路径清单与资源契约见云 API 规范，不在本页展开。
