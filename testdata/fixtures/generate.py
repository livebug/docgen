"""生成 docgen 的测试 docx（仅开发期使用，需要 python-docx）。

用法：
    .venv/bin/python testdata/fixtures/generate.py
"""

import base64
import pathlib

from docx import Document
from docx.shared import Cm

HERE = pathlib.Path(__file__).parent

# 1x1 透明 PNG，用于图片占位符场景
PNG = base64.b64decode(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
)


def build_basic() -> None:
    doc = Document()
    doc.add_heading("立项申请", level=1)

    p = doc.add_paragraph("任务单号：")
    p.add_run("{{任务单号}}")
    p.add_run("        日期：{{日期：日期}}")

    # 故意把占位符拆成两个 run，模拟 Word 编辑后的常见形态
    p = doc.add_paragraph("创建人：")
    p.add_run("{{创")
    p.add_run("建人}}")

    doc.add_heading("背景", level=2)
    doc.add_paragraph("{{背景：富文本}}")

    doc.add_heading("摘要", level=2)
    doc.add_paragraph("{{摘要：段落}}")

    doc.save(HERE / "basic.docx")


def build_advanced() -> None:
    doc = Document()
    doc.add_heading("第{{章节号}}章 项目说明", level=1)
    doc.add_heading("{{小节标题：标题}}", level=2)

    doc.add_paragraph("任务单号：{{任务单号}}")
    doc.add_paragraph("重复出现：{{任务单号}}（同一字段的第二个锚点）")

    table = doc.add_table(rows=2, cols=3)
    table.style = "Table Grid"
    for i, text in enumerate(["名称", "数量", "备注"]):
        table.cell(0, i).text = text
    table.cell(1, 0).text = "服务器"
    table.cell(1, 1).text = "2"
    table.cell(1, 2).text = "{{备注：补充说明}}"

    doc.add_paragraph("{{条目：列表}}", style="List Bullet")

    png_path = HERE / "_pixel.png"
    png_path.write_bytes(PNG)
    try:
        doc.add_picture(str(png_path), width=Cm(2))
    finally:
        png_path.unlink()

    doc.add_paragraph("{{附件：图片}}")
    doc.add_paragraph("{{负责人：字符传}}")
    doc.add_paragraph("空占位符：{{}} 和 {{  }}")

    section = doc.sections[0]
    section.header.paragraphs[0].text = "文档编号：{{文档编号}}"
    section.footer.paragraphs[0].text = "第 {{页码}} 页"

    doc.save(HERE / "advanced.docx")


if __name__ == "__main__":
    build_basic()
    build_advanced()
    print("generated:", HERE / "basic.docx", HERE / "advanced.docx")
