# docgen

本地优先的 Word 模板填充工具：把带 `{{字段名}}` / `{{字段名：类型}}` 占位符的 `.docx` 自动变成表单，填写后原地回填。

- **Web**：单页工作台，左侧模板/配置，右侧表单填写，全程不跳转。
- **CLI**：JSON 输入输出，适合 AI Agent / 脚本。
- **单文件**：Go 编译，内嵌 Web + API，目标机不需要任何运行时。

版本：**v1.6.2**（离线开发包 + 单文件发行）

![单页工作台](docs/screenshots/10-templates.png)

![左侧模板 + 右侧表单](docs/screenshots/11-form.png)

![表格填写](docs/screenshots/16-table.png)

![图片上传](docs/screenshots/17-image.png)

![自定义分组](docs/screenshots/18-layout.png)

![AI 接入弹窗](docs/screenshots/20-ai-help.png)

![离线文档](docs/screenshots/21-docs.png)

![生成的 Word（LibreOffice 验证）](docs/screenshots/13-render-result.png)

## 特性

- 占位符：中文、无前缀、类型可选、跨 run、表格内、页眉页脚、同名去重
- 类型：字符串 / 段落 / 富文本 / 数字 / 日期 / 单选 / 多选 / 布尔 / 列表 / 表格 / 图片 / 标题
- 回填：保持原字体、标题、页眉页脚；富文本支持粗/斜/下划线/颜色/链接
- 高级：**表格字段**（列/行数据生成 Word 表格）、**图片字段**（PNG/JPEG/GIF 嵌入）、**Word 原生项目编号**
- 布局：Tab 分组可改名、排序、移动字段，浏览器本地记忆
- 链接：富文本 `<a href>` 写真实 `w:hyperlink` 关系，PDF/Word 可点击
- 集成：`/api/openapi.json`、可选 Bearer token、`--host 0.0.0.0` 局域网访问
- 工作台：左侧模板/上传/多选，右侧直接切换表单；不再有模板页/表单页跳转
- 页面：模板搜索、AI 接入/接口弹窗、空状态快捷入口、复制命令
- 离线文档：Markdown/截图编译进二进制，Web 内直接浏览，不跳转外部链接
- AI 接入：`docgen ai` / `docgen ai --skill`；完整说明内嵌在二进制
- `docgen ai`：无需文档文件也能打印接入步骤/Skill
- 多模板：同名字段合并、类型冲突检测、一次填写、批量 zip
- 持久化：模板与解析结果存 JSON 索引 + 文件，重启不丢
- 单文件：Linux 8.5 MB / Windows 8.7 MB，无 Go / Node / Python 依赖

## 快速开始

```bash
make build
./dist/docgen            # TTY：启动 Web；非 TTY：打印 help
./dist/docgen serve      # 显式启动 Web + API
./dist/docgen serve --host 0.0.0.0 --token secret   # 局域网 + token
```

打开 <http://127.0.0.1:8787>；设置 token 后打开 `http://host:8787/?token=secret`。

- 双击 exe / 终端直接运行：自动启动 Web；
- AI / 脚本无终端调用：只打印 help，不会挂起；
- `serve` 永远启动服务，`help` 永远打印帮助。

数据默认存 `./data`，可用 `--data-dir` 或 `DOCGEN_DATA_DIR` 指定。

## CLI（AI 主入口）

```bash
# 字段与警告
docgen lint template.docx --json

# values 的 JSON Schema
docgen schema --template template.docx --json

# 渲染
docgen render --template template.docx \
              --values values.json --out filled.docx --json

# 批量
docgen render --template a.docx --template b.docx \
              --values values.json --out batch.zip --json

# stdin / 只校验
docgen render --template a.docx --values - --dry-run
```

约定：

- stdout 只输出 JSON；日志走 stderr
- 错误也是 JSON：`{ ok:false, code, message, details }`
- 退出码：`0` 成功、`2` 参数、`3` 校验/冲突、`4` 解析、`5` IO
- 只吃文件路径，不依赖模板库/数据库

## 离线开发包

Release 提供 `docgen-<version>-dev-offline.tar.gz` / `.zip`：

```bash
tar -xzf docgen-1.6.2-dev-offline.tar.gz
cd docgen-1.6.2-dev-offline
sh build-offline.sh
```

- 只需要 **Go 1.20+**；
- 不联网、不执行 `go get`、无第三方 Go 库；
- 脚本设置 `GOPROXY=off`、`GOSUMDB=off`、`GOTOOLCHAIN=local`、`CGO_ENABLED=0`；
- 自动 `go test ./...` 并构建 `dist/docgen`。

详见 [离线开发说明](离线开发说明.md)。

## Web（单页工作台）

```bash
docgen serve --port 8787
```

- 左侧：模板列表、上传、拖拽、多选、批量；
- 右侧：当前模板表单，切换模板只更新右侧，不跳转页面；
- 勾选 2 个及以上模板，右侧自动变成合并填写；
- 书签 Tab / 单页长表单、富文本、表格/图片编辑、分组设置都在同页完成；
- 模板与解析结果持久化，重启后仍在。

## HTTP API

