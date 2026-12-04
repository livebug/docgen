# docgen

本地优先的 Word 模板填充工具：把 `.docx` 里的 `{{字段名}}` / `{{字段名：类型}}` 变成表单，填完无损回填并导出；同一内核提供 **Web / HTTP API / CLI** 三种入口。

> 当前进度：**M1 完成** —— 占位符解析器、docx 扫描、字段聚合、`lint / inspect / types` CLI、测试 fixture。
> 渲染、Web、REST 在后续里程碑，设计见 [docs/requirements.md](docs/requirements.md)。

## 为什么是 Go + 标准库

内网分发场景下，最省事的是**一个可执行文件**：目标机器不需要 Python、Node、pip、npm 或任何运行时库。

- `go build` 产出单文件，Windows/macOS/Linux 交叉编译；
- 运行时零第三方依赖（解析 docx 只用 `archive/zip` + `encoding/xml`）；
- 数据用 JSON 索引 + 文件目录，拷走即迁移；
- 前端计划用原生 HTML/CSS/JS 内嵌（`embed`），不引入 npm 构建链。

## 构建与测试

```bash
go build -o docgen ./cmd/docgen
go test ./...
```

## 用法

```bash
# 检查模板：字段、类型、警告
./docgen lint testdata/fixtures/basic.docx

# 机器可读输出；--strict 让警告也返回非零退出码
./docgen lint --json --strict testdata/fixtures/advanced.docx

# 查看每个字段的锚点（段落、表格坐标、所属章节、上下文）
./docgen inspect testdata/fixtures/advanced.docx
./docgen inspect --json testdata/fixtures/basic.docx

# 类型词表 / 版本
./docgen types --json
./docgen version --json
```

退出码：`0` 成功、`2` 参数错误、`3` lint 警告（`--strict`）、`4` 模板解析失败、`5` 文件读取失败。

## 占位符语法

```text
{{任务单号}}            → 字符串
{{日期：日期}}          → 日期（全角/半角冒号都行）
{{背景：富文本}}        → 富文本
{{备注：补充说明}}      → 字段名就是“备注：补充说明”（右侧不是已知类型）
```

- 无 `V_` 前缀，支持中文、空格、括号；
- 类型可省略，默认字符串；
- 同一文档内同名占位符合并为一个字段、多处锚点；
- Word 把占位符拆成多个 run 也能识别；
- 拼写纠错：`{{负责人：字符传}}` → 自动按“字符串”处理并给出警告。

## 测试文档

`testdata/fixtures/` 下已提交两份 docx：

| 文件 | 内容 |
|---|---|
| `basic.docx` | 需求里的 5 个字段 + 拆分 run |
| `advanced.docx` | 表格、列表、图片、标题、页眉页脚、重复字段、拼写错误、空占位符 |

重新生成（仅开发期，需要 python-docx）：

```bash
python3 -m venv .venv
./.venv/bin/pip install python-docx
./.venv/bin/python testdata/fixtures/generate.py
```

## 目录

```text
cmd/docgen/            单入口（后续加 serve / render 子命令）
internal/placeholder/  语法、类型词表、拼写纠正
internal/ooxml/        ZIP + 保留命名空间前缀的 XML DOM
internal/docx/         段落/表格/页眉页脚扫描、字段聚合
internal/cli/          lint / inspect / types / version
testdata/fixtures/     真实 docx 测试样例
docs/requirements.md   需求与设计
```
