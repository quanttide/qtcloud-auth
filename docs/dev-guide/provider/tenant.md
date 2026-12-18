# 租户领域规范

回答的问题：量潮云的多租户模型里，组织、租户、成员与权限是什么关系，v1 落到哪些实体、API 与存储。

量潮云的多租户模型为 `Organization → Tenant → Project → Category → Resource`。Organization（组织）是企业或组织主体，Tenant（租户）是独立的数据与权限隔离空间，两者不是同一个概念，不共用 ID。真正的数据隔离边界只有 Tenant，Organization 只是把多个 Tenant 组织起来的上层主体，不构成新的隔离层；Project、Category、Resource 是 Tenant 内部的数据组织结构，例如 `hermes / journal / session.md`。

相比原来 `tenants` 集合只记录“账号属于哪些租户”，模型升级为组织、租户、账号三者之间的关系。v1 只实现必要的领域对象与关系，组织架构、部门、工作空间协作等复杂能力暂不实现。本文档明确实体、关系、权限、生命周期与 API 契约，作为后续实现与云 API 规范修改的依据。

## 领域原则

- Organization 是归属主体，Tenant 是隔离主体：一个 Organization 可以拥有多个 Tenant，一个 Tenant 在 v1 只归属一个 Organization。
- Tenant 是权限边界，不是组织架构：Organization 的归属不自动产生 Tenant 的访问权限。
- User 通过 Membership 访问 Tenant：User 身份由身份云（qtcloud-auth）管理，Tenant Membership 由量潮云 Provider 管理，未来可接入身份云组织能力。
- Membership 是存储结构，不是领域对象：领域概念是 TenantUser、TenantOwner 与 TenantMember，由 Membership 记录派生。
- Permission 是显性的授权事实：动作具名、归属于授权边界，授权判断只看有效权限集合；Role 只是预设授权模板，不参与运行时判断。
- 身份事实归身份云，授权事实归量潮云 Provider：Permission 是 Provider 的领域模型，不引入独立的权限管理服务。
- Tenant Context 是业务 API 的统一上下文：客户端可以选择 Tenant，但只能通过服务端验证后的 Membership 或绑定 Tenant 的项目令牌获得访问权限；Tenant Context 是请求级上下文，不是用户身份的一部分。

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

### Permission

Permission 是显性的授权事实：主体可以执行什么动作。每个 Permission 都是具名动作，必须归属于明确的授权边界——用户授权归属 Tenant，项目令牌授权归属 Project，脱离授权边界的 Permission 不存在。

v1 词表平台统一，共四项：

| Permission | 含义 |
|---|---|
| `read` | 读取授权范围内的资源 |
| `write` | 创建、修改授权范围内的资源 |
| `manage_members` | 管理 Tenant 成员及成员授权 |
| `manage_tenant` | 管理 Tenant 配置与生命周期 |

权限之间存在语义包含关系：`manage_tenant` 包含 `manage_members`——能管理租户配置与生命周期，自然能管理其成员与授权，避免出现「能管租户却不能管成员」的组合。包含关系只用于语义判断与模板定义，存储与判断仍以完整有效权限集合为准。

v1 不支持租户自定义词表；需要租户级扩展时再评估。

### Membership（存储结构）

Membership 是 User 对 Tenant 的访问关系的存储结构，一份记录承载两件事：归属（这个用户是不是这个租户的 TenantUser）与有效权限集合（这个 TenantUser 能做什么）。它不是领域对象——领域定义从 Membership 派生三个概念，见下。记录保存的是最终有效权限集合的快照，不是「Role 默认值加附加项」的运行时计算：成员创建时按 Role 初始化权限集合，之后的显性授予与撤销直接改写这份集合，Role 的默认权限不会覆盖已明确设置的权限。同一个用户可以属于多个 Organization、属于同一 Organization 下的多个 Tenant、属于不同 Organization 下的多个 Tenant，并在不同 Tenant 拥有不同权限。归属 Organization 不自动获得其下 Tenant 的访问权限：量潮科技的员工并不自动能访问量潮科技旗下所有 Tenant。

```json
{
  "id": "membership_001",
  "tenant": "quanttide-founder",
  "sub": "2e427416-fd73-448c-bc72-cc46893e2e50",
  "role": "owner",
  "permissions": ["read", "write", "manage_members", "manage_tenant"],
  "status": "active",
  "createdAt": "2026-12-17T08:00:00Z"
}
```

