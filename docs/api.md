# docgen HTTP API

> PDF 版：[`api.pdf`](api.pdf)

- 版本：v1.4.0
- Base URL：`http://127.0.0.1:8787/api`
- 内容类型：除文件下载外均为 `application/json; charset=utf-8`
- OpenAPI：`GET /api/openapi.json`（OpenAPI 3.1）

---

## 1. 通用约定

### 1.1 成功 / 失败

成功：

```json
{ "ok": true }
```

失败：

```json
{
  "ok": false,
  "code": "VALIDATION_ERROR",
  "message": "字段校验未通过",
  "details": [
    { "field": "任务单号", "pointer": "/values/任务单号", "message": "不能为空" }
  ]
}
```

### 1.2 鉴权

默认不鉴权，仅监听 `127.0.0.1`。

启动时设置 token：

```bash
docgen serve --host 0.0.0.0 --token secret
```

除以下接口外，都需要：

```http
Authorization: Bearer secret
```

- `GET /api/health`
- `GET /api/openapi.json`

Web 打开：

```text
http://<host>:8787/?token=secret
```

### 1.3 CORS

允许：

```text
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET,POST,DELETE,OPTIONS
Access-Control-Allow-Headers: Content-Type, Authorization
```

---

## 2. 接口一览

| 方法 | 路径 | 作用 | 鉴权 |
|---|---|---|---|
| GET | `/api/health` | 健康检查、版本、模板数 | 否 |
| GET | `/api/templates` | 模板列表 | 是* |
| POST | `/api/templates` | 上传 1–20 个 `.docx` | 是* |
| GET | `/api/templates/{id}` | 模板详情 | 是* |
| DELETE | `/api/templates/{id}` | 删除模板 | 是* |
| POST | `/api/schemas/merge` | 合并多模板字段 | 是* |
| POST | `/api/renders` | 单模板 docx / 多模板 zip | 是* |
| GET | `/api/docs` | 内嵌文档目录 | 是* |
| GET | `/api/docs/{id}` | 文档 Markdown + HTML | 是* |
| GET | `/api/openapi.json` | OpenAPI 3.1 | 否 |

\* 未设置 `--token` 时不需要。

---

## 3. 健康检查

```http
GET /api/health
```

```json
{
  "ok": true,
  "service": "docgen",
  "version": "1.6.0",
  "templates": 3
}
```

---

## 4. 模板管理

### 4.1 上传

```http
POST /api/templates
Content-Type: multipart/form-data
```

- 字段名：`files`，可重复；
- 单文件 ≤ 20 MB；
- 一次 ≤ 20 个；
- 仅 `.docx`。

```bash
curl -X POST http://127.0.0.1:8787/api/templates \
  -F "files=@basic.docx" \
  -F "files=@table.docx"
```

`201 Created`：

```json
{
  "ok": true,
  "templates": [
    {
      "id": "b828cce1829494c4",
      "name": "basic.docx",
      "fieldCount": 5,
      "placeholders": 5,
      "fields": [
        {
          "key": "任务单号",
          "label": "任务单号",
          "type": "string",
          "typeName": "字符串",
          "control": "input",
          "required": true,
          "occurrences": [
            {
              "part": "word/document.xml",
              "paragraph": 1,
              "tablePath": null,
              "heading": "立项申请",
              "start": 15,
              "end": 31,
              "raw": "{{任务单号}}",
              "context": "任务单号：{{任务单号}}"
            }
          ]
        }
      ],
      "warnings": [],
      "createdAt": "2026-12-06T10:00:00Z"
    }
  ]
}
```

`tablePath` 为 `[表格序号, 行号, 格子号]`；正文为 `null`。

### 4.2 列表

```http
GET /api/templates
```

```json
{
  "ok": true,
  "templates": [
    { "id": "b828...", "name": "basic.docx", "fieldCount": 5, "placeholders": 5, "fields": [], "warnings": [], "createdAt": "..." }
  ]
}
```

按最近上传排序（新的在前）。

### 4.3 详情

```http
GET /api/templates/{id}
```

```json
{ "ok": true, "template": { "id": "...", "name": "...", "fields": [] } }
```

