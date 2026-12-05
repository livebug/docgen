# 变更记录

## 0.3.0 — 2026-12-05

### 重大变更

- 内核从 TypeScript/Bun 迁回 **Go**，保留 React/TS 前端
- CLI-first：无参数打印 help，`serve` 启动 Web/API；**取消 MCP**
- 单文件 Linux 6.8 MB / Windows 6.9 MB（原 Bun 版 105–111 MB）
- 服务内存约 16 MB（原 49–79 MB），CLI 约 11 MB（原 47–77 MB）

### 新增

- `docgen schema --template ...` 输出 values JSON Schema
- `render --values -` 从 stdin 读；`--dry-run` 只校验
- 多模板 `--template` 重复 + 批量 zip
- `serve --port`；`go:embed` 内嵌 Web
- Go 单元测试：解析/回填/富文本/合并/页眉页脚
- Makefile：`make build/test/release`

### 移除

- Bun 作为运行/分发依赖
- `bun build --compile` 单文件方案
- `docs/releases/v0.2.1.md`（未发布的 draft）
- TS 后端代码（保留在 `ts-mvp` 分支）

## 0.2.0 — 2026-12-05

### 新增

- 多模板勾选：同名字段合并、一次填写、批量 zip 下载
- `POST /api/schemas/merge`：schema 合并、类型提升、冲突检测
- `POST /api/renders` 支持 `templateIds`：多模板渲染并打包
- Web 批量栏、合并表单、冲突弹窗
- 合并单测（共 29 个用例）；多模板浏览器 E2E

### 改进

- 目录重构：`src/core`（领域）、`web/src/lib`、`web/src/components`
- 文档拆分：架构、API、开发指南
- 移除 Python venv 与 fixture 生成脚本；测试 docx 直接提交
- CI：Bun 安装、typecheck、test、build

## 0.1.0 — 2026-12-05

- TypeScript 全栈 MVP（Bun + React + Vite）
- docx 占位符解析、字段聚合、回填（字符串/段落/日期/数字/富文本）
- CLI：`lint` / `inspect` / `types` / `render`
- REST：上传模板、模板列表、渲染下载
- Web：上传、模板库、书签 Tab / 长表单、富文本编辑器
- 22 个单测 + 浏览器 E2E + LibreOffice 版式验证
