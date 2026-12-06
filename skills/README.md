# docgen Skills

给 AI Agent 用的 docgen 技能包。

```text
skills/
├── README.md
└── docgen/
    ├── SKILL.md
    ├── references/
    │   ├── cli.md
    │   ├── values.md
    │   └── api.md
    └── examples/
        └── values.json
```

## 安装

### Claude Code

```bash
mkdir -p .claude/skills
cp -r skills/docgen .claude/skills/docgen
```

### 通用 Agent

把 `skills/docgen/SKILL.md` 放入你的 skills 目录，并把 `references/` 一起带上。  
或在项目根目录使用 `AGENTS.md` 作为系统指令。

### DSH / Codex / 其他

支持 `SKILL.md` 的工具直接指向 `skills/docgen` 即可；不支持的工具把 `SKILL.md` 内容粘进系统提示。

## 发行包

Release 的 `docgen-<version>-ai-bundle.zip` 已包含 `skills/`、`AGENTS.md`、`AI-START.md`、AI 接入/接口/设计/测试说明。  
只拿到二进制时：

```bash
docgen ai --skill
```

## 能力

- lint / schema / render；
- 单模板、批量 zip、stdin、dry-run；
- 表格、图片、富文本；
- 错误码与退出码；
- HTTP 备用接口。

## 设计原则

- CLI-first，不依赖 MCP；
- 先发现字段，再构造 values；
- 先 dry-run，再正式渲染；
- 必须检查 `placeholdersLeft == 0`。
