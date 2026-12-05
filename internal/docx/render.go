package docx

import (
	"fmt"
	"strings"

	"docgen/internal/format"
	"docgen/internal/ooxml"
	"docgen/internal/placeholder"
)

type RenderOptions struct {
	Types  map[string]placeholder.Type
	Format format.Options
}

type renderContext struct {
	pkg         *ooxml.Package
	nextID      int
	bulletNumID int
	links       map[string]string
}

func linkAllowed(url string) bool {
	lower := strings.ToLower(strings.TrimSpace(url))
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func (c *renderContext) linkResolver(part, url string) (string, string) {
	url = strings.TrimSpace(url)
	if url == "" {
		return "", ""
	}
	if strings.HasPrefix(url, "#") {
		return "", strings.TrimPrefix(url, "#")
	}
	if !linkAllowed(url) {
		return "", ""
	}
	key := part + "\x00" + url
	if id, ok := c.links[key]; ok {
		return id, ""
	}
	id, err := c.pkg.AddHyperlinkRelationship(part, url)
	if err != nil {
		return "", ""
	}
	c.links[key] = id
	return id, ""
}

func (c *renderContext) nextDrawingID() int {
	id := c.nextID
	c.nextID++
	return id
}

func valueString(value any) string {
	if value == nil {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}
	return fmt.Sprint(value)
}

func normalizeValueMap(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[placeholder.NormalizeKey(key)] = value
	}
	return out
}

func normalizeTypeMap(types map[string]placeholder.Type) map[string]placeholder.Type {
	out := make(map[string]placeholder.Type, len(types))
	for key, value := range types {
		out[placeholder.NormalizeKey(key)] = value
	}
	return out
}

func indexOf(nodes []*ooxml.Node, target *ooxml.Node) int {
	for i, node := range nodes {
		if node == target {
			return i
		}
	}
	return -1
}

func setTextNode(node *ooxml.Node, text string) {
	node.Children = nil
	if text == "" {
		return
	}
	node.Children = append(node.Children, &ooxml.Node{Kind: ooxml.Text, Data: text})
	if strings.HasPrefix(text, " ") || strings.HasSuffix(text, " ") {
		node.SetAttr("xml", "space", "preserve")
	}
}

func newRunLike(base *ooxml.Node, text string) *ooxml.Node {
	run := newW("r")
	if rPr := base.FirstChild("rPr"); rPr != nil {
		run.Children = append(run.Children, rPr.Clone())
	}
	appendRunText(run, text)
	return run
}

func firstRunRPr(paragraph *ooxml.Node) *ooxml.Node {
	var find func(node *ooxml.Node) *ooxml.Node
	find = func(node *ooxml.Node) *ooxml.Node {
		for _, child := range node.Children {
			if child.Kind != ooxml.Element {
				continue
			}
			if child.Local == "r" {
				return child
			}
			if child.Local == "p" || child.Local == "txbxContent" {
				continue
			}
			if run := find(child); run != nil {
				return run
			}
		}
		return nil
	}
	run := find(paragraph)
	if run == nil {
		return nil
	}
	return run.FirstChild("rPr")
}

func listJoin(value any) string {
	switch v := value.(type) {
	case []string:
		return strings.Join(v, "、")
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, "、")
	case nil:
		return ""
	default:
		return fmt.Sprint(value)
	}
}

func replacePlain(segments []textSeg, match placeholder.Match, replacement string) {
	for i := len(segments) - 1; i >= 0; i-- {
		seg := segments[i]
		data := seg.node.TextContent()
		from := match.Start - seg.start
		if from < 0 {
			from = 0
		}
		to := match.End - seg.start
		if to > len(data) {
			to = len(data)
		}
		if from > len(data) || to < from {
			continue
		}
		setTextNode(seg.node, data[:from]+data[to:])
	}
	first := segments[0]
	data := first.node.TextContent()
	local := match.Start - first.start
	if local < 0 {
		local = 0
	}
	if local > len(data) {
		local = len(data)
	}
	setTextNode(first.node, data[:local]+replacement+data[local:])
}

