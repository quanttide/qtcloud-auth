# 租户领域规范

回答的问题：量潮云的多租户模型里，组织、租户、成员与权限是什么关系，v1 落到哪些实体、API 与存储。

量潮云的多租户模型为 `Organization → Tenant → Project → Category → Resource`。Organization（组织）是企业或组织主体，Tenant（租户）是独立的数据与权限隔离空间，两者不是同一个概念，不共用 ID。真正的数据隔离边界只有 Tenant，Organization 只是把多个 Tenant 组织起来的上层主体，不构成新的隔离层；Project、Category、Resource 是 Tenant 内部的数据组织结构，例如 `hermes / journal / session.md`。

相比原来 `tenants` 集合只记录“账号属于哪些租户”，模型升级为组织、租户、账号三者之间的关系。v1 只实现必要的领域对象与关系，组织架构、部门、工作空间协作等复杂能力暂不实现。本文档明确实体、关系、权限、生命周期与 API 契约，作为后续实现与云 API 规范修改的依据。

## 领域原则

- Organization 是归属主体，Tenant 是隔离主体：一个 Organization 可以拥有多个 Tenant，一个 Tenant 在 v1 只归属一个 Organization。
- Tenant 是权限边界，不是组织架构：Organization 的归属不自动产生 Tenant 的访问权限。
- User 通过 Membership 访问 Tenant：User 身份由身份云（qtcloud-auth）管理，Tenant Membership 由量潮云 Provider 管理，未来可接入身份云组织能力。
- Tenant Context 是业务 API 的统一上下文：客户端可以选择 Tenant，但只能通过服务端验证后的 Membership 或绑定 Tenant 的项目令牌获得访问权限。

按这条边界，模型可以自然支撑一个企业多个独立数据空间、一个用户加入多个企业、一个用户在不同数据空间拥有不同权限、Agent 绑定某个数据空间下的项目、企业更名不影响业务数据路径，同时不迫使 v1 实现复杂的企业组织管理系统。

## 领域模型

### Organization

Organization 是 Tenant 的归属主体。量潮科技（`quanttide`）可以同时拥有 `quanttide-founder`、`quanttide-internal`、`quanttide-research` 三个 Tenant，Acme（`acme`）拥有 `acme-production` 与 `acme-sandbox`。

一个 Organization 可以拥有多个 Tenant；一个 Tenant 在 v1 只属于一个 Organization。Tenant 同时归属多个 Organization 会引入共同所有权、成员继承与跨组织授权问题，暂不支持。

```json
{
  "id": "quanttide",
  "name": "量潮科技",
  "status": "active",
  "createdAt": "2026-12-17T08:00:00Z",
  "updatedAt": "2026-12-17T08:00:00Z"
}
```

- `id`：稳定唯一标识；
- `name`：展示名称；
- `status`：`active` / `suspended`；
- `createdAt` / `updatedAt`：创建与最后修改时间，ISO 8601。

### Tenant

Tenant 是真正的隔离单元，拥有独立的数据空间、成员关系、项目集合、访问权限与资源读写边界。量潮科技的生产数据与实验数据可以分属两个 Tenant：即使同属一家企业，也不因此自动互相访问。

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

- `id`：稳定标识，不用展示名称作主键；
- `organization`：归属 Organization，明确 Tenant 的归属；
- `name`：展示名称；
- `description`：描述；
- `status`：`active` / `suspended`；
- `createdAt` / `updatedAt`：创建与最后修改时间，ISO 8601。

### User

User 由身份云（qtcloud-auth）管理。量潮云 Provider 不重复管理用户的基本身份信息，只使用身份云返回的 `sub` 作为稳定标识。

### Membership

Membership 是 User 对 Tenant 的访问关系，权限判断的核心。同一个用户可以属于多个 Organization、属于同一 Organization 下的多个 Tenant、属于不同 Organization 下的多个 Tenant，并在不同 Tenant 拥有不同角色。归属 Organization 不自动获得其下 Tenant 的访问权限：量潮科技的员工并不自动能访问量潮科技旗下所有 Tenant。

```json
{
  "id": "membership_001",
  "tenant": "quanttide-founder",
  "sub": "2e427416-fd73-448c-bc72-cc46893e2e50",
  "role": "owner",
  "status": "active",
  "createdAt": "2026-12-17T08:00:00Z"
}
```

- `id`：成员关系标识；
- `tenant`：所属 Tenant；
- `sub`：身份云用户标识；
- `role`：Tenant 内角色；
- `status`：状态，v1 为 `active`；
- `createdAt`：加入时间。

