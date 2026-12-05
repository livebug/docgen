# 变更记录

## 0.2.1 — 2026-12-05

### 新增

- 离线单文件发行：Bun 运行时 + Web + API 打进一个可执行文件
- `scripts/build-web.ts`：Vite 产物内联为单 HTML，写入 `src/generated/web-assets.ts`
- `scripts/build-release.ts`：Linux / Windows 交叉编译 + SHA256SUMS
- API 在 8787 直接托管内嵌 UI；单端口即可使用
- 版本号集中到 `src/version.ts`

### 验证

- 在无 Bun/Node 的 `env -i` 环境启动 Linux 单文件，完成 UI 访问、上传、渲染、下载
- Windows 二进制交叉编译通过（未在 Windows 实机启动）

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