### 4.4 删除

```http
DELETE /api/templates/{id}
```

```json
{ "ok": true }
```

删除会同时删除 `data/files/<id>.docx` 并更新 `data/index.json`。

### 4.5 内嵌文档

```http
GET /api/docs
```

```json
{
  "ok": true,
  "docs": [
    { "id": "readme", "title": "docgen", "path": "README.md", "group": "概览" },
    { "id": "api", "title": "docgen HTTP API", "path": "docs/api.md", "group": "接口" }
  ]
}
```

```http
GET /api/docs/{id}
```

```json
{
  "ok": true,
  "doc": {
    "id": "api",
    "title": "docgen HTTP API",
    "path": "docs/api.md",
    "group": "接口",
    "markdown": "# docgen HTTP API...",
    "html": "<h1>docgen HTTP API</h1>..."
  }
}
```

- 文档和截图全部编译进二进制；
- HTML 内图片是 data URI，不请求外部网络；
- Web「文档」按钮直接渲染，不跳转链接；
- 目录包含 README、需求/架构/设计/测试/API/AI/Web、案例、发布记录、Skills。

---

## 5. 多模板合并

```http
POST /api/schemas/merge
Content-Type: application/json

{
  "templateIds": ["<id1>", "<id2>"]
}
```

```json
{
  "ok": true,
  "templates": [
    { "id": "<id1>", "name": "立项申请.docx" },
    { "id": "<id2>", "name": "立项申请-研发.docx" }
  ],
  "fields": [
    {
      "key": "任务单号",
      "label": "任务单号",
      "type": "string",
      "typeName": "字符串",
      "control": "input",
      "required": true,
      "templateIds": ["<id1>", "<id2>"],
      "occurrences": [
        {
          "part": "word/document.xml",
          "paragraph": 1,
          "raw": "{{任务单号}}",
          "templateId": "<id1>",
          "templateName": "立项申请.docx"
        }
      ]
    }
  ],
  "warnings": [],
  "conflicts": []
}
```

冲突示例：

```json
{
  "conflicts": [
    {
      "key": "金额",
      "label": "金额",
      "types": [
        { "templateId": "a", "templateName": "A.docx", "type": "number", "typeName": "数字" },
        { "templateId": "b", "templateName": "B.docx", "type": "image", "typeName": "图片" }
      ]
    }
  ]
}
```

存在 `conflicts` 时不能一起渲染，需拆开或统一类型。

---

## 6. 渲染

```http
POST /api/renders
Content-Type: application/json
```

### 6.1 单模板

```json
{
  "templateId": "<id>",
  "values": {
    "任务单号": "TASK-2026-001",
    "日期": "2026-12-05",
    "创建人": "张三",
    "背景": "<p>为提升效率，<b>启动</b>本工具。</p>",
    "摘要": "第一段。\n第二段。"
  }
}
```

响应：

- `200`
- `Content-Type: application/vnd.openxmlformats-officedocument.wordprocessingml.document`
- `Content-Disposition: attachment; filename*=UTF-8''...`
- 文件名：`<原名>_已填.docx`

### 6.2 多模板

```json
{
  "templateIds": ["<id1>", "<id2>"],
  "values": { "...": "..." }
}
```

响应：

- `200`
- `Content-Type: application/zip`
- 每份：`<原名>_已填.docx`
- 同名冲突自动加 `(2)`、`(3)`
- 任一模板失败，整批失败，不返回半成品

### 6.3 值格式

| 类型 | JSON |
|---|---|
| 字符串 | `"文本"` |
| 段落 | `"第一段\n第二段"` |
| 富文本 | `"<p>加粗 <b>B</b></p><ul><li>A</li></ul>"` |
| 数字 | `123.45` |
| 日期 | `"2026-12-05"` |
| 布尔 | `true` |
| 列表/多选 | `["A", "B"]` |
| 表格 | `{"columns":["项目","金额"],"rows":[["A","100"]]}` |
| 图片 | `{"data":"data:image/png;base64,...","mime":"image/png","width":240,"height":135}` |

富文本支持：段落、粗/斜/下划线/删除线、颜色、列表、`<a href>` 真实超链接。