v1 的 Tenant Role 三级：

- `owner`：租户所有者，可以管理成员和租户；
- `admin`：租户管理员，可以管理成员和业务资源；
- `member`：普通成员，可以使用授权范围内的资源。

### Platform Principal

平台管理员与普通 Tenant Membership 分开，属于平台级权限，不写进任何 Tenant 的成员记录：

```json
{
  "sub": "user_platform_admin",
  "role": "platform_admin"
}
```

Tenant Role 与 Platform Role 由此分开，不再用一个含义模糊的 `admin` 代表所有租户的管理员。

### 生命周期

Organization 与 Tenant 的 `status` 在 v1 只有 `active` 与 `suspended` 两个取值；Tenant 创建、停用与删除的完整生命周期规范属于阶段二。`id` 是稳定标识：企业改名、租户改名都不改变 ID，也不改变桶内一级目录。

## 身份与权限关系

各关系是否自动产生权限：

- User 属于 Organization：不产生权限。
- Tenant 属于 Organization：不产生权限。
- User 属于 Tenant（Membership）：产生权限。
- User 是 Tenant Owner：产生租户管理权限。
- User 是 Platform Admin：产生平台管理权限。

Organization 在 v1 只承担归属与分组职责，不承担权限继承，因此暂不需要 OrganizationMembership：

```text
Organization: quanttide
    |
    +-- Tenant: quanttide-founder
    |       +-- user_001: owner
    |       +-- user_002: member
    |
    +-- Tenant: quanttide-internal
    |       +-- user_001: admin
    |
    +-- Tenant: quanttide-research
            +-- user_003: owner
```

`user_001` 可以访问前两个 Tenant，不能访问第三个。将来需要企业管理员一次性管理旗下所有 Tenant 时，再引入 OrganizationMembership 与组织级角色，不必提前实现。

## Tenant Context

Tenant Context 是 API 运行时的统一授权上下文，服务端验证 Membership 或项目令牌后建立：

```json
{
  "tenant": {
    "id": "quanttide-founder",
    "organization": "quanttide"
  },
  "principal": {
    "type": "user",
    "sub": "user_001"
  },
  "membership": {
    "id": "membership_001",
    "role": "owner"
  }
}
```

这是服务端内部上下文，不是客户端可以提交的对象。

### 凭据处理流程

1. 客户端携带 `Authorization: Bearer <access_token>` 请求业务 API；
2. 量潮云 Provider 调用身份云 `GET /userinfo` 解析 User，见 [Provider API 参考](../../api-references/provider/index.md)；
3. 以 `sub` 查询 Tenant Membership，得到可访问的 Tenant 集合；
4. 结合 `X-Qtcloud-Tenant` 请求头选择当前 Tenant；
5. 建立 Tenant Context，执行业务请求。

### 租户选择规则

| 用户状态 | 请求 Header | 结果 |
|:--|:--|:--|
| 没有任何 Tenant | 未携带 | 403 `tenant_unavailable` |
| 只有一个 Tenant | 未携带 | 自动选择 |
| 只有一个 Tenant | 指定正确 | 正常 |
| 多个 Tenant | 未携带 | 400 `tenant_required` |
| 多个 Tenant | 指定有权访问的 Tenant | 正常 |
| 多个 Tenant | 指定无权访问的 Tenant | 403 `tenant_forbidden` |

“没有任何租户”与“有多个租户但没有选择”是两种不同情况：前者不是请求缺少参数，而是当前用户还没有可用的数据空间，因此单独定义错误码，HTTP 状态码 403：

```json
{
  "code": "tenant_unavailable",
  "message": "No available tenant"
}
```

### 项目令牌

项目令牌已经绑定 Tenant 与 Project：

```json
{
  "tenant": "quanttide-founder",
  "project": "hermes",
  "permissions": ["read", "write"]
}
```

项目令牌自动确定 Tenant 与 Project，不需要用户 Membership。请求显式携带不匹配的 `X-Qtcloud-Tenant` 时返回 403，不能通过修改请求头扩大项目令牌的访问范围。用户 Principal 与项目令牌 Principal 由此共用资源 API，权限来源互不混淆。

## API 契约

现有路径设计保留，补充 Organization 资源。

### Organization API

- `GET /organizations`：当前用户可见的组织列表，v1 可选；
- `GET /organizations/{organization}`：组织详情，v1 建议；
- `GET /organizations/{organization}/tenants`：组织下的 Tenant 列表，v1 建议。