func replaceInline(ctx *renderContext, part string, paragraph *ooxml.Node, segments []textSeg, match placeholder.Match, typ placeholder.Type, value any, options RenderOptions) {
	overlap := make([]textSeg, 0, 4)
	for _, seg := range segments {
		if seg.end > match.Start && seg.start < match.End {
			overlap = append(overlap, seg)
		}
	}
	if len(overlap) == 0 {
		return
	}
	first := overlap[0]
	last := overlap[len(overlap)-1]

	fallback := func() {
		replacement := listJoin(value)
		switch typ {
		case placeholder.TypeRichText:
			parts := htmlToInlineRuns(valueString(value))
			var b strings.Builder
			for _, run := range parts {
				b.WriteString(run.text)
			}
			replacement = strings.ReplaceAll(b.String(), "\n", " ")
		case placeholder.TypeTable:
			replacement = "[表格]"
		case placeholder.TypeImage:
			replacement = "[图片]"
		case placeholder.TypeList:
			// 行内列表用顿号连接。
		default:
			replacement = format.Value(typ, value, options.Format)
		}
		replacePlain(overlap, match, replacement)
	}

	if first.run == nil || last.run == nil || first.parent == nil || first.parent != last.parent {
		fallback()
		return
	}

	firstIdx := indexOf(first.parent.Children, first.run)
	lastIdx := indexOf(last.parent.Children, last.run)
	if firstIdx < 0 || lastIdx < firstIdx {
		fallback()
		return
	}

	firstText := first.node.TextContent()
	lastText := last.node.TextContent()
	startLocal := match.Start - first.start
	endLocal := match.End - last.start
	if startLocal < 0 || startLocal > len(firstText) || endLocal < 0 || endLocal > len(lastText) {
		fallback()
		return
	}
	prefix := firstText[:startLocal]
	suffix := lastText[endLocal:]

	baseRPr := first.run.FirstChild("rPr")
	replacement := make([]*ooxml.Node, 0, 4)
	if prefix != "" {
		replacement = append(replacement, newRunLike(first.run, prefix))
	}
	switch {
	case typ == placeholder.TypeRichText:
		resolver := func(link string) (string, string) { return ctx.linkResolver(part, link) }
		replacement = append(replacement, runsToXMLWithLinks(htmlToInlineRuns(valueString(value)), baseRPr, resolver)...)
	case typ == placeholder.TypeList:
		text := listJoin(value)
		if text != "" {
			replacement = append(replacement, runsToXML([]runSpec{{text: text}}, baseRPr)...)
		}
	case typ == placeholder.TypeTable:
		replacement = append(replacement, runsToXML([]runSpec{{text: "[表格]"}}, baseRPr)...)
	case typ == placeholder.TypeImage:
		replacement = append(replacement, runsToXML([]runSpec{{text: "[图片]"}}, baseRPr)...)
	default:
		text := format.Value(typ, value, options.Format)
		if text != "" {
			replacement = append(replacement, runsToXML([]runSpec{{text: text}}, baseRPr)...)
		}
	}
	if suffix != "" {
		replacement = append(replacement, newRunLike(last.run, suffix))
	}

	parent := first.parent
	kept := make([]*ooxml.Node, 0, len(parent.Children)+len(replacement))
	for i, child := range parent.Children {
		if i == firstIdx {
			kept = append(kept, replacement...)
		}
		if i >= firstIdx && i <= lastIdx && child.Kind == ooxml.Element && child.Local == "r" {
			continue
		}
		kept = append(kept, child)
	}
	parent.Children = kept
}

func replaceRichBlock(ctx *renderContext, part string, info paraInfo, value any) bool {
	parent := info.Parent
	if parent == nil {
		return false
	}
	blocks := htmlToBlocks(valueString(value))
	if len(blocks) == 0 {
		if idx := indexOf(parent.Children, info.Node); idx >= 0 {
			parent.Children = append(parent.Children[:idx], parent.Children[idx+1:]...)
			return true
		}
		return false
	}
	pPr := info.Node.FirstChild("pPr")
	baseRPr := firstRunRPr(info.Node)
	resolver := func(link string) (string, string) { return ctx.linkResolver(part, link) }
	paragraphs := blocksToXML(blocks, pPr, baseRPr, resolver)
	idx := indexOf(parent.Children, info.Node)
	if idx < 0 {
		return false
	}
	kept := make([]*ooxml.Node, 0, len(parent.Children)+len(paragraphs))
	kept = append(kept, parent.Children[:idx]...)
	kept = append(kept, paragraphs...)
	kept = append(kept, parent.Children[idx+1:]...)
	parent.Children = kept
	return true
}

