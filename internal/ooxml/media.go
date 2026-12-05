package ooxml

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

const (
	relImage     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
	relHyperlink = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink"
)

var reRelID = regexp.MustCompile(`^rId(\d+)$`)

// HasPart 判断部件是否存在（含新增部件）。
func (p *Package) HasPart(name string) bool {
	if _, ok := p.replaced[name]; ok {
		return true
	}
	_, ok := p.files[name]
	return ok
}

// AddMedia 新增一张图片到 word/media，并确保 Content_Types 有对应扩展名。
func (p *Package) AddMedia(data []byte, ext, mime string) (string, error) {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	switch ext {
	case "png", "jpg", "jpeg", "gif":
	default:
		return "", fmt.Errorf("不支持的图片扩展名: %s", ext)
	}
	if ext == "jpeg" {
		ext = "jpg"
	}
	if mime == "" {
		mime = "image/" + ext
	}

	max := 0
	for _, name := range p.PartNames() {
		if !strings.HasPrefix(name, "word/media/image") {
			continue
		}
		base := strings.TrimPrefix(name, "word/media/image")
		dot := strings.IndexByte(base, '.')
		if dot <= 0 {
			continue
		}
		if n, err := strconv.Atoi(base[:dot]); err == nil && n > max {
			max = n
		}
	}
	name := fmt.Sprintf("word/media/image%d.%s", max+1, ext)
	p.SetPart(name, data)
	if err := p.ensureContentType(ext, mime); err != nil {
		return "", err
	}
	return name, nil
}

// AddImageRelationship 为指定部件建立到图片的关系。
func (p *Package) AddImageRelationship(partName, mediaName string) (string, error) {
	target := mediaName
	if strings.HasPrefix(target, "word/") {
		target = strings.TrimPrefix(target, "word/")
	}
	return p.AddRelationship(partName, relImage, target)
}

// AddRelationship 在部件的 .rels 中新增关系，返回 rId。
func (p *Package) AddRelationship(partName, relType, target string) (string, error) {
	return p.addRelationship(partName, relType, target, "")
}

// AddHyperlinkRelationship 新增外部超链接关系（TargetMode=External）。
func (p *Package) AddHyperlinkRelationship(partName, target string) (string, error) {
	return p.addRelationship(partName, relHyperlink, target, "External")
}

func (p *Package) addRelationship(partName, relType, target, targetMode string) (string, error) {
	relsPart := relationshipPart(partName)
	var root *Node
	if p.HasPart(relsPart) {
		parsed, err := p.ParsePart(relsPart)
		if err != nil {
			return "", err
		}
		root = parsed.FirstChild("Relationships")
		if root == nil {
			return "", fmt.Errorf("%s 缺少 Relationships 根节点", relsPart)
		}
	} else {
		root = &Node{Kind: Element, Local: "Relationships"}
		root.SetAttr("", "xmlns", "http://schemas.openxmlformats.org/package/2006/relationships")
	}

	maxID := 0
	for _, child := range root.ChildrenNamed("Relationship") {
		id, _ := child.Attr("Id")
		if m := reRelID.FindStringSubmatch(id); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > maxID {
				maxID = n
			}
		}
	}
	id := fmt.Sprintf("rId%d", maxID+1)
	rel := &Node{Kind: Element, Local: "Relationship"}
	rel.SetAttr("", "Id", id)
	rel.SetAttr("", "Type", relType)
	rel.SetAttr("", "Target", target)
	if targetMode != "" {
		rel.SetAttr("", "TargetMode", targetMode)
	}
	root.Children = append(root.Children, rel)

	data, err := root.Encode()
	if err != nil {
		return "", err
	}
	p.SetPart(relsPart, data)
	return id, nil
}

func relationshipPart(partName string) string {
	dir := path.Dir(partName)
	base := path.Base(partName)
	return path.Join(dir, "_rels", base+".rels")
}

func (p *Package) ensureContentType(ext, mime string) error {
	parsed, err := p.ParsePart("[Content_Types].xml")
	if err != nil {
		return err
	}
	root := parsed.FirstChild("Types")
	if root == nil {
		return fmt.Errorf("[Content_Types].xml 缺少 Types 根节点")
	}
	for _, child := range root.ChildrenNamed("Default") {
		if value, _ := child.Attr("Extension"); strings.EqualFold(value, ext) {
			return nil
		}
	}
	node := &Node{Kind: Element, Local: "Default"}
	node.SetAttr("", "Extension", ext)
	node.SetAttr("", "ContentType", mime)
	root.Children = append(root.Children, node)
	data, err := root.Encode()
	if err != nil {
		return err
	}
	p.SetPart("[Content_Types].xml", data)
	return nil
}

// EnsureOverride 确保 [Content_Types].xml 中存在指定 PartName 的 Override。
func (p *Package) EnsureOverride(partName, contentType string) error {
	parsed, err := p.ParsePart("[Content_Types].xml")
	if err != nil {
		return err
	}
	root := parsed.FirstChild("Types")
	if root == nil {
		return fmt.Errorf("[Content_Types].xml 缺少 Types 根节点")
	}
	if !strings.HasPrefix(partName, "/") {
		partName = "/" + partName
	}
	for _, child := range root.ChildrenNamed("Override") {
		if value, _ := child.Attr("PartName"); strings.EqualFold(value, partName) {
			return nil
		}
	}
	node := &Node{Kind: Element, Local: "Override"}
	node.SetAttr("", "PartName", partName)
	node.SetAttr("", "ContentType", contentType)
	root.Children = append(root.Children, node)
	data, err := root.Encode()
	if err != nil {
		return err
	}
	p.SetPart("[Content_Types].xml", data)
	return nil
}