- `id`：成员关系标识；
- `tenant`：所属 Tenant；
- `sub`：身份云用户标识；
- `role`：所用预设授权模板，`owner` / `member`，v1 只有两个取值；
- `permissions`：最终有效权限集合，词表见 Permission 节，运行时授权只看它；
- `role` 与 `permissions` 不强制一致：显性调整权限后，两者可以偏离；
- `status`：状态，v1 为 `active`；
- `createdAt`：加入时间。

存量记录缺 `permissions` 字段时按模板推导默认包（`owner` → 四项全量，`member` → `read` / `write`），读到即补写（惰性回填）。

### 领域派生：TenantUser、TenantOwner、TenantMember

API 契约与权限判断只说领域概念，不说存储结构。Role 是预设授权模板，不是第二套授权判断机制——授权公式只有一条：**Authorization = Membership.permissions**，不与 Role 默认包取交集，Role 不构成任何运行时授权约束：

| 模板 | 初始化权限集合 |
|---|---|
| TenantOwner | `read`、`write`、`manage_members`、`manage_tenant` |
| TenantMember | `read`、`write` |

- **TenantUser**：在租户中拥有 Membership 的用户，是 Tenant Context 的用户主体，回答「谁能访问这个租户」。授权能力由其 Membership 的 `permissions` 决定；一个用户在多个租户有 Membership，就在每个租户各是一个 TenantUser，各带各的权限。
- **TenantOwner**：以 TenantOwner 模板建成员的 TenantUser，默认持有全部四项权限；实际能力以其有效权限集合为准。
- **TenantMember**：以 TenantMember 模板建成员的 TenantUser，默认持有 `read` 与 `write`；实际能力以其有效权限集合为准。

两条模型不变量：

- **允许空权限集合**：`permissions` 为空数组是合法状态，语义为「仅保留归属、无任何操作权限」，授权判断自然拒绝，不需要特殊分支；
- **允许 `owner` 不持有 `manage_tenant`**：模板不构成运行时约束，`role=owner` 而 `permissions` 不含 `manage_tenant` 是合法状态；租户级最低管理保障（至少一个 `manage_tenant` 持有者，见成员维护 API）兜底。

v1 租户角色只有 owner 与 member 两级，且只承担模板职责：需要更细的授权分工时，调整成员的 `permissions`，不新增身份类别。

### Platform Principal

平台管理员与普通 Tenant Membership 分开，属于平台级权限，不写进任何 Tenant 的成员记录：

```json
{
  "sub": "user_platform_admin",
  "role": "platform_admin"
}
```

Tenant Role 与 Platform Role 由此分开，不再用一个含义模糊的 `admin` 代表所有租户的管理员。身份云（qtcloud-auth）当前的账号级 `admin` 角色（`/admin/...` 端点）是平台管理员的过渡实现，租户侧不依赖它。平台管理权限不使用 Permission 词表，独立于租户授权体系。

### 生命周期

Organization 与 Tenant 的 `status` 在 v1 只有 `active` 与 `suspended` 两个取值；Tenant 创建、停用与删除的完整生命周期规范属于阶段二。`id` 是稳定标识：企业改名、租户改名都不改变 ID，也不改变桶内一级目录。

## 身份与权限关系

各关系是否自动产生权限：

- User 属于 Organization：不产生权限。
- Tenant 属于 Organization：不产生权限。
- User 在 Tenant 中有 Membership（即 TenantUser）：产生其 Membership 记载的权限。
- User 是 TenantOwner：按模板初始化为全量权限，实际以有效权限集合为准。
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
    |       +-- user_001: member
    |
    +-- Tenant: quanttide-research
            +-- user_003: owner
```

`user_001` 可以访问前两个 Tenant，不能访问第三个。将来需要企业管理员一次性管理旗下所有 Tenant 时，再引入 OrganizationMembership 与组织级角色，不必提前实现。

## Tenant Context

Tenant Context 是 API 运行时的统一授权上下文，服务端验证 Principal 与其租户访问关系后建立。它是请求级上下文，不是用户身份的一部分：同一用户在不同请求中可以携带不同的租户选择，进入不同的 Tenant Context。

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
  },
  "permissions": ["read", "write", "manage_members", "manage_tenant"]
}
```

这是服务端内部上下文，不是客户端可以提交的对象。`principal` 即 TenantUser；授权判断只看 `permissions`（Membership 有效权限集合的快照），`membership.role` 只说明建成员所用模板——`owner` 为 TenantOwner，`member` 为 TenantMember。