```bash
curl -X POST http://127.0.0.1:8787/api/templates -F "files=@template.docx"
curl http://127.0.0.1:8787/api/templates
curl -X POST http://127.0.0.1:8787/api/schemas/merge \
  -H 'Content-Type: application/json' -d '{"templateIds":["<id1>","<id2>"]}'
curl -X POST http://127.0.0.1:8787/api/renders \
  -H 'Content-Type: application/json' \
  -d '{"templateIds":["<id1>","<id2>"],"values":{...}}' -o out.zip

curl http://127.0.0.1:8787/api/openapi.json   # OpenAPI 3.1
```

设置 token 后，API 请求加 `Authorization: Bearer <token>`。完整契约见 [docs/api.md](docs/api.md)。

## 构建与测试

```bash
go test ./...
go vet ./...
make release    # Linux/Windows 二进制 + 平台包 + 使用说明 + SHA256SUMS
```

产物：

```text
dist/docgen-1.6.2-linux-x64
dist/docgen-1.6.2-windows-x64.exe
dist/docgen-1.6.2-linux-x64.tar.gz
dist/docgen-1.6.2-windows-x64.zip
dist/docgen-1.6.2-dev-offline.tar.gz
dist/docgen-1.6.2-dev-offline.zip
dist/USAGE.zh-CN.md
dist/SHA256SUMS.txt
```

## 目录

```text
cmd/docgen/          入口：TTY 检测 / serve / CLI
internal/
  placeholder/       占位符语法、类型词表
  ooxml/             docx zip、XML DOM
  docx/              扫描、段落/run、富文本、回填
  merge/             多模板合并
  schema/            values JSON Schema
  store/             JSON 索引 + 文件持久化
  server/            HTTP API + 内嵌 Web
  cli/               命令
  format/            日期/数字格式化
web/                 原生 HTML/CSS/JS（go:embed，无构建）
testdata/fixtures/   测试 docx
docs/                需求、架构、API、开发、变更
```

## 发行包

`make release` 现在同时生成：

| 资产 | 内容 |
|---|---|
| `docgen-1.6.2-linux-x64` | 裸二进制 |
| `docgen-1.6.2-windows-x64.exe` | 裸二进制 |
| `docgen-1.6.2-linux-x64.tar.gz` | 二进制 + `使用说明.md` |
| `docgen-1.6.2-windows-x64.zip` | 二进制 + `使用说明.md` |
| `USAGE.zh-CN.md` | 单独的使用说明 |
| `docgen-1.6.2-dev-offline.tar.gz` / `.zip` | 源码离线开发包，只需 Go 1.20+ |
| `SHA256SUMS.txt` | 全部资产校验 |

完整文档、接口、AI 接入和 Skill 已编译进二进制：

- Web 右上角「文档」直接浏览；
- `docgen ai` / `docgen ai --skill` 读取内嵌说明。

发行包不再重复携带整套 docs/skills。

## AI 接入 / Skills

```bash
docgen ai                 # 打印接入步骤
docgen ai --json          # 给 Agent 的 JSON
docgen ai --skill         # 直接输出 SKILL.md
docgen lint template.docx --json
docgen schema --template template.docx
docgen render --template template.docx --values values.json --out filled.docx --json
```

- 完整说明：[docs/ai-integration.md](docs/ai-integration.md)
- 技能包：[skills/docgen/SKILL.md](skills/docgen/SKILL.md)
- 项目指令：[AGENTS.md](AGENTS.md)
- 安装到 Claude Code：

```bash
mkdir -p .claude/skills
cp -r skills/docgen .claude/skills/docgen
```

## 文档

- [使用说明](使用说明.md)
- [离线开发说明](离线开发说明.md)
- [需求](docs/requirements.md)
- [架构](docs/architecture.md)
- [开发设计说明书](docs/design-spec.md) · [PDF](docs/design-spec.pdf)
- [开发单元测试说明书](docs/unit-test-spec.md) · [PDF](docs/unit-test-spec.pdf)
- [具体案例：表格内变量替换](docs/cases/table-vars-case.md) · [PDF](docs/cases/table-vars-case.pdf)
- [API 接口说明](docs/api.md) · [PDF](docs/api.pdf)
- [AI 接入说明](docs/ai-integration.md) · [PDF](docs/ai-integration.pdf)
- [Web 页面说明](docs/web-ui.md) · [PDF](docs/web-ui.pdf)
- [AI Skills](skills/README.md) · [SKILL.md](skills/docgen/SKILL.md)
- [开发](docs/development.md)
- [变更](docs/CHANGELOG.md)

## 表格 / 图片值

表格字段：

```json
{ "columns": ["项目", "金额"], "rows": [["A", "100"], ["B", "200"]] }
```

图片字段：

```json
{ "data": "data:image/png;base64,...", "mime": "image/png", "width": 240, "height": 135 }
```

Web 端表格可直接编辑行列，图片可直接上传；CLI/API 传上述对象。

## 限制

- 文本框、脚注、内容控件覆盖有限
- 自定义分组保存在当前浏览器 localStorage，不跨设备同步
- 鉴权为单一 Bearer token，无用户体系
- Windows 二进制已交叉编译，未在 Windows 实机验证
