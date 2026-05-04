# wiki +node-copy

> **前置条件：** 先阅读 [`../lark-shared/SKILL.md`](../../lark-shared/SKILL.md) 了解认证、全局参数和安全规则。

在飞书知识库中复制一个已有的 Wiki 节点。该 shortcut 封装了原生 `wiki.nodes.copy` API，支持自动从节点 token 推导所属知识空间，无需调用方单独查询 `space_id`。

## 命令

```bash
# 复制节点（自动解析所属知识空间，保留原标题）
lark-cli wiki +node-copy \
  --node-token <NODE_TOKEN>

# 复制节点到指定父节点下
lark-cli wiki +node-copy \
  --node-token <NODE_TOKEN> \
  --target-parent-token <TARGET_PARENT_TOKEN>

# 复制节点并指定新标题
lark-cli wiki +node-copy \
  --node-token <NODE_TOKEN> \
  --title "副本：项目计划"

# 显式指定知识空间（跳过自动推导）
lark-cli wiki +node-copy \
  --node-token <NODE_TOKEN> \
  --space-id <SPACE_ID> \
  --target-parent-token <TARGET_PARENT_TOKEN> \
  --title "副本：项目计划"

# 预览底层调用链（不会真正复制）
lark-cli wiki +node-copy \
  --node-token <NODE_TOKEN> \
  --dry-run
```

## 参数

| 参数 | 必填 | 说明 |
|------|------|------|
| `--node-token` | 是 | 要复制的 Wiki 节点 token |
| `--space-id` | 否 | 源节点所属知识空间 ID；未传时从 `--node-token` 自动解析 |
| `--target-parent-token` | 否 | 目标父节点 token；未传时副本放在与源节点相同的父节点下 |
| `--title` | 否 | 副本的标题；未传时使用源节点的原始标题 |

## 空间解析规则

- **传了 `--space-id`**：直接用该值，不发起额外查询，减少一次网络请求
- **未传 `--space-id`**：先调用 `GET /open-apis/wiki/v2/spaces/get_node?token=<NODE_TOKEN>` 获取源节点信息，读取其 `space_id`

## 行为说明

- **操作范围**：复制后的副本始终与源节点在同一知识空间内
- **目标位置**：`--target-parent-token` 未传时，副本放在与源节点相同的父节点下
- **标题**：`--title` 未传时，后端使用源节点的原始标题（含默认复制前缀，视后端逻辑而定）
- **请求体**：只有非空的可选字段才会写入请求体，空字段直接省略
- **dry-run 编排**：
  - 传了 `--space-id`：展示 1 步调用——`POST .../copy`
  - 未传 `--space-id`：展示 2 步调用——先 `GET get_node` 解析空间，再 `POST .../copy`

## 返回值

成功后返回 JSON 对象，常见字段：

- `resolved_space_id`：实际用于发起复制请求的知识空间 ID
- `space_id`：副本所在的知识空间 ID
- `node_token`：新副本的节点 token
- `obj_token`：新副本关联的对象 token
- `obj_type`：节点对应对象类型（如 `docx`、`sheet`）
- `node_type`：节点类型（通常为 `origin`）
- `title`：副本的标题
- `parent_node_token`：副本的父节点 token
- `has_child`：副本是否有子节点

### 典型返回示例

```json
{
  "resolved_space_id": "7629741305993170448",
  "space_id": "7629741305993170448",
  "node_token": "wikcXXXXXXXXXXXXXXXX",
  "obj_token": "doccnXXXXXXXXXXXXXXXX",
  "obj_type": "docx",
  "node_type": "origin",
  "title": "副本：项目计划",
  "parent_node_token": "wikcYYYYYYYYYYYYYYYY",
  "origin_node_token": "",
  "has_child": false
}
```

## dry-run 编排

### 省略 `--space-id` 时（2 步）

```
[1] GET /open-apis/wiki/v2/spaces/get_node?token=<node_token>  — 解析源节点知识空间
[2] POST /open-apis/wiki/v2/spaces/<resolved_space_id>/nodes/<node_token>/copy
```

### 显式传 `--space-id` 时（1 步）

```
[1] POST /open-apis/wiki/v2/spaces/<space_id>/nodes/<node_token>/copy
```

## 权限说明

当前 shortcut 声明的权限为 `wiki:node:copy`（写操作，发起复制请求）和 `wiki:node:read`（读操作，用于空间推导时的节点查询）。如果本地 token 缺失任一权限，CLI 会直接提示重新执行：

```bash
lark-cli auth login --scope "wiki:node:copy wiki:node:read"
```

> [!CAUTION]
> `wiki +node-copy` 是**写入操作**，执行前需确认用户意图和目标位置。

## 参考

- [lark-wiki](../SKILL.md) -- 知识库全部命令
- [lark-shared](../../lark-shared/SKILL.md) -- 认证和全局参数
