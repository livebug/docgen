# 开发指南

## 环境

- **Bun ≥ 1.4**（运行、测试、打包）
- 浏览器：Chrome / Edge 最新两个大版本
- 可选：LibreOffice（人工检查生成的 docx 版式）
- **不需要 Python / venv**：测试 docx 已提交在 `testdata/fixtures/`，仓库里没有 Python 代码

## 安装与启动

```bash
bun install

# 终端 1：API（127.0.0.1:8787）
bun run dev:api

# 终端 2：Web（127.0.0.1:5173，Vite 代理 /api 到 8787）
bun run dev:web
```

打开 <http://127.0.0.1:5173>。

## 常用脚本

| 命令 | 作用 |
|---|---|
| `bun run dev:api` | 启动 REST API |
| `bun run dev:web` | 启动 Vite 开发服务器 |
| `bun run build:web` | 构建 Web 静态资源到 `web/dist` |
| `bun test` | 运行 29 个单测 |
| `bun run typecheck` | `tsc --noEmit` |
| `bun run cli -- lint <file>` | CLI 检查模板 |
| `bun run cli -- render --template <docx> --values <json> --out <docx>` | CLI 渲染 |

> `bun run cli --` 后面的参数会透传给 CLI。

## 目录约定

```text
src/core/        纯 TS 领域逻辑，禁止 import React/Web/CLI
src/server.ts    HTTP 层，只做参数校验与编排
src/cli.ts       CLI 层，复用 core
web/src/         React；lib/ 放 API 与类型，components/ 放组件
test/            Bun 测试；fixture 路径相对仓库根
docs/            需求、架构、API、开发文档
```

新增字段类型时，按 `docs/architecture.md` 的“扩展指南”改 5 个位置，并补测试。

## 测试

```bash
bun test
bun run typecheck
bun run build:web
```

当前覆盖：

- 占位符语法、类型判定、拼写纠正、空占位符
- 跨 run、表格路径、页眉页脚、章节归属
- 回填：字符串/日期/段落/富文本（粗斜下划线、颜色、列表）
- 多模板 schema 合并：去重、类型提升、冲突检测

### 人工验证生成的 docx

```bash
soffice --headless --convert-to pdf --outdir /tmp/check /tmp/filled.docx
pdftotext /tmp/check/filled.pdf - | head -40
```

重点看：值是否落在正确位置、原字体/标题/表格/页眉是否保留、富文本的加粗/列表是否还在、Word 打开是否报“内容有问题”。

## 发布（规划）

当前是开发服务器。目标发行方式：

```bash
bun run build:web
bun build --compile src/server.ts --outfile dist/docgen
```

- 单文件内嵌 `web/dist` 与依赖，目标机零运行时安装；
- Linux/Windows 交叉编译已实测可行（体积约 105–111 MB）；
- 生产模式还需要：静态资源托管、持久化、鉴权、日志。

## 常见问题

**端口被占用**：`PORT=8788 bun run dev:api`，同时改 `vite.config.ts` 的 proxy。

**刷新后模板没了**：API 是内存存储，重启进程即清空；重新上传即可。持久化见 M8。

**Web 报“无法连接本地 API”**：确认 8787 已启动；Vite 的 `/api` 代理指向 8787。

**Linux 解压 zip 文件名乱码**：ZIP 已设置 UTF-8 标志位（`0x800`），Windows/7-Zip/Python 正常；旧版 Info-ZIP 可能按本地编码显示，内容不受影响。

**富文本粘贴后样式丢失**：只支持受控子集（段落、粗/斜/下划线/删除线、颜色、列表、链接视觉）。表格/图片会忽略，后续在 M6 补。