### 认证与租户解析

认证与租户解析是两个独立的过程：认证确定 Principal 是谁，租户解析确定 Principal 能进入哪个 Tenant。项目令牌因此不需要被勉强纳入 User / Membership 模型：

```text
Request
  │
  ▼
认证（Authentication）
  ├── User 凭证（登录态 JWT / PAT）
  │       └── 身份云 GET /userinfo 解析 User
  └── 项目令牌
          └── 解析绑定的 Project 与 Tenant
  │
  ▼
Principal（User Principal / Project Principal）
  │
  ▼
租户解析（Tenant Resolution）
  ├── User Principal：按 sub 查 Membership，结合 X-Qtcloud-Tenant 选择
  └── Project Principal：直接取绑定 Tenant，不允许切换
  │
  ▼
Tenant Context
  │
  ▼
授权（Authorization，只看 permissions）
```

凭据处理流程：

1. 客户端携带 `Authorization: Bearer <access_token>` 请求业务 API；
2. 认证：User 凭证经身份云 `GET /userinfo` 解析 User，见 [Provider API 参考](../../api-references/provider/index.md)；项目令牌直接解析出绑定的 Project 与 Tenant——项目令牌不进入 User / Membership 模型；
3. 租户解析：User Principal 以 `sub` 查 Membership（`status` 非 `active` 的 Membership 不建立 Tenant Context，按无权访问处理），结合 `X-Qtcloud-Tenant` 选择当前 Tenant；Project Principal 直接绑定；
4. 建立 Tenant Context，执行业务请求；授权判断只看 Context 中的 `permissions`。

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

本规则只属于需要 Tenant Context 的业务 API；`GET /tenants` 是租户发现入口，不适用——它对无任何 Tenant 的用户返回空集合，不返回 403。

### 项目令牌

项目令牌已经绑定 Tenant 与 Project：

```json
{
  "tenant": "quanttide-founder",
  "project": "hermes",
  "permissions": ["read", "write"]
}
```

项目令牌自动确定 Tenant 与 Project，不需要用户 Membership。项目令牌与人共用 Permission 词表，但授权边界不同：Permission 是动作定义，Tenant 是用户授权的归属边界，Project 是项目令牌的授权边界——同样持有 `read` / `write`，项目令牌只覆盖所绑定的 Project，用户覆盖整个 Tenant，词表相同不代表资源访问范围相同。

项目令牌的边界：

- 不出现在 `GET /tenants` 的用户租户列表中；
- 不拥有 Membership；
- 不允许调用成员管理接口；
- 不能通过修改 `X-Qtcloud-Tenant` 切换租户；
- 只能访问绑定 Tenant 内其 `permissions` 允许的 Project 资源。

请求显式携带不匹配的 `X-Qtcloud-Tenant` 时返回 403，不能通过修改请求头扩大项目令牌的访问范围。用户 Principal 与项目令牌 Principal 由此共用资源 API，权限来源互不混淆。

## API 契约

现有路径设计保留，补充 Organization 资源。

### Organization API

- `GET /organizations`：当前用户可见的组织列表，v1 可选；
- `GET /organizations/{organization}`：组织详情，v1 建议；
- `GET /organizations/{organization}/tenants`：组织下的 Tenant 列表，v1 建议。

v1 不引入 OrganizationMembership，`GET /organizations` 只返回用户通过 Tenant Membership 可以关联到的组织，不返回仅因企业员工身份而关联的组织。Organization 的可见性不自动授予其下 Tenant 的访问权：`GET /organizations/{organization}/tenants` 只返回当前 Principal 有权访问的 Tenant——User 1 可见某 Organization，不代表能访问该组织下 User 1 未加入的 Tenant，避免 Organization 被误用成新的授权边界。暂无组织选择界面时，`GET /organizations` 可以后置。

### Tenant API

- `GET /tenants`：当前 Principal 可访问的 Tenant 列表，v1 必须；
- `GET /tenants/{tenant}`：Tenant 详情，v1 必须；
- `PUT /tenants/{tenant}`：修改 Tenant 信息，后续实现；
- `GET /tenants/{tenant}/members`：查看成员（返回 TenantUser 及其有效权限集合），v1 建议；
- `PUT /tenants/{tenant}/members`：整份维护成员列表（写 Membership 存储结构与有效权限集合），沿用现有设计，带版本并发控制。

