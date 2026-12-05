package ooxml

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// Kind 是 XML 节点类型。
type Kind uint8

const (
	Element Kind = iota
	Text
	Comment
	ProcInst
	Directive
)

// Attr 是 XML 属性。Space 为前缀（如 w），Local 为本地名（如 val）。
type Attr struct {
	Space string
	Local string
	Value string
}

// Node 是保留原始前缀与顺序的轻量 DOM 节点。
// 使用 RawToken 解析，避免 encoding/xml 重写命名空间前缀（Word 对前缀很敏感）。
type Node struct {
	Kind     Kind
	Space    string
	Local    string
	Attrs    []Attr
	Children []*Node
	Data     string // Text/Comment/Directive 内容
	Target   string // ProcInst 目标
}

// Parse 解析 XML 字节，返回一个虚拟根节点（Local = "#document"）。
func Parse(data []byte) (*Node, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false

	root := &Node{Kind: Element, Local: "#document"}
	stack := []*Node{root}

	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("XML 解析失败: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &Node{Kind: Element, Space: t.Name.Space, Local: t.Name.Local}
			if len(t.Attr) > 0 {
				n.Attrs = make([]Attr, 0, len(t.Attr))
				for _, a := range t.Attr {
					n.Attrs = append(n.Attrs, Attr{Space: a.Name.Space, Local: a.Name.Local, Value: a.Value})
				}
			}
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, n)
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) <= 1 {
				return nil, fmt.Errorf("XML 结构异常：多余的结束标签 </%s>", t.Name.Local)
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(t) == 0 {
				continue
			}
			parent := stack[len(stack)-1]
			if n := len(parent.Children); n > 0 && parent.Children[n-1].Kind == Text {
				parent.Children[n-1].Data += string(t)
			} else {
				parent.Children = append(parent.Children, &Node{Kind: Text, Data: string(t)})
			}
		case xml.Comment:
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, &Node{Kind: Comment, Data: string(t)})
		case xml.ProcInst:
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, &Node{Kind: ProcInst, Target: t.Target, Data: string(t.Inst)})
		case xml.Directive:
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, &Node{Kind: Directive, Data: string(t)})
		}
	}

	if len(stack) != 1 {
		return nil, fmt.Errorf("XML 结构异常：有 %d 个标签未闭合", len(stack)-1)
	}
	return root, nil
}

// Encode 序列化为 XML 字节。
func (n *Node) Encode() ([]byte, error) {
	var buf bytes.Buffer
	bw := bufio.NewWriter(&buf)
	if err := n.encode(bw); err != nil {
		return nil, err
	}
	if err := bw.Flush(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (n *Node) encode(w *bufio.Writer) error {
	switch n.Kind {
	case Element:
		if n.Space == "" && n.Local == "#document" {
			for _, c := range n.Children {
				if err := c.encode(w); err != nil {
					return err
				}
			}
			return nil
		}
		w.WriteByte('<')
		writeName(w, n.Space, n.Local)
		for _, a := range n.Attrs {
			w.WriteByte(' ')
			writeName(w, a.Space, a.Local)
			w.WriteString(`="`)
			w.WriteString(escapeAttr(a.Value))
			w.WriteByte('"')
		}
		if len(n.Children) == 0 {
			w.WriteString("/>")
			return nil
		}
		w.WriteByte('>')
		for _, c := range n.Children {
			if err := c.encode(w); err != nil {
				return err
			}
		}
		w.WriteString("</")
		writeName(w, n.Space, n.Local)
		w.WriteByte('>')
	case Text:
		w.WriteString(escapeText(n.Data))
	case Comment:
		if strings.Contains(n.Data, "--") {
			return fmt.Errorf("XML 注释包含非法内容 --")
		}
		w.WriteString("<!--")
		w.WriteString(n.Data)
		w.WriteString("-->")
	case ProcInst:
		w.WriteString("<?")
		w.WriteString(n.Target)
		if n.Data != "" {
			w.WriteByte(' ')
			w.WriteString(n.Data)
		}
		w.WriteString("?>")
	case Directive:
		w.WriteString("<!")
		w.WriteString(n.Data)
		w.WriteByte('>')
	default:
		return fmt.Errorf("未知节点类型 %d", n.Kind)
	}
	return nil
}

func writeName(w *bufio.Writer, space, local string) {
	if space != "" {
		w.WriteString(space)
		w.WriteByte(':')
	}
	w.WriteString(local)
}

func escapeText(s string) string {
	if !strings.ContainsAny(s, "&<>") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func escapeAttr(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\n':
			b.WriteString("&#10;")
		case '\r':
			b.WriteString("&#13;")
		case '\t':
			b.WriteString("&#9;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Attr 查找第一个本地名匹配的属性。
func (n *Node) Attr(local string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

// SetAttr 设置属性（存在则覆盖，不存在则追加）。
func (n *Node) SetAttr(space, local, value string) {
	for i := range n.Attrs {
		if n.Attrs[i].Space == space && n.Attrs[i].Local == local {
			n.Attrs[i].Value = value
			return
		}
	}
	n.Attrs = append(n.Attrs, Attr{Space: space, Local: local, Value: value})
}

// Elements 返回直接子元素。
func (n *Node) Elements() []*Node {
	out := make([]*Node, 0, len(n.Children))
	for _, c := range n.Children {
		if c.Kind == Element {
			out = append(out, c)
		}
	}
	return out
}

// FirstChild 返回第一个本地名匹配的直接子元素。
func (n *Node) FirstChild(local string) *Node {
	for _, c := range n.Children {
		if c.Kind == Element && c.Local == local {
			return c
		}
	}
	return nil
}

// ChildrenNamed 返回所有本地名匹配的直接子元素。
func (n *Node) ChildrenNamed(local string) []*Node {
	var out []*Node
	for _, c := range n.Children {
		if c.Kind == Element && c.Local == local {
			out = append(out, c)
		}
	}
	return out
}

// TextContent 返回所有后代文本拼接。
func (n *Node) TextContent() string {
	var b strings.Builder
	var walk func(*Node)
	walk = func(x *Node) {
		for _, c := range x.Children {
			switch c.Kind {
			case Text:
				b.WriteString(c.Data)
			case Element:
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}

// Clone 深拷贝节点。
func (n *Node) Clone() *Node {
	if n == nil {
		return nil
	}
	cp := &Node{Kind: n.Kind, Space: n.Space, Local: n.Local, Data: n.Data, Target: n.Target}
	if len(n.Attrs) > 0 {
		cp.Attrs = make([]Attr, len(n.Attrs))
		copy(cp.Attrs, n.Attrs)
	}
	if len(n.Children) > 0 {
		cp.Children = make([]*Node, len(n.Children))
		for i, c := range n.Children {
			cp.Children[i] = c.Clone()
		}
	}
	return cp
}