v1 不引入 OrganizationMembership，`GET /organizations` 只返回用户通过 Tenant Membership 可以关联到的组织，不返回仅因企业员工身份而关联的组织。暂无组织选择界面时，`GET /organizations` 可以后置。

### Tenant API

- `GET /tenants`：当前 Principal 可访问的 Tenant 列表，v1 必须；
- `GET /tenants/{tenant}`：Tenant 详情，v1 必须；
- `PUT /tenants/{tenant}`：修改 Tenant 信息，后续实现；
- `GET /tenants/{tenant}/members`：查看成员，v1 建议；
- `PUT /tenants/{tenant}/members`：整份维护成员列表，沿用现有设计。

`GET /tenants` 返回当前 Principal 可访问的 Tenant，不是平台上的全部 Tenant。响应携带 Organization 归属与用户角色，客户端可以按 Organization 分组展示：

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
      "role": "admin"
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

### Projects API

保留现有路径，不增加 Organization 或 Tenant 前缀：Tenant Context 决定数据范围，Project 决定 Tenant 内部的内容组织范围。

```http
GET    /projects
GET    /projects/{project}

GET    /projects/{project}/categories
GET    /projects/{project}/categories/{category}

GET    /projects/{project}/categories/{category}/resources
GET    /projects/{project}/categories/{category}/resources/{resource}

PUT    /projects/{project}/categories/{category}/resources/{resource}
DELETE /projects/{project}/categories/{category}/resources/{resource}
```

### 平台管理 API

平台管理接口独立于普通 Tenant API，跨租户权限不隐藏在普通接口里。未来形态如 `GET /platform/organizations`、`GET /platform/tenants` 与 `GET /platform/tenants/{tenant}`。v1 不实现完整的平台管理 API，跨租户写操作需要明确的授权与审计。

## 存储结构

Organization 不进入业务内容桶的目录层级，桶内路径保持 `<tenant>/<project>/<category>/<resource>`：

```text
qtcloud-provider/
├── metadata.json
├── products/
│   └── auth.json
├── organizations/
│   ├── quanttide.json
│   └── acme.json
├── tenants/
│   ├── quanttide-founder.json
│   ├── quanttide-internal.json
│   └── acme-production.json
├── quanttide-founder/
│   ├── hermes/
│   │   ├── journal/
│   │   └── profile/
│   └── pi/
│       └── journal/
├── quanttide-internal/
│   └── default/
│       └── journal/
└── acme-production/
    └── default/
        └── journal/
```

`organizations/` 与 `tenants/` 是平台级管理数据，不属于租户内容目录。这样组织有三个好处：已有内容路径不变；项目令牌的绑定方式不受影响；Organization 归属关系变化不需要迁移整个 Tenant 的业务数据。

## 实施阶段

### 阶段一：基础领域模型

v1 必须完成：

- 增加 Organization 实体；
- Tenant 增加 `organization` 归属字段；
- 明确 Tenant ID 是稳定标识；
- Membership 作为独立领域关系；
- 区分 Tenant Role 与 Platform Role；
- 建立 Tenant Context；
- 保留 `X-Qtcloud-Tenant`；
- 保留现有 Projects API 路径。

### 阶段二：管理 API

v1 后续：

- Organization 查询接口；
- Tenant 详情接口；
- Tenant 成员查询与维护；
- Tenant 创建、停用和删除的生命周期规范；
- 平台管理员权限与跨租户审计。

### 阶段三：组织级能力

v2：

- OrganizationMembership；
- Organization Owner 与 Admin；
- 组织级成员继承；
- 组织级 Tenant 管理；
- Tenant 之间的资源共享；
- 企业级 SSO 与计费。

## 对云 API 规范的修改

- 租户定义：在“隔离单元，但不进路径”的基础上，增加 Tenant 与 Organization 的领域定义；
- 租户归属：`tenants` 集合增加 Organization，Tenant 关联 Organization；
- Tenant JSON：增加 `organization` 字段，明确身份与成员关系；
- 角色：`role=admin` 拆分为 Tenant Role 与 Platform Role；
- `GET /tenants`：返回 Organization 归属信息；
- Tenant Context：明确为服务端统一的授权上下文；
- Metadata：保持租户作为第一级目录，不增加 Organization 层级；
- 项目令牌：继续绑定 Tenant 与 Project。

当前 `tenants` JSON 将成员数组嵌入租户记录，v1 暂时保留这种物理存储，避免为 OSS 增加过多读写操作；代码层将 Tenant 与 Membership 建模为独立对象，需要按成员反向查询时再考虑独立 Membership 集合。
