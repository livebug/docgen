# values 参考

| 类型 | 值 |
|---|---|
| string | `"文本"` |
| heading | `"标题"` |
| paragraph | `"第一段\n第二段"` |
| richtext | `"<p>…</p>"` |
| number | `123.45` |
| date | `"2026-12-05"` |
| bool | `true` |
| list | `["A","B"]` |
| select | `"A"` |
| multiselect | `["A","B"]` |
| table | `{"columns":[…],"rows":[[…]]}` |
| image | `{"data":"data:image/png;base64,…","mime":"image/png"}` |

## 富文本

```html
<p>普通 <b>加粗</b> <i>斜体</i> <u>下划线</u></p>
<ul><li>条目一</li><li>条目二</li></ul>
<p><a href="https://example.com">链接</a></p>
```

## 表格

```json
{"columns":["项目","金额"],"rows":[["A","100"],["B","200"]]}
```

## 图片

```json
{"data":"data:image/png;base64,...","mime":"image/png","width":240,"height":135}
```

支持 PNG/JPEG/GIF；≤ 20 MB；宽高可省。

## 注意

- 普通表格单元格变量：原位替换；
- `{{明细：表格}}` 单独放在单元格：替换整张最近表格；
- 跨单元格占位符不支持。
