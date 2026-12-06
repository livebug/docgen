# 变更记录

## 1.6.2 — 2026-12-06

### 离线开发包

- 新增 `docgen-<v>-dev-offline.tar.gz` / `.zip`：
  - 完整源码、web、testdata、docs、skills；
  - `build-offline.sh` / `build-offline.bat`；
  - `离线开发说明.md`；
  - 不需要网络、第三方 Go 库、Node/Python。
- `go.mod` 降到 **Go 1.20**，代码兼容 1.20+；
- 构建脚本设置 `GOPROXY=off`、`GOSUMDB=off`、`GOTOOLCHAIN=local`、`CGO_ENABLED=0`；
- `scripts/package_dev.py` 负责生成离线开发包；
- 平台发行包仍为二进制 + 使用说明。

## 1.6.1 — 2026-12-06

### 发行包简化

- 平台包只保留：二进制 + `使用说明.md`；
- 移除 `ai-bundle.zip` 与整套 docs/skills 副本；
- 文档、接口、AI 接入、Skill 继续内嵌在二进制；
- 新增根目录 `使用说明.md`；
- `docgen ai` / `--json` / `--skill` / `--guide` 保持可用；
- `scripts/package_release.py` 同步简化。

## 1.6.0 — 2026-12-06

### 发行

- `make release` 新增平台包：
  - `docgen-<v>-linux-x64.tar.gz`
  - `docgen-<v>-windows-x64.zip`
  - `docgen-<v>-ai-bundle.zip`
- 平台包内含二进制、README/AGENTS、`docs/`、`skills/`、`AI-START.md`；
- AI bundle 内含 AI 接入/接口/设计/测试说明 + skills；
- `SHA256SUMS.txt` 覆盖全部资产。

### CLI

- 新增 `docgen ai` / `--json` / `--skill` / `--guide`，无文档文件也能拿到 AI 接入步骤。

### 测试

- 新增 AI 命令测试，总计 34 个。

## 1.5.0 — 2026-12-06

### 新增

- 根包 `docs_embed.go`：文档、截图、Skills 编译进二进制；
- `internal/markdown`：受控 Markdown → HTML（标题/表格/代码/列表/链接/图片）；
- `internal/docs`：23 篇文档目录、Markdown、HTML、图片 data URI；
- Web Appbar「文档」层：左目录 + 右 Markdown，不跳外部链接；
- 文档内 `.md` 链接在层内切换，外部链接只提示；
- 「Markdown 源码」切换；
- API：`GET /api/docs`、`GET /api/docs/{id}`；
- 测试：Markdown/内嵌文档离线图片，总计 32 个。

### 验证

- 阻断非 localhost 请求后文档仍可浏览；
- 截图全部 data URI；
- 32 个 Go 单元测试通过。

## 1.4.0 — 2026-12-06

### 页面

- 侧栏模板搜索，匹配计数，全选仅作用于过滤结果；
- Appbar 增加「AI 接入」「接口」弹窗，命令可复制；
- 空状态增加上传/AI/接口快捷卡片；
- 侧栏显示版本号；
- 搜索使用原生 search 输入，可一键清空。

### 文档

- 重写并扩充 `docs/api.md`：接口一览、鉴权、值格式、错误码、curl/JS/Python 示例；
- 新增 `docs/ai-integration.md`：Agent 契约、工作流、Function Calling、Prompt 模板；
- 新增 `docs/web-ui.md`：单页工作台页面说明；
- 设计/单元测试/案例/API/AI/Web 文档均提供 PDF。

### Skills

- 新增 `skills/docgen/SKILL.md` 及 CLI/values/API 参考；
- 新增 `skills/README.md` 安装说明；
- 新增根目录 `AGENTS.md` 项目指令。

### 验证

- 搜索、AI/接口弹窗、复制、空状态快捷卡片 E2E；
- 单页切换模板 `NAVS=1`、hash 为空；
- 29 个 Go 单元测试通过。

