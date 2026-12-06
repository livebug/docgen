# 架构（v1.6）

> 相关：[需求](requirements.md) · [API](api.md) · [开发](development.md)

## 1. 总览

```text
docgen（单二进制）
├─ CLI            lint / inspect / schema / render / serve
├─ HTTP API       net/http
├─ Web UI         原生 HTML/CSS/JS（go:embed）
├─ 文档内核       docx / ooxml / placeholder / merge / schema
└─ 持久化         data/index.json + data/files/*.docx
```

三个入口共用同一个内核；Web 只是本地 API 的客户端。

## 2. 目录

```text
cmd/docgen/         入口：TTY 检测、serve、CLI 分发
internal/
  placeholder/      占位符语法、类型词表、拼写纠正
  ooxml/            docx zip、保留前缀的 XML DOM
  docx/             段落/run 扫描、HTML 解析、富文本、回填
  merge/            多模板字段合并与冲突
  schema/           values 的 JSON Schema
  store/            JSON 索引 + 文件持久化
  server/           HTTP API + 内嵌 Web
  cli/              命令实现
  format/           日期/数字/布尔格式化
web/                index.html / app.js / styles.css（无构建）
testdata/fixtures/  测试 docx
```

依赖：`cmd → cli/server → docx/merge/schema → ooxml/placeholder`；`store → docx`；Web 只走 `/api`。

## 3. 解析

```text
docx bytes
 └─ ooxml.Open：解 zip，校验 document.xml
    └─ 逐部件（正文/页眉/页脚/脚注/尾注）
       └─ XML DOM（保留 w:/r:/mc: 前缀）
          └─ 段落遍历（含表格）
             └─ 拼接 w:t/w:tab/w:br，记录字符区间
                └─ 正则提取 + 类型词表判定
                   └─ 按归一化 key 聚合字段
```

- **跨 run**：先拼段落文本，再映射回 `w:t` 区间；
- **类型消歧**：最后一个冒号右侧命中词表才算类型；
- **锚点**：部件、段落号、表格路径、最近标题、上下文；
- 文本框（`w:txbxContent`）暂不扫描。

## 4. 回填

```text
values → 归一化 key
 └─ 逐部件、逐段落重扫
    └─ 每次替换一个占位符，替换后重扫
       ├─ 块级富文本：整段换成多个 w:p（继承 pPr 与首个 run 的 rPr）
       ├─ 块级列表：生成 • / 序号 + 缩进
       └─ 行内值：重建 run 区间
             prefix run + value run(s) + suffix run
```

- 不重建整篇文档，只替换占位符；
- 克隆 `w:rPr` 保留字体/字号/加粗；
- 多行用 `<w:br/>`；
- 富文本受控子集：p、b/strong、i/em、u、s、span color、ul/ol/li、a（视觉）。

### 4.1 表格

- 值：`{columns:[...], rows:[[...]]}`；
- 块级占位符：插入 `<w:tbl>`；若占位符在表格单元格内，替换整个最近的表格；
- 继承原表格 `tblPr`（样式/边框），列宽按 9000 twips 均分；
- 表头行加 `w:tblHeader` + 浅色底纹 + 加粗；单元格文本支持换行。

### 4.2 图片

- 值：data URL / Base64 对象；PNG / JPEG / GIF；
- 解码 `image.DecodeConfig` 得到宽高，默认宽 240px 等比；
- 写入 `word/media/imageN.ext`，补 `[Content_Types].xml` 的 Default；
- 在对应部件的 `.rels` 增加 image 关系；
- 生成 `w:drawing/wp:inline`，EMU = px × 9525；
- 块级占位符替换为图片段落。

### 4.3 原生编号

- 列表字段块级替换时创建/复用一个 bullet `abstractNum + num`；
- 段落写 `w:numPr`，不再输出 `• ` 文本前缀；
- 新增 `numbering.xml` 时同时补关系与 Content-Type Override。

### 4.4 超链接

- HTML `<a href>` 在 run 上带 `link`；
- 外部 URL → `w:hyperlink r:id`，并在部件 `.rels` 写 `TargetMode="External"`；
- `#anchor` → `w:hyperlink w:anchor`；
- 仅允许 http/https/mailto/tel；同一 part+URL 复用关系。

## 5. 多模板合并

