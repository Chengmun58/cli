# drive +shared-link-content

> **前置条件：** 先阅读 [`../lark-shared/SKILL.md`](../../lark-shared/SKILL.md) 了解认证、全局参数和安全规则。

从任意飞书/Lark 资源 URL 中读取内容或元数据。自动根据 URL 路径判断资源类型并调用对应 API：

| URL 路径前缀 | 资源类型 | 返回内容 |
|---|---|---|
| `/docx/` | 新版云文档 | Markdown 正文 |
| `/doc/` | 旧版云文档 | Markdown 正文 |
| `/wiki/` | 知识库节点 | 若底层为 doc/docx 返回正文；否则返回节点元数据 |
| `/sheets/` | 电子表格 | 电子表格元数据 |
| `/base/` | 多维表格 | 多维表格元数据 |
| `/file/` | 文件 | 文件元数据 |
| `/slides/` | 幻灯片 | 文件元数据 |
| `/mindnote/` | 思维导图 | 文件元数据 |
| `/drive/folder/` | 文件夹 | 文件元数据 |

## 命令

```bash
# 读取云文档内容（Markdown）
lark-cli drive +shared-link-content \
  --url "https://example.feishu.cn/docx/doxcnABCDEF"

# 读取知识库页面内容
lark-cli drive +shared-link-content \
  --url "https://example.feishu.cn/wiki/wikcnXYZ123"

# 读取电子表格元数据
lark-cli drive +shared-link-content \
  --url "https://example.feishu.cn/sheets/shtcnABCDEF?sheet=main"

# 读取多维表格元数据
lark-cli drive +shared-link-content \
  --url "https://example.feishu.cn/base/bscnABCDEF"

# 读取文件元数据
lark-cli drive +shared-link-content \
  --url "https://example.feishu.cn/file/boxcnABCDEF"
```

## 参数说明

| 参数 | 必填 | 说明 |
|---|---|---|
| `--url` | 是 | 完整的飞书/Lark 资源 URL，不支持裸 token |
| `--format` | 否 | 输出格式：`json`（默认）/ `pretty` / `table` / `ndjson` / `csv` |

## 使用场景

该命令适合以下场景：

1. **收到别人分享的文档链接**，希望直接读取内容（无需手动提取 token 再调用 `docs +fetch`）。
2. **AI Agent 工作流** 中动态处理不同类型的资源 URL，无需提前判断资源类型。
3. **快速预览** 文档、表格或文件的内容，再决定后续操作。

## 注意事项

- `--url` 必须是完整 URL（含 `https://`），不支持裸 token 或路径片段。
- wiki 链接若底层不是 docx/doc 类型（如表格、多维表格），将返回节点元数据而非文档正文；可根据 `obj_type` 和 `obj_token` 切换到对应技能继续操作。
- 所需权限随资源类型自动选择，通常需要 `docx:document:readonly`（文档）或 `drive:drive.metadata:readonly`（文件/元数据）和 `wiki:wiki:readonly`（知识库）。

## 参考

- [lark-drive](../SKILL.md) — 云空间全部命令
- [lark-doc](../../lark-doc/SKILL.md) — 文档内容读取与编辑
- [lark-shared](../../lark-shared/SKILL.md) — 认证和全局参数