图片：PNG/JPEG/GIF，≤ 20 MB；宽高可选，默认宽 240 px 等比。

### 6.4 校验错误

```json
{
  "ok": false,
  "code": "VALIDATION_ERROR",
  "message": "字段校验未通过",
  "details": [
    { "field": "任务单号", "pointer": "/values/任务单号", "message": "不能为空" }
  ]
}
```

---

## 7. OpenAPI

```http
GET /api/openapi.json
```

返回 OpenAPI 3.1，包含：

- 上传/列表/详情/删除；
- schema 合并；
- 渲染；
- 错误结构；
- `bearerAuth` 安全方案。

可直接导入 Postman / Apifox / Swagger UI / AI 工具。

---

## 8. 错误码

| HTTP | code | 场景 |
|---|---|---|
| 400 | `NO_FILE` | 没有上传文件 |
| 400 | `NO_TEMPLATE` / `BAD_REQUEST` | 缺少模板/参数 |
| 401 | `UNAUTHORIZED` | 缺少/错误 token |
| 404 | `TEMPLATE_NOT_FOUND` | id 不存在 |
| 413 | `FILE_TOO_LARGE` | 单文件 > 20 MB |
| 413 | `TOO_MANY_FILES` | 一次 > 20 个文件 |
| 413 | `TOO_MANY_TEMPLATES` | 一次 > 20 个模板 |
| 422 | `UNSUPPORTED_TYPE` | 非 `.docx` |
| 422 | `PARSE_ERROR` | 损坏/加密/非 docx |
| 422 | `SCHEMA_CONFLICT` | 多模板字段类型冲突 |
| 422 | `VALIDATION_ERROR` | 必填缺失 |
| 500 | `RENDER_ERROR` | 回填异常 |
| 500 | `ZIP_ERROR` | 打包异常 |
| 500 | `STORE_ERROR` | 持久化异常 |

---

## 9. 调用示例

### 9.1 curl

```bash
BASE=http://127.0.0.1:8787

# 上传
curl -s -X POST "$BASE/api/templates" -F "files=@basic.docx"

# 渲染
cat > request.json <<'JSON'
{
  "templateId": "<id>",
  "values": {
    "任务单号": "T-1",
    "日期": "2026-12-05",
    "创建人": "张三",
    "背景": "<p>背景</p>",
    "摘要": "摘要"
  }
}
JSON
curl -s -X POST "$BASE/api/renders" \
  -H 'Content-Type: application/json' \
  --data-binary @request.json \
  -o filled.docx
```

### 9.2 JavaScript

```js
const base = 'http://127.0.0.1:8787';

const form = new FormData();
form.append('files', fileInput.files[0]);
const uploaded = await fetch(`${base}/api/templates`, { method: 'POST', body: form }).then(r => r.json());

const res = await fetch(`${base}/api/renders`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    templateId: uploaded.templates[0].id,
    values: { 任务单号: 'T-1', 日期: '2026-12-05', 创建人: '张三', 背景: '<p>背景</p>', 摘要: '摘要' }
  })
});
const blob = await res.blob();
```

### 9.3 Python

```python
import requests

base = "http://127.0.0.1:8787"
with open("basic.docx", "rb") as f:
    uploaded = requests.post(f"{base}/api/templates", files={"files": f}).json()

res = requests.post(f"{base}/api/renders", json={
    "templateId": uploaded["templates"][0]["id"],
    "values": {
        "任务单号": "T-1",
        "日期": "2026-12-05",
        "创建人": "张三",
        "背景": "<p>背景</p>",
        "摘要": "摘要",
    },
})
open("filled.docx", "wb").write(res.content)
```

---

## 10. 限制

- 仅支持 `.docx`，不支持 `.doc` / `.docm`；
- 单文件 20 MB、20 个文件、20 个渲染模板；
- JSON 请求体约 32 MB；
- 模板存内存 + `data/`，无分页；
- 单 token，无用户/权限体系；
- 无 TLS，局域网使用请自行放在反向代理后。

---

## 11. 版本

当前 API 版本随产品 `v1.4.0`。  
变更记录见 [CHANGELOG.md](CHANGELOG.md)。
