package ooxml

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
)

// 单个 XML 部件的解压上限，防止 zip 炸弹。
const maxPartSize = 128 << 20

// ErrNotDocx 表示输入不是可处理的 .docx。
var ErrNotDocx = errors.New("不是有效的 .docx 文件")

// Package 是只读的 OOXML 包。
type Package struct {
	zr       *zip.Reader
	files    map[string]*zip.File
	order    []string
	replaced map[string][]byte
}

// OpenFile 打开 .docx 文件。
func OpenFile(path string) (*Package, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pkg, err := Open(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return pkg, nil
}

// Open 解析 .docx 字节。
func Open(data []byte) (*Package, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w：文件为空", ErrNotDocx)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w：无法按 ZIP 解析（.doc 旧格式或文件已加密/损坏）", ErrNotDocx)
	}
	p := &Package{zr: zr, files: make(map[string]*zip.File, len(zr.File)), replaced: make(map[string][]byte)}
	for _, f := range zr.File {
		p.files[f.Name] = f
		p.order = append(p.order, f.Name)
	}
	if _, ok := p.files["EncryptedPackage"]; ok {
		return nil, fmt.Errorf("%w：文档已加密，请先取消密码", ErrNotDocx)
	}
	if _, ok := p.files["[Content_Types].xml"]; !ok {
		return nil, fmt.Errorf("%w：缺少 [Content_Types].xml", ErrNotDocx)
	}
	if _, ok := p.files["word/document.xml"]; !ok {
		if _, ok := p.files["word/document2.xml"]; ok {
			return nil, fmt.Errorf("%w：疑似 .docm 或特殊格式，请另存为 .docx", ErrNotDocx)
		}
		return nil, fmt.Errorf("%w：缺少 word/document.xml", ErrNotDocx)
	}
	return p, nil
}

// Part 读取指定部件（有解压大小上限）。
func (p *Package) Part(name string) ([]byte, error) {
	if data, ok := p.replaced[name]; ok {
		return data, nil
	}
	f, ok := p.files[name]
	if !ok {
		return nil, fmt.Errorf("缺少部件 %s", name)
	}
	if f.UncompressedSize64 > maxPartSize {
		return nil, fmt.Errorf("部件 %s 解压后过大（%d 字节）", name, f.UncompressedSize64)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", name, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, maxPartSize+1))
	if err != nil {
		return nil, fmt.Errorf("解压 %s 失败: %w", name, err)
	}
	if len(b) > maxPartSize {
		return nil, fmt.Errorf("部件 %s 解压后超过上限", name)
	}
	return b, nil
}

// ParsePart 解析指定 XML 部件。
func (p *Package) ParsePart(name string) (*Node, error) {
	b, err := p.Part(name)
	if err != nil {
		return nil, err
	}
	n, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return n, nil
}

var (
	reHeader = regexp.MustCompile(`^word/header(\d+)\.xml$`)
	reFooter = regexp.MustCompile(`^word/footer(\d+)\.xml$`)
)

type numberedPart struct {
	name string
	num  int
}

// TextParts 返回需要扫描正文/页眉/页脚/脚注/尾注的部件，按稳定顺序。
func (p *Package) TextParts() []string {
	parts := []string{"word/document.xml"}

	var headers, footers []numberedPart
	for name := range p.files {
		if m := reHeader.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			headers = append(headers, numberedPart{name, n})
		}
		if m := reFooter.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			footers = append(footers, numberedPart{name, n})
		}
	}
	sortParts(headers)
	sortParts(footers)
	for _, h := range headers {
		parts = append(parts, h.name)
	}
	for _, f := range footers {
		parts = append(parts, f.name)
	}
	for _, name := range []string{"word/footnotes.xml", "word/endnotes.xml"} {
		if _, ok := p.files[name]; ok {
			parts = append(parts, name)
		}
	}
	return parts
}

func sortParts(ps []numberedPart) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].num != ps[j].num {
			return ps[i].num < ps[j].num
		}
		return ps[i].name < ps[j].name
	})
}

// PartNames 返回包内全部部件名（调试用）。
func (p *Package) PartNames() []string {
	out := make([]string, len(p.order))
	copy(out, p.order)
	sort.Strings(out)
	return out
}

// SetPart 替换/新增一个 XML 部件（渲染回写时使用）。
func (p *Package) SetPart(name string, data []byte) {
	p.replaced[name] = data
	if _, ok := p.files[name]; !ok {
		p.order = append(p.order, name)
	}
}

// Bytes 把当前包（含替换后的部件）重新打包为 docx 字节。
func (p *Package) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range p.order {
		if _, ok := p.files[name]; !ok && p.replaced[name] == nil {
			continue
		}
		data, err := p.Part(name)
		if err != nil {
			zw.Close()
			return nil, err
		}
		w, err := zw.Create(name)
		if err != nil {
			zw.Close()
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
