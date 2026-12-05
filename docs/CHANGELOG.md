# 变更记录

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