func replaceListBlock(ctx *renderContext, part string, info paraInfo, value any) bool {
	parent := info.Parent
	if parent == nil {
		return false
	}
	items := make([]string, 0, 8)
	switch v := value.(type) {
	case []string:
		items = append(items, v...)
	case []any:
		for _, item := range v {
			items = append(items, fmt.Sprint(item))
		}
	case string:
		items = append(items, strings.Split(v, "\n")...)
	}
	filtered := items[:0]
	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			filtered = append(filtered, item)
		}
	}
	if len(filtered) == 0 {
		return replaceRichBlock(ctx, part, info, "")
	}
	numID := 0
	if ctx != nil {
		if ctx.bulletNumID == 0 {
			if id, err := ensureBulletNumbering(ctx.pkg, part); err == nil {
				ctx.bulletNumID = id
			}
		}
		numID = ctx.bulletNumID
	}
	blocks := make([]blockSpec, 0, len(filtered))
	for i, item := range filtered {
		blocks = append(blocks, blockSpec{kind: "li", runs: []runSpec{{text: item}}, index: i, numID: numID})
	}
	pPr := info.Node.FirstChild("pPr")
	baseRPr := firstRunRPr(info.Node)
	paragraphs := blocksToXML(blocks, pPr, baseRPr, nil)
	idx := indexOf(parent.Children, info.Node)
	if idx < 0 {
		return false
	}
	kept := make([]*ooxml.Node, 0, len(parent.Children)+len(paragraphs))
	kept = append(kept, parent.Children[:idx]...)
	kept = append(kept, paragraphs...)
	kept = append(kept, parent.Children[idx+1:]...)
	parent.Children = kept
	return true
}

func renderParagraph(ctx *renderContext, part string, info paraInfo, values map[string]any, types map[string]placeholder.Type, options RenderOptions) bool {
	changed := false
	for guard := 0; guard < 200; guard++ {
		text, segments := paragraphText(info.Node)
		matches := placeholder.Find(text)
		var selected *placeholder.Match
		var value any
		for i := range matches {
			match := &matches[i]
			if match.Spec.Name == "" {
				continue
			}
			key := placeholder.NormalizeKey(match.Spec.Name)
			v, ok := values[key]
			if !ok {
				continue
			}
			selected = match
			value = v
			break
		}
		if selected == nil {
			return changed
		}
		key := placeholder.NormalizeKey(selected.Spec.Name)
		typ := selected.Spec.Type
		if t, ok := types[key]; ok {
			typ = t
		}
		blockOnly := strings.TrimSpace(text[:selected.Start]) == "" && strings.TrimSpace(text[selected.End:]) == ""
		if typ == placeholder.TypeRichText && blockOnly {
			return replaceRichBlock(ctx, part, info, value) || changed
		}
		if typ == placeholder.TypeList && blockOnly {
			return replaceListBlock(ctx, part, info, value) || changed
		}
		if typ == placeholder.TypeTable && blockOnly {
			return replaceTableBlock(info, value) || changed
		}
		if typ == placeholder.TypeImage && blockOnly {
			return replaceImageBlock(ctx, part, info, value) || changed
		}
		replaceInline(ctx, part, info.Node, segments, *selected, typ, value, options)
		changed = true
	}
	return changed
}

// RenderPackage 把 values 回填进已打开的 docx 包。
func RenderPackage(pkg *ooxml.Package, values map[string]any, options RenderOptions) error {
	valueMap := normalizeValueMap(values)
	typeMap := normalizeTypeMap(options.Types)

	ctx := &renderContext{pkg: pkg, nextID: maxDrawingID(pkg), links: make(map[string]string)}
	for _, part := range pkg.TextParts() {
		root, err := pkg.ParsePart(part)
		if err != nil {
			return err
		}
		paragraphs := collectParagraphs(root)
		changed := false
		for i := len(paragraphs) - 1; i >= 0; i-- {
			if renderParagraph(ctx, part, paragraphs[i], valueMap, typeMap, options) {
				changed = true
			}
		}
		if changed {
			data, err := root.Encode()
			if err != nil {
				return err
			}
			pkg.SetPart(part, data)
		}
	}
	return nil
}

// RenderBytes 读取 docx 字节，回填后返回新的 docx 字节。
func RenderBytes(data []byte, values map[string]any, options RenderOptions) ([]byte, error) {
	pkg, err := ooxml.Open(data)
	if err != nil {
		return nil, err
	}
	if err := RenderPackage(pkg, values, options); err != nil {
		return nil, err
	}
	return pkg.Bytes()
}