`GET /tenants` 返回当前 Principal 可访问的 Tenant，不是平台上的全部 Tenant。响应携带 Organization 归属、所用模板与当前用户在该租户的有效权限集合（`role` 与 `permissions`），客户端可以按 Organization 分组展示：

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

`role` 仅作展示用途，客户端不得将 `role` 作为授权依据；管理界面的可见性依据当前用户的有效 `permissions` 判断，服务端始终执行最终授权校验。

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
- Membership 作为存储结构（内嵌有效权限集合），领域派生 TenantUser / TenantOwner / TenantMember；
- Permission 显性化：四项词表，Role 降级为预设授权模板；
- 区分 Tenant Role（owner / member）与 Platform Role；
- 建立 Tenant Context（认证与租户解析两阶段，请求级上下文）；
- 保留 `X-Qtcloud-Tenant`；
- 成员列表版本控制（ETag / If-Match）与整份替换原子性；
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
- 角色：租户角色收敛为 owner / member，领域派生 TenantUser / TenantOwner / TenantMember，Platform Role 独立于 Membership；
- 权限：Permission 显性化并绑定授权边界，Membership 内嵌有效权限集合，授权判断从角色语义改为权限检查；
- 词表：`read` / `write` / `manage_members` / `manage_tenant` 四项平台统一，`manage_tenant` 包含 `manage_members`，项目令牌共用词表、保留各自授权边界；
- `GET /tenants`：返回 Organization 归属信息与当前用户的有效权限集合；
- Tenant Context：明确为服务端统一的请求级授权上下文，认证与租户解析两阶段建立；
- Metadata：保持租户作为第一级目录，不增加 Organization 层级；
- 项目令牌：继续绑定 Tenant 与 Project。

当前 `tenants` JSON 将成员数组嵌入租户记录，v1 暂时保留这种物理存储，避免为 OSS 增加过多读写操作；代码层将 Tenant 与 Membership 建模为独立对象，需要按成员反向查询时再考虑独立 Membership 集合。Membership 是 TenantUser、TenantOwner、TenantMember 三个领域概念的唯一落盘形态，领域对象不单独存储。成员记录内嵌完整有效权限集合，存量缺 `permissions` 字段的按模板惰性回填。授权事实与归属事实都落在 Membership，不拆分独立的权限存储，也不引入独立的权限管理服务。

## 决策记录

- 为什么从 Role-based 转向 Permission-based：Role 语义承载不了细粒度授权，重新引入租户管理员是增加身份类别，显性 Permission 解决的是授权能力不足；Role 保留为预设授权模板，不参与运行时判断。
- 为什么 Role 彻底不参与运行时授权：若 Role 默认包参与判断（交集、约束或覆盖），Role 就不再是模板而成了第二套授权机制；授权公式只有一条 Authorization = Membership.permissions，配两条不变量（允许空权限集合、允许 owner 不持 `manage_tenant`），由租户级最低管理保障兜底。
- 为什么存储最终有效权限集合而不是运行时计算：Role 默认值加附加项的模型会让权限撤销、模板升级与显式授权互相冲突；快照保证已明确设置的权限不被模板默认值覆盖。
- 为什么最低管理保障落在 `manage_tenant`：它包含 `manage_members`，若只保障后者，最后一个能管理租户配置与生命周期的成员被移除后，Tenant 失去管理主体。
- 为什么成员维护用 ETag 乐观并发控制：整份替换在多管理员并发下会静默覆盖后提交方的修改；`If-Match` 必填（缺失 428）、版本不匹配 412，把冲突显式化，配合整份替换的原子性与按差异进行的权限校验，服务端在单次写入里完成全部校验。
- 为什么 `GET /tenants` 返回当前用户的 `permissions`：租户切换器与工作区首页需要即时判断当前用户的管理能力，不应为拿自己的权限而拉取全量成员列表；`role` 仅作展示模板名，客户端不得以 `role` 为授权依据。
- 为什么项目令牌与用户权限共用词表但边界不同：Permission 是动作定义，授权范围是另一件事；Tenant 是用户授权的归属边界，Project 是项目令牌的授权边界，统一词表不等于统一资源范围。
- 为什么不引入独立的 Permission 管理服务：Permission 是量潮云 Provider 的领域模型，显性化不需要新增基础设施；身份事实归身份云，授权事实归 Provider。
