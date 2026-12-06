# docgen CLI 参考

```text
docgen                            TTY -> Web；非 TTY -> help
docgen serve [--port] [--host] [--token]
docgen lint <files> [--json] [--strict]
docgen inspect <file>
docgen schema --template <file>
docgen render --template <file> [--template <file>...] \
               --values <values.json|-> --out <docx|zip> [--json] [--dry-run]
docgen version [--json]
docgen help
```

## lint

```bash
docgen lint template.docx --json
docgen lint --json a.docx b.docx
```

返回 `files[].result.fields`、`warnings`、`placeholders`。

## schema

```bash
docgen schema --template template.docx
```

输出 JSON Schema（draft 2020-12）。

## render

```bash
docgen render --template template.docx --values values.json --out filled.docx --json
docgen render --template a.docx --template b.docx --values values.json --out batch.zip --json
docgen render --template a.docx --values - --out a.docx --json
docgen render --template a.docx --values values.json --dry-run --json
```

成功：

```json
{ "ok": true, "out": "filled.docx", "bytes": 41542, "templates": 1, "placeholdersLeft": 0 }
```

## 退出码

0 成功 / 2 参数 / 3 校验 / 4 解析 / 5 IO。

## 注意

- flags 放在文件名前后都可以（lint 已适配）；
- stdout JSON，stderr 日志；
- 不交互、不自动开浏览器。