## 1.3.0 — 2026-12-06

### 新增/调整

- **单页工作台**：左侧 332px 侧栏（模板/上传/多选/批量），右侧主区表单；
- 点击左侧模板只替换右侧内容，不再跳转模板页/表单页，也不使用 hash 路由；
- 勾选 2 个及以上模板时，右侧自动切换为合并填写；
- 侧栏支持拖拽上传、删除、全选、清空；
- 表单切换 Tab/布局时只刷新右侧主区，侧栏滚动位置保持；
- 移动端 <860px 侧栏折叠到顶部。

### 验证

- 浏览器 E2E：切换模板 `NAVS=1`、`location.hash` 为空；
- 单模板提交、批量合并、上传、删除、分组设置、长表单均在单页完成；
- Go 单元测试 29 个仍全部通过。

## 1.2.0 — 2026-12-05

### 新增

- **Tab 分组自定义**：改名、上/下移、把字段移动到其他分组；按模板存 localStorage
- **真实超链接**：富文本 `<a href>` → `w:hyperlink` + External 关系，PDF/Word 可点击
- **OpenAPI 3.1**：`GET /api/openapi.json`
- **鉴权/局域网**：`serve --host 0.0.0.0 --token secret`；Web 用 `?token=`
- 模态框关闭逻辑修复：点击内部按钮不再被 backdrop 拦截

### 已知限制

- 布局存当前浏览器 localStorage，不跨设备同步
- 单一 Bearer token，无用户体系
- 文本框、脚注、内容控件覆盖有限
- Windows 二进制未实机验证

## 1.1.0 — 2026-12-05

### 新增

- **表格字段**：`{columns, rows}` → 生成 Word 表格；表头、边框、列宽、换行
- **图片字段**：PNG/JPEG/GIF 写入 `word/media` + 关系 + `w:drawing`，支持宽高
- **Word 原生编号**：列表字段使用 `w:numPr`，不再输出 `• ` 文本前缀
- Web：表格行列编辑器、图片上传/预览
- JSON Schema：table/image 的对象结构与必填项
- 测试 fixture：`table.docx`
- 测试：表格、图片、原生编号

### 修复/改进

- OOXML 关系与 Content-Types 写入改为在 `Relationships/Types` 根节点内操作
- 图片关系 ID 与已有关系去重

### 已知限制

- 富文本链接仍为视觉样式，未写 `w:hyperlink`
- Tab 分组规则固定，暂不支持拖拽/改名/合并
- 无鉴权，仅监听 127.0.0.1
- Windows 二进制未实机验证

## 1.0.0 — 2026-12-05

clean-room 重写，全新 `main` 分支，不再沿用旧代码结构。

### 新增

- Go 单二进制：CLI + Web + HTTP API，内嵌原生 Web，无 Node/npm 构建
- TTY 规则：无参数 TTY 启动 Web，非 TTY 打印 help
- CLI：`lint` / `inspect` / `schema` / `render` / `serve` / `version`
- `schema` 输出 values JSON Schema；`--values -` 读 stdin；`--dry-run`
- 多模板合并、类型冲突检测、批量 zip
- JSON 持久化：`data/index.json` + `data/files/*.docx`，重启不丢
- 原生 JS Web：模板库、多选批量、Tab/长表单、富文本、下载
- 单文件 Linux/Windows 约 6.6 MB

### 验证

- Go 测试：解析/回填/富文本/合并/页眉页脚/持久化
- 浏览器 E2E：上传、多选、合并、填写、zip 下载
- LibreOffice 打开生成 docx，版式正确
- 无 Go/Bun/Node 环境运行单文件

### 已知限制

- 表格/图片字段只解析不渲染
- 列表用文本前缀 + 缩进，不是 Word 原生编号
- 链接为视觉样式，未写 `w:hyperlink`
- 无鉴权，仅监听 127.0.0.1