- 同名字段取第一个标签，合并锚点（带 templateId/templateName）；
- 类型规则：string 让位；paragraph↔richtext→richtext；heading 可与段落/富文本合并；
- 冲突进入 `conflicts`，CLI/API 422，Web 弹窗；
- 渲染时用合并后的类型表回填每个模板。

## 6. 持久化

```text
data/
  index.json         模板元数据 + 解析结果（fields/warnings）
  files/<id>.docx    原文件
```

- `store.Open` 加载索引，跳过文件缺失的条目；
- `Add`：写文件 → 更新索引（tmp + rename）；
- `Delete`：删文件 + 更新索引；
- 模板只在 Web/API 侧持久化；CLI 按路径读取，不使用存储。

## 7. 入口与 TTY

`cmd/docgen`：

```text
docgen                   TTY → serve(8787)；非 TTY → help
docgen serve [--port] [--host] [--token]   Web + API
docgen lint/schema/...                     CLI（stdout 只输出 JSON）
```

TTY 判定：`os.Stdout.Stat()` 的 `ModeCharDevice`。这样人双击/终端直接用会启动 Web，AI 子进程裸调不会挂起。

## 8. Web（单页工作台）

- 原生 HTML/CSS/JS，无框架、无构建、无 npm；
- `go:embed` 三个文件；
- 单页布局：左侧 332px 侧栏（模板/上传/搜索/多选/批量），右侧主区表单；
- 点击侧栏模板只替换右侧内容，不使用 hash 路由/页面跳转；
- 侧栏搜索、AI 接入/接口弹窗、空状态快捷卡片；
- 复制命令按钮，帮助文档链接；
- 勾选 2+ 模板 → 右侧自动切换为合并填写；
- 书签 Tab / 单页长表单 / 富文本 / 表格图片 / 分组设置都在同页；
- 分组：改名/排序/移动字段，存 localStorage；
- 所有操作走本地 `/api`，下载用 Blob；
- 文档层：Appbar「文档」打开全屏内嵌文档，左目录/右 Markdown，不跳外部链接；
- 文档与截图由根包 `docs_embed.go` 编译进二进制，图片转 data URI；
- token 前端从 `?token=` 读取并加 `Authorization` 头。

## 9. 构建

```bash
go build ./cmd/docgen                    # 当前平台
make release                             # Linux + Windows + SHA256
```

- 无 CGO、无外部 Go 依赖；
- 单文件 8.5–8.7 MB，内嵌 Web；
- 交叉编译 `GOOS/GOARCH` 即可。

## 9.1 OpenAPI 与鉴权

- `GET /api/openapi.json` 返回 OpenAPI 3.1（静态 map，无外部依赖）；
- `serve --host 0.0.0.0 --token secret` 支持局域网；
- `/api/health` 与 OpenAPI 开放，其余 `/api/*` 需要 Bearer token；
- 单一 token，无用户体系；Web 通过 `?token=` 写入 localStorage。

## 9.2 发行包

```text
make release
  ├─ 裸二进制
  ├─ docgen-<v>-linux-x64.tar.gz   binary + docs + skills + AI-START
  ├─ docgen-<v>-windows-x64.zip    binary + docs + skills + AI-START
  ├─ docgen-<v>-ai-bundle.zip      AI 接入/接口/设计/测试 + skills
  └─ SHA256SUMS.txt
```

- `scripts/package_release.py` 负责打包，Python 仅构建期使用；
- 文档与截图同时编译进二进制，发行包只是额外可读副本；
- `docgen ai` 从内嵌目录输出接入步骤/Skill/Guide。

## 10. 决策

| 决策 | 原因 |
|---|---|
| Go 单文件 + 原生 JS | 无 Node/Bun/Python，6.6 MB，启动快，适合内网/AI CLI |
| CLI-first，不做 MCP | Agent 直接跑 shell 最稳；少一层协议 |
| 无参数 TTY 判定 | 人双击即 Web，AI 裸调不挂起 |
| 自研 HTML 子集解析 | 只支持需要的标签，零外部依赖、离线可构建 |
| 只替换不重建 | 保留页眉页脚、编号、样式、表格边框 |
| JSON 索引 | 单机单用户足够；原子写、零依赖 |

## 11. 限制

- 分组布局存浏览器 localStorage，不跨设备同步；
- 文本框、脚注、内容控件覆盖有限；
- 鉴权为单一 Bearer token，无用户体系；
- Windows 二进制未实机验证。
