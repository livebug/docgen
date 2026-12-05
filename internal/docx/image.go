package docx

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"docgen/internal/ooxml"
)

const (
	wpNamespace  = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
	aNamespace   = "http://schemas.openxmlformats.org/drawingml/2006/main"
	picNamespace = "http://schemas.openxmlformats.org/drawingml/2006/picture"
	rNamespace   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	emuPerPixel  = 9525
)

type imageValue struct {
	Data   []byte
	Ext    string
	MIME   string
	Width  int
	Height int
}

func toInt(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(v)
		return n
	default:
		return 0
	}
}

func parseImageValue(value any) (imageValue, error) {
	var raw, mime string
	var width, height int
	switch v := value.(type) {
	case string:
		raw = v
	case map[string]any:
		raw, _ = v["data"].(string)
		mime, _ = v["mime"].(string)
		width = toInt(v["width"])
		height = toInt(v["height"])
	default:
		return imageValue{}, fmt.Errorf("图片值必须是 data URL/Base64 字符串或对象")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return imageValue{}, fmt.Errorf("图片内容为空")
	}
	if strings.HasPrefix(raw, "data:") {
		comma := strings.IndexByte(raw, ',')
		if comma < 0 {
			return imageValue{}, fmt.Errorf("无效的 data URL")
		}
		meta := raw[5:comma]
		raw = raw[comma+1:]
		if idx := strings.IndexByte(meta, ';'); idx >= 0 {
			if mime == "" {
				mime = meta[:idx]
			}
			meta = meta[idx:]
		} else if mime == "" {
			mime = meta
		}
		if !strings.Contains(meta, "base64") {
			return imageValue{}, fmt.Errorf("只支持 base64 data URL")
		}
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return imageValue{}, fmt.Errorf("Base64 解码失败: %w", err)
	}
	if len(data) > 20<<20 {
		return imageValue{}, fmt.Errorf("图片超过 20 MB")
	}
	if mime == "" || mime == "application/octet-stream" {
		mime = http.DetectContentType(data)
	}
	mime = strings.ToLower(strings.TrimSpace(strings.Split(mime, ";")[0]))
	var ext string
	switch mime {
	case "image/png":
		ext = "png"
	case "image/jpeg", "image/jpg":
		ext, mime = "jpg", "image/jpeg"
	case "image/gif":
		ext = "gif"
	default:
		return imageValue{}, fmt.Errorf("不支持的图片类型: %s（仅 png/jpeg/gif）", mime)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return imageValue{}, fmt.Errorf("图片解码失败: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return imageValue{}, fmt.Errorf("图片尺寸无效")
	}
	if width <= 0 {
		width = 240
	}
	if height <= 0 {
		height = width * cfg.Height / cfg.Width
	}
	if width < 24 {
		width = 24
	}
	if height < 24 {
		height = 24
	}
	if width > 2000 {
		width = 2000
	}
	if height > 2000 {
		height = 2000
	}
	return imageValue{Data: data, Ext: ext, MIME: mime, Width: width, Height: height}, nil
}

func drawingNode(space, local string) *ooxml.Node {
	return &ooxml.Node{Kind: ooxml.Element, Space: space, Local: local}
}

func imageDrawing(relID string, width, height, id int) *ooxml.Node {
	cx := width * emuPerPixel
	cy := height * emuPerPixel

	inline := drawingNode("wp", "inline")
	inline.SetAttr("xmlns", "wp", wpNamespace)
	inline.SetAttr("xmlns", "a", aNamespace)
	inline.SetAttr("xmlns", "pic", picNamespace)
	inline.SetAttr("xmlns", "r", rNamespace)
	inline.SetAttr("", "distT", "0")
	inline.SetAttr("", "distB", "0")
	inline.SetAttr("", "distL", "0")
	inline.SetAttr("", "distR", "0")

	extent := drawingNode("wp", "extent")
	extent.SetAttr("", "cx", strconv.Itoa(cx))
	extent.SetAttr("", "cy", strconv.Itoa(cy))
	inline.Children = append(inline.Children, extent)

	docPr := drawingNode("wp", "docPr")
	docPr.SetAttr("", "id", strconv.Itoa(id))
	docPr.SetAttr("", "name", fmt.Sprintf("Picture %d", id))
	inline.Children = append(inline.Children, docPr)

	graphic := drawingNode("a", "graphic")
	graphicData := drawingNode("a", "graphicData")
	graphicData.SetAttr("", "uri", "http://schemas.openxmlformats.org/drawingml/2006/picture")
	graphic.Children = append(graphic.Children, graphicData)

	pic := drawingNode("pic", "pic")
	nv := drawingNode("pic", "nvPicPr")
	cNvPr := drawingNode("pic", "cNvPr")
	cNvPr.SetAttr("", "id", strconv.Itoa(id))
	cNvPr.SetAttr("", "name", fmt.Sprintf("image%d", id))
	nv.Children = append(nv.Children, cNvPr, drawingNode("pic", "cNvPicPr"))
	pic.Children = append(pic.Children, nv)

	blipFill := drawingNode("pic", "blipFill")
	blip := drawingNode("a", "blip")
	blip.SetAttr("r", "embed", relID)
	stretch := drawingNode("a", "stretch")
	stretch.Children = append(stretch.Children, drawingNode("a", "fillRect"))
	blipFill.Children = append(blipFill.Children, blip, stretch)
	pic.Children = append(pic.Children, blipFill)

	spPr := drawingNode("pic", "spPr")
	xfrm := drawingNode("a", "xfrm")
	off := drawingNode("a", "off")
	off.SetAttr("", "x", "0")
	off.SetAttr("", "y", "0")
	ext := drawingNode("a", "ext")
	ext.SetAttr("", "cx", strconv.Itoa(cx))
	ext.SetAttr("", "cy", strconv.Itoa(cy))
	xfrm.Children = append(xfrm.Children, off, ext)
	geom := drawingNode("a", "prstGeom")
	geom.SetAttr("", "prst", "rect")
	geom.Children = append(geom.Children, drawingNode("a", "avLst"))
	spPr.Children = append(spPr.Children, xfrm, geom)
	pic.Children = append(pic.Children, spPr)

	graphicData.Children = append(graphicData.Children, pic)
	inline.Children = append(inline.Children, graphic)

	drawing := newW("drawing")
	drawing.Children = append(drawing.Children, inline)
	return drawing
}

var reDocPrID = regexp.MustCompile(`wp:docPr[^>]*\bid="(\d+)"`)

func maxDrawingID(pkg *ooxml.Package) int {
	max := 1
	for _, part := range pkg.TextParts() {
		data, err := pkg.Part(part)
		if err != nil {
			continue
		}
		for _, m := range reDocPrID.FindAllSubmatch(data, -1) {
			if n, err := strconv.Atoi(string(m[1])); err == nil && n >= max {
				max = n + 1
			}
		}
	}
	return max
}

func replaceImageBlock(ctx *renderContext, part string, info paraInfo, value any) bool {
	img, err := parseImageValue(value)
	if err != nil || info.Parent == nil {
		return false
	}
	mediaName, err := ctx.pkg.AddMedia(img.Data, img.Ext, img.MIME)
	if err != nil {
		return false
	}
	relID, err := ctx.pkg.AddImageRelationship(part, mediaName)
	if err != nil {
		return false
	}
	drawing := imageDrawing(relID, img.Width, img.Height, ctx.nextDrawingID())
	ctx.nextID++

	p := newW("p")
	if pPr := info.Node.FirstChild("pPr"); pPr != nil {
		p.Children = append(p.Children, pPr.Clone())
	}
	run := newW("r")
	run.Children = append(run.Children, drawing)
	p.Children = append(p.Children, run)

	idx := indexOf(info.Parent.Children, info.Node)
	if idx < 0 {
		return false
	}
	kept := make([]*ooxml.Node, 0, len(info.Parent.Children))
	kept = append(kept, info.Parent.Children[:idx]...)
	kept = append(kept, p)
	kept = append(kept, info.Parent.Children[idx+1:]...)
	info.Parent.Children = kept
	return true
}
