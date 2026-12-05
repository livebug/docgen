package docx

import (
	"fmt"

	"docgen/internal/ooxml"
)

type tableValue struct {
	Columns []string
	Rows    [][]string
	Header  bool
}

func toStrings(value any) []string {
	switch v := value.(type) {
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprint(item))
		}
		return out
	default:
		return nil
	}
}

func toRows(value any) [][]string {
	var out [][]string
	switch v := value.(type) {
	case [][]string:
		for _, row := range v {
			out = append(out, append([]string(nil), row...))
		}
	case []any:
		for _, item := range v {
			out = append(out, toStrings(item))
		}
	}
	return out
}

func parseTableValue(value any) (tableValue, error) {
	tv := tableValue{}
	switch v := value.(type) {
	case map[string]any:
		cols, hasCols := v["columns"]
		if !hasCols {
			cols, hasCols = v["headers"]
		}
		tv.Columns = toStrings(cols)
		tv.Header = hasCols && len(tv.Columns) > 0
		tv.Rows = toRows(v["rows"])
	case []any:
		tv.Rows = toRows(v)
	default:
		return tv, fmt.Errorf("表格值必须是对象 {columns, rows}")
	}

	if len(tv.Rows) == 0 && len(tv.Columns) == 0 {
		return tv, nil
	}
	cols := len(tv.Columns)
	for _, row := range tv.Rows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	if cols == 0 {
		return tv, nil
	}
	for len(tv.Columns) < cols {
		tv.Columns = append(tv.Columns, fmt.Sprintf("列 %d", len(tv.Columns)+1))
	}
	for i := range tv.Rows {
		for len(tv.Rows[i]) < cols {
			tv.Rows[i] = append(tv.Rows[i], "")
		}
	}
	return tv, nil
}

func newTableProperties(base *ooxml.Node) *ooxml.Node {
	if base != nil {
		if prop := base.FirstChild("tblPr"); prop != nil {
			prop = prop.Clone()
			setTableWidth(prop)
			return prop
		}
	}
	prop := newW("tblPr")
	style := newW("tblStyle")
	style.SetAttr("w", "val", "TableGrid")
	prop.Children = append(prop.Children, style)
	width := newW("tblW")
	prop.Children = append(prop.Children, width)
	borders := newW("tblBorders")
	for _, side := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		border := newW(side)
		border.SetAttr("w", "val", "single")
		border.SetAttr("w", "sz", "4")
		border.SetAttr("w", "space", "0")
		border.SetAttr("w", "color", "auto")
		borders.Children = append(borders.Children, border)
	}
	prop.Children = append(prop.Children, borders)
	setTableWidth(prop)
	return prop
}

func setTableWidth(prop *ooxml.Node) {
	width := prop.FirstChild("tblW")
	if width == nil {
		width = newW("tblW")
		prop.Children = append(prop.Children, width)
	}
	width.SetAttr("w", "type", "pct")
	width.SetAttr("w", "w", "5000")
}

func tableCell(text string, width int, header bool) *ooxml.Node {
	cell := newW("tc")
	prop := newW("tcPr")
	cellW := newW("tcW")
	cellW.SetAttr("w", "type", "dxa")
	cellW.SetAttr("w", "w", fmt.Sprint(width))
	prop.Children = append(prop.Children, cellW)
	if header {
		shade := newW("shd")
		shade.SetAttr("w", "val", "clear")
		shade.SetAttr("w", "color", "auto")
		shade.SetAttr("w", "fill", "EEF2FF")
		prop.Children = append(prop.Children, shade)
	}
	cell.Children = append(cell.Children, prop)

	p := newW("p")
	run := newW("r")
	if header {
		rPr := newW("rPr")
		rPr.Children = append(rPr.Children, newW("b"))
		run.Children = append(run.Children, rPr)
	}
	appendRunText(run, text)
	p.Children = append(p.Children, run)
	cell.Children = append(cell.Children, p)
	return cell
}

func tableToXML(tv tableValue, base *ooxml.Node) *ooxml.Node {
	cols := len(tv.Columns)
	if cols == 0 {
		cols = 1
	}
	totalWidth := 9000
	cellWidth := totalWidth / cols
	if cellWidth < 1 {
		cellWidth = 1
	}

	tbl := newW("tbl")
	tbl.Children = append(tbl.Children, newTableProperties(base))

	grid := newW("tblGrid")
	for i := 0; i < cols; i++ {
		col := newW("gridCol")
		col.SetAttr("w", "w", fmt.Sprint(cellWidth))
		grid.Children = append(grid.Children, col)
	}
	tbl.Children = append(tbl.Children, grid)

	if tv.Header {
		row := newW("tr")
		trPr := newW("trPr")
		trPr.Children = append(trPr.Children, newW("tblHeader"))
		row.Children = append(row.Children, trPr)
		for _, col := range tv.Columns {
			row.Children = append(row.Children, tableCell(col, cellWidth, true))
		}
		tbl.Children = append(tbl.Children, row)
	}

	for _, data := range tv.Rows {
		row := newW("tr")
		for i := 0; i < cols; i++ {
			cell := ""
			if i < len(data) {
				cell = data[i]
			}
			row.Children = append(row.Children, tableCell(cell, cellWidth, false))
		}
		tbl.Children = append(tbl.Children, row)
	}
	return tbl
}

// replaceTableBlock 把块级表格占位符替换为生成的表格。
// 若占位符位于表格单元格中，则替换整个最近的表格；否则替换当前段落。
func replaceTableBlock(info paraInfo, value any) bool {
	tv, err := parseTableValue(value)
	if err != nil {
		return false
	}
	target := info.Node
	parent := info.Parent
	base := (*ooxml.Node)(nil)
	if info.Table != nil && info.TableParent != nil {
		target = info.Table
		parent = info.TableParent
		base = info.Table
	}
	if parent == nil {
		return false
	}
	idx := indexOf(parent.Children, target)
	if idx < 0 {
		return false
	}
	if len(tv.Columns) == 0 && len(tv.Rows) == 0 {
		parent.Children = append(parent.Children[:idx], parent.Children[idx+1:]...)
		return true
	}
	tbl := tableToXML(tv, base)
	kept := make([]*ooxml.Node, 0, len(parent.Children)+1)
	kept = append(kept, parent.Children[:idx]...)
	kept = append(kept, tbl)
	kept = append(kept, parent.Children[idx+1:]...)
	parent.Children = kept
	return true
}
