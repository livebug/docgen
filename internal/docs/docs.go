package docs

import (
	"encoding/base64"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	docgen "docgen"
	"docgen/internal/markdown"
)

type Info struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Path  string `json:"path"`
	Group string `json:"group"`
}

type Doc struct {
	Info
	Markdown string `json:"markdown"`
	HTML     string `json:"html"`
}

type entry struct {
	id, path, group string
}

var manifest = []entry{
	{"usage", "使用说明.md", "概览"},
	{"offline-dev", "离线开发说明.md", "开发"},
	{"readme", "README.md", "概览"},
	{"agents", "AGENTS.md", "AI"},
	{"requirements", "docs/requirements.md", "设计"},
	{"architecture", "docs/architecture.md", "设计"},
	{"design-spec", "docs/design-spec.md", "设计"},
	{"web-ui", "docs/web-ui.md", "页面"},
	{"api", "docs/api.md", "接口"},
	{"ai-integration", "docs/ai-integration.md", "AI"},
	{"unit-test-spec", "docs/unit-test-spec.md", "测试"},
	{"development", "docs/development.md", "开发"},
	{"case-table-vars", "docs/cases/table-vars-case.md", "案例"},
	{"changelog", "docs/CHANGELOG.md", "变更"},
	{"release-v1.6.2", "docs/releases/v1.6.2.md", "发布"},
	{"release-v1.6.1", "docs/releases/v1.6.1.md", "发布"},
	{"release-v1.6.0", "docs/releases/v1.6.0.md", "发布"},
	{"release-v1.5.0", "docs/releases/v1.5.0.md", "发布"},
	{"release-v1.4.0", "docs/releases/v1.4.0.md", "发布"},
	{"release-v1.3.0", "docs/releases/v1.3.0.md", "发布"},
	{"release-v1.2.0", "docs/releases/v1.2.0.md", "发布"},
	{"release-v1.1.0", "docs/releases/v1.1.0.md", "发布"},
	{"release-v1.0.0", "docs/releases/v1.0.0.md", "发布"},
	{"skills-readme", "skills/README.md", "Skills"},
	{"skill-docgen", "skills/docgen/SKILL.md", "Skills"},
	{"skill-cli", "skills/docgen/references/cli.md", "Skills"},
	{"skill-values", "skills/docgen/references/values.md", "Skills"},
	{"skill-api", "skills/docgen/references/api.md", "Skills"},
}

type Catalog struct {
	mu       sync.Mutex
	infos    []Info
	markdown map[string]string
	html     map[string]string
	byID     map[string]Info
}

// Load 从内嵌文件加载文档；不依赖磁盘或网络。
func Load() (*Catalog, error) {
	c := &Catalog{
		markdown: make(map[string]string, len(manifest)),
		html:     make(map[string]string, len(manifest)),
		byID:     make(map[string]Info, len(manifest)),
	}
	for _, m := range manifest {
		data, err := docgen.Docs.ReadFile(m.path)
		if err != nil {
			return nil, fmt.Errorf("读取文档 %s: %w", m.path, err)
		}
		text := string(data)
		title := titleOf(text, m.path)
		info := Info{ID: m.id, Title: title, Path: m.path, Group: m.group}
		c.infos = append(c.infos, info)
		c.byID[m.id] = info
		c.markdown[m.id] = text
	}
	return c, nil
}

func titleOf(md, fallback string) string {
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "# "))
			if title != "" {
				return title
			}
		}
	}
	return path.Base(fallback)
}

func (c *Catalog) List() []Info {
	out := make([]Info, len(c.infos))
	copy(out, c.infos)
	return out
}

func (c *Catalog) Get(id string) (Doc, error) {
	info, ok := c.byID[id]
	if !ok {
		return Doc{}, fmt.Errorf("文档不存在")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	htmlDoc, ok := c.html[id]
	if !ok {
		htmlDoc = markdown.Render(c.markdown[id], markdown.Options{Image: imageData})
		c.html[id] = htmlDoc
	}
	return Doc{Info: info, Markdown: c.markdown[id], HTML: htmlDoc}, nil
}

// imageData 把文档里的截图转成 data URI，确保离线、无额外请求。
func imageData(url string) string {
	url = strings.SplitN(url, "#", 2)[0]
	url = strings.SplitN(url, "?", 2)[0]
	name := path.Base(url)
	if name == "" || name == "." || name == "/" {
		return ""
	}
	for _, candidate := range []string{"docs/screenshots/" + name, "docs/cases/" + name, "docs/" + name} {
		data, err := fs.ReadFile(docgen.Docs, candidate)
		if err != nil {
			continue
		}
		ext := strings.ToLower(path.Ext(name))
		mime := "image/png"
		switch ext {
		case ".jpg", ".jpeg":
			mime = "image/jpeg"
		case ".gif":
			mime = "image/gif"
		case ".svg":
			mime = "image/svg+xml"
		}
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	return ""
}
