package docx

import (
	"strconv"
	"strings"

	"docgen/internal/ooxml"
)

func newW(local string) *ooxml.Node {
	return &ooxml.Node{Kind: ooxml.Element, Space: "w", Local: local}
}

func ensureChild(parent *ooxml.Node, local string) *ooxml.Node {
	if child := parent.FirstChild(local); child != nil {
		return child
	}
	child := newW(local)
	parent.Children = append(parent.Children, child)
	return child
}

func appendRunText(run *ooxml.Node, text string) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if i > 0 {
			run.Children = append(run.Children, newW("br"))
		}
		if line == "" {
			continue
		}
		t := newW("t")
		t.SetAttr("xml", "space", "preserve")
		t.Children = append(t.Children, &ooxml.Node{Kind: ooxml.Text, Data: line})
		run.Children = append(run.Children, t)
	}
}

func runProperties(style runStyle, base *ooxml.Node) *ooxml.Node {
	hasStyle := style.bold || style.italic || style.underline || style.strike || style.color != "" || style.size > 0
	if !hasStyle && base == nil {
		return nil
	}
	var rPr *ooxml.Node
	if base != nil {
		rPr = base.Clone()
	} else {
		rPr = newW("rPr")
	}
	if style.bold {
		if rPr.FirstChild("b") == nil {
			rPr.Children = append(rPr.Children, newW("b"))
		}
	}
	if style.italic {
		if rPr.FirstChild("i") == nil {
			rPr.Children = append(rPr.Children, newW("i"))
		}
	}
	if style.underline {
		u := ensureChild(rPr, "u")
		u.SetAttr("w", "val", "single")
	}
	if style.strike {
		if rPr.FirstChild("strike") == nil {
			rPr.Children = append(rPr.Children, newW("strike"))
		}
	}
	if style.color != "" {
		color := ensureChild(rPr, "color")
		color.SetAttr("w", "val", style.color)
	}
	if style.size > 0 {
		sz := ensureChild(rPr, "sz")
		sz.SetAttr("w", "val", strconv.Itoa(style.size))
	}
	return rPr
}

func runToNode(spec runSpec, baseRPr *ooxml.Node) *ooxml.Node {
	run := newW("r")
	if rPr := runProperties(spec.style, baseRPr); rPr != nil {
		run.Children = append(run.Children, rPr)
	}
	appendRunText(run, spec.text)
	return run
}

func runsToXML(runs []runSpec, baseRPr *ooxml.Node) []*ooxml.Node {
	out := make([]*ooxml.Node, 0, len(runs))
	for _, spec := range runs {
		if spec.text == "" {
			continue
		}
		out = append(out, runToNode(spec, baseRPr))
	}
	return out
}

// runsToXMLWithLinks 把带 link 的 run 包进 w:hyperlink。
// resolver 返回 (外部关系 rId, 内部 anchor)；两者都为空时退化为普通 run。
func runsToXMLWithLinks(runs []runSpec, baseRPr *ooxml.Node, resolver func(string) (string, string)) []*ooxml.Node {
	out := make([]*ooxml.Node, 0, len(runs))
	for _, spec := range runs {
		if spec.text == "" {
			continue
		}
		run := runToNode(spec, baseRPr)
		link := spec.style.link
		if link == "" || resolver == nil {
			out = append(out, run)
			continue
		}
		id, anchor := resolver(link)
		if id == "" && anchor == "" {
			out = append(out, run)
			continue
		}
		hyper := newW("hyperlink")
		if id != "" {
			hyper.SetAttr("r", "id", id)
		} else {
			hyper.SetAttr("w", "anchor", anchor)
		}
		hyper.Children = append(hyper.Children, run)
		out = append(out, hyper)
	}
	return out
}

func ensureIndent(pPr *ooxml.Node) *ooxml.Node {
	ind := pPr.FirstChild("ind")
	if ind == nil {
		ind = newW("ind")
		pPr.Children = append(pPr.Children, ind)
	}
	ind.SetAttr("w", "left", "720")
	ind.SetAttr("w", "hanging", "360")
	return ind
}

func blocksToXML(blocks []blockSpec, pPrTemplate *ooxml.Node, baseRPr *ooxml.Node, resolver func(string) (string, string)) []*ooxml.Node {
	out := make([]*ooxml.Node, 0, len(blocks))
	for _, block := range blocks {
		p := newW("p")
		var pPr *ooxml.Node
		if pPrTemplate != nil {
			pPr = pPrTemplate.Clone()
			p.Children = append(p.Children, pPr)
		}
		if block.kind == "li" {
			if pPr == nil {
				pPr = newW("pPr")
				p.Children = append([]*ooxml.Node{pPr}, p.Children...)
			}
			if block.numID > 0 {
				applyNumbering(pPr, block.numID)
			} else {
				ensureIndent(pPr)
				prefix := "• "
				if block.ordered {
					prefix = strconv.Itoa(block.index+1) + ". "
				}
				prefixRun := newW("r")
				appendRunText(prefixRun, prefix)
				p.Children = append(p.Children, prefixRun)
			}
		}
		if resolver != nil {
			p.Children = append(p.Children, runsToXMLWithLinks(block.runs, baseRPr, resolver)...)
		} else {
			p.Children = append(p.Children, runsToXML(block.runs, baseRPr)...)
		}
		out = append(out, p)
	}
	return out
}

func applyNumbering(pPr *ooxml.Node, numID int) {
	for i := len(pPr.Children) - 1; i >= 0; i-- {
		if pPr.Children[i].Kind == ooxml.Element && pPr.Children[i].Local == "numPr" {
			pPr.Children = append(pPr.Children[:i], pPr.Children[i+1:]...)
		}
	}
	numPr := newW("numPr")
	ilvl := newW("ilvl")
	ilvl.SetAttr("w", "val", "0")
	num := newW("numId")
	num.SetAttr("w", "val", strconv.Itoa(numID))
	numPr.Children = append(numPr.Children, ilvl, num)

	insert := 0
	for i, child := range pPr.Children {
		if child.Kind == ooxml.Element && child.Local == "pStyle" {
			insert = i + 1
			break
		}
	}
	pPr.Children = append(pPr.Children, nil)
	copy(pPr.Children[insert+1:], pPr.Children[insert:])
	pPr.Children[insert] = numPr
}
