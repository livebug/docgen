package docx

import (
	"fmt"
	"strconv"

	"docgen/internal/ooxml"
)

const (
	numberingRelType = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering"
	numberingContent = "application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"
)

func ensureBulletNumbering(pkg *ooxml.Package, part string) (int, error) {
	const name = "word/numbering.xml"
	var root *ooxml.Node
	if pkg.HasPart(name) {
		parsed, err := pkg.ParsePart(name)
		if err != nil {
			return 0, err
		}
		root = parsed.FirstChild("numbering")
		if root == nil {
			return 0, fmt.Errorf("numbering.xml 缺少 numbering 根节点")
		}
	} else {
		root = &ooxml.Node{Kind: ooxml.Element, Space: "w", Local: "numbering"}
		root.SetAttr("xmlns", "w", "http://schemas.openxmlformats.org/wordprocessingml/2006/main")
		if _, err := pkg.AddRelationship("word/document.xml", numberingRelType, "numbering.xml"); err != nil {
			return 0, err
		}
		if err := pkg.EnsureOverride("/word/numbering.xml", numberingContent); err != nil {
			return 0, err
		}
	}

	maxAbstract, maxNum := 0, 0
	for _, node := range root.ChildrenNamed("abstractNum") {
		if value, ok := node.Attr("abstractNumId"); ok {
			if n, err := strconv.Atoi(value); err == nil && n > maxAbstract {
				maxAbstract = n
			}
		}
	}
	for _, node := range root.ChildrenNamed("num") {
		if value, ok := node.Attr("numId"); ok {
			if n, err := strconv.Atoi(value); err == nil && n > maxNum {
				maxNum = n
			}
		}
	}
	abstractID := maxAbstract + 1
	numID := maxNum + 1

	abstract := newW("abstractNum")
	abstract.SetAttr("w", "abstractNumId", strconv.Itoa(abstractID))
	multi := newW("multiLevelType")
	multi.SetAttr("w", "val", "hybridMultilevel")
	abstract.Children = append(abstract.Children, multi)

	lvl := newW("lvl")
	lvl.SetAttr("w", "ilvl", "0")
	start := newW("start")
	start.SetAttr("w", "val", "1")
	format := newW("numFmt")
	format.SetAttr("w", "val", "bullet")
	text := newW("lvlText")
	text.SetAttr("w", "val", "•")
	jc := newW("lvlJc")
	jc.SetAttr("w", "val", "left")
	lvl.Children = append(lvl.Children, start, format, text, jc)

	lvlPPr := newW("pPr")
	ind := newW("ind")
	ind.SetAttr("w", "left", "720")
	ind.SetAttr("w", "hanging", "360")
	lvlPPr.Children = append(lvlPPr.Children, ind)
	lvl.Children = append(lvl.Children, lvlPPr)

	lvlRPr := newW("rPr")
	fonts := newW("rFonts")
	fonts.SetAttr("w", "ascii", "Symbol")
	fonts.SetAttr("w", "hAnsi", "Symbol")
	fonts.SetAttr("w", "hint", "default")
	lvlRPr.Children = append(lvlRPr.Children, fonts)
	lvl.Children = append(lvl.Children, lvlRPr)
	abstract.Children = append(abstract.Children, lvl)

	// abstractNum 必须排在所有 num 之前。
	insertAt := len(root.Children)
	for i, child := range root.Children {
		if child.Kind == ooxml.Element && child.Local == "num" {
			insertAt = i
			break
		}
	}
	root.Children = append(root.Children, nil)
	copy(root.Children[insertAt+1:], root.Children[insertAt:])
	root.Children[insertAt] = abstract

	num := newW("num")
	num.SetAttr("w", "numId", strconv.Itoa(numID))
	absRef := newW("abstractNumId")
	absRef.SetAttr("w", "val", strconv.Itoa(abstractID))
	num.Children = append(num.Children, absRef)
	root.Children = append(root.Children, num)

	data, err := root.Encode()
	if err != nil {
		return 0, err
	}
	pkg.SetPart(name, data)
	return numID, nil
}
