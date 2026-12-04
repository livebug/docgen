package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
	"strings"

	"docgen/internal/docx"
	"docgen/internal/placeholder"
)

const (
	Name    = "docgen"
	Version = "0.1.0-dev"
)

const (
	exitOK         = 0
	exitUsage      = 2
	exitValidation = 3
	exitParse      = 4
	exitIO         = 5
)

// Run 执行命令行，返回退出码。
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stdout)
		return exitOK
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage(stdout)
		return exitOK
	case "version":
		return cmdVersion(args[1:], stdout, stderr)
	case "types":
		return cmdTypes(args[1:], stdout, stderr)
	case "lint":
		return cmdLint(args[1:], stdout, stderr)
	case "inspect":
		return cmdInspect(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "未知命令 %q\n\n", args[0])
		usage(stderr)
		return exitUsage
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `docgen — 本地 Word 模板占位符工具

用法:
  docgen <命令> [参数]

命令:
  lint <文件.docx>...    检查占位符、字段与警告
  inspect <文件.docx>    查看字段与每处锚点
  types                  列出字段类型词表
  version                版本信息
  help                   显示帮助

选项:
  --json                 以 JSON 输出（机器可读）
  --strict               lint 时警告也返回非零退出码

示例:
  docgen lint 模板.docx
  docgen lint --json --strict 模板.docx
  docgen inspect 模板.docx --json
`)
}

type versionInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Go      string `json:"go"`
}

func cmdVersion(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "以 JSON 输出")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	info := versionInfo{Name: Name, Version: Version, Go: runtime.Version()}
	if *jsonOut {
		return writeJSON(stdout, info)
	}
	fmt.Fprintf(stdout, "%s %s (%s)\n", info.Name, info.Version, info.Go)
	return exitOK
}

func cmdTypes(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("types", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "以 JSON 输出")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	types := placeholder.All()
	if *jsonOut {
		return writeJSON(stdout, map[string]any{"ok": true, "types": types})
	}
	fmt.Fprintf(stdout, "字段类型（共 %d 种）\n\n", len(types))
	for _, t := range types {
		mark := ""
		if t.Large {
			mark = "  [Tab 独占]"
		}
		fmt.Fprintf(stdout, "  %s %s control=%s%s\n", padDisplay(t.Name, 8), padDisplay(string(t.ID), 10), padDisplay(t.Control, 11), mark)
		if len(t.Aliases) > 0 {
			fmt.Fprintf(stdout, "    别名: %s\n", strings.Join(t.Aliases, ", "))
		}
		fmt.Fprintf(stdout, "    %s\n", t.Description)
	}
	return exitOK
}

type lintFileResult struct {
	File   string       `json:"file"`
	OK     bool         `json:"ok"`
	Error  string       `json:"error,omitempty"`
	Result *docx.Result `json:"result,omitempty"`
}

type lintOutput struct {
	OK    bool             `json:"ok"`
	Files []lintFileResult `json:"files"`
}

func cmdLint(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "以 JSON 输出")
	strict := fs.Bool("strict", false, "存在警告时返回非零退出码")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	files := fs.Args()
	if len(files) == 0 {
		fmt.Fprintln(stderr, "用法: docgen lint [--json] [--strict] <文件.docx>...")
		return exitUsage
	}

	out := lintOutput{OK: true, Files: make([]lintFileResult, 0, len(files))}
	code := exitOK
	for _, f := range files {
		lr := lintFileResult{File: f}
		if _, statErr := os.Stat(f); statErr != nil {
			lr.Error = "文件不存在或不可读: " + f
			out.OK = false
			if code == exitOK {
				code = exitIO
			}
		} else if res, err := docx.AnalyzeFile(f); err != nil {
			lr.Error = err.Error()
			out.OK = false
			if code == exitOK {
				code = errorExitCode(err)
			}
		} else {
			lr.OK = true
			lr.Result = res
			if *strict && len(res.Warnings) > 0 && code == exitOK {
				code = exitValidation
			}
		}
		out.Files = append(out.Files, lr)
	}

	if *jsonOut {
		if c := writeJSON(stdout, out); c != exitOK {
			return c
		}
		return code
	}

	for i, lr := range out.Files {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		if !lr.OK {
			fmt.Fprintf(stdout, "%s\n  错误: %s\n", lr.File, lr.Error)
			continue
		}
		r := lr.Result
		fmt.Fprintf(stdout, "%s\n", lr.File)
		fmt.Fprintf(stdout, "  字段 %d 个，占位符 %d 处\n", len(r.Fields), r.Placeholders)
		if len(r.Fields) == 0 {
			fmt.Fprintln(stdout, "  未发现占位符")
		}
		for _, f := range r.Fields {
			fmt.Fprintf(stdout, "    · %s %s %s x%d\n", padDisplay(f.Label, 16), padDisplay(string(f.Type), 10), padDisplay(f.Control, 11), len(f.Occurrences))
		}
		if len(r.Warnings) > 0 {
			fmt.Fprintf(stdout, "  警告 %d 条\n", len(r.Warnings))
			for _, w := range r.Warnings {
				fmt.Fprintf(stdout, "    ! [%s] %s（%s 第 %d 段）\n", w.Code, w.Message, partLabel(w.Part), w.Paragraph+1)
			}
		}
	}
	return code
}

type inspectOutput struct {
	OK     bool         `json:"ok"`
	Result *docx.Result `json:"result,omitempty"`
	Error  string       `json:"error,omitempty"`
}

func cmdInspect(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "以 JSON 输出")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "用法: docgen inspect [--json] <文件.docx>")
		return exitUsage
	}
	file := fs.Arg(0)
	if _, statErr := os.Stat(file); statErr != nil {
		msg := "文件不存在或不可读: " + file
		if *jsonOut {
			writeJSON(stdout, inspectOutput{OK: false, Error: msg})
		} else {
			fmt.Fprintf(stderr, "错误: %s\n", msg)
		}
		return exitIO
	}

	res, err := docx.AnalyzeFile(file)
	if err != nil {
		if *jsonOut {
			writeJSON(stdout, inspectOutput{OK: false, Error: err.Error()})
		} else {
			fmt.Fprintf(stderr, "错误: %s\n", err)
		}
		return errorExitCode(err)
	}

	if *jsonOut {
		return writeJSON(stdout, inspectOutput{OK: true, Result: res})
	}

	fmt.Fprintf(stdout, "%s\n", res.File)
	fmt.Fprintf(stdout, "  字段 %d 个，占位符 %d 处，扫描部件: %s\n\n", len(res.Fields), res.Placeholders, strings.Join(partLabels(res.Parts), ", "))
	for i, f := range res.Fields {
		fmt.Fprintf(stdout, "[%d] %s\n", i+1, f.Label)
		fmt.Fprintf(stdout, "    键: %s / 类型: %s(%s) / 控件: %s / 必填: %v\n", f.Key, f.TypeName, f.Type, f.Control, f.Required)
		for _, o := range f.Occurrences {
			loc := fmt.Sprintf("%s 第 %d 段", partLabel(o.Part), o.Paragraph+1)
			if len(o.TablePath) > 0 {
				loc += fmt.Sprintf(" 表格%s", formatPath(o.TablePath))
			}
			if o.Heading != "" {
				loc += fmt.Sprintf("（章节: %s）", o.Heading)
			}
			fmt.Fprintf(stdout, "    - %s\n", loc)
			if o.Context != "" {
				fmt.Fprintf(stdout, "      上下文: %s\n", o.Context)
			}
		}
	}
	if len(res.Warnings) > 0 {
		fmt.Fprintf(stdout, "\n警告 %d 条\n", len(res.Warnings))
		for _, w := range res.Warnings {
			fmt.Fprintf(stdout, "  ! [%s] %s（%s 第 %d 段）\n", w.Code, w.Message, partLabel(w.Part), w.Paragraph+1)
		}
	}
	return exitOK
}

func writeJSON(w io.Writer, v any) int {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(w, `{"ok":false,"error":%q}`+"\n", err.Error())
		return exitIO
	}
	if _, err := w.Write(append(b, '\n')); err != nil {
		return exitIO
	}
	return exitOK
}

func errorExitCode(err error) int {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		return exitIO
	}
	return exitParse
}

func partLabel(part string) string {
	switch {
	case part == "word/document.xml":
		return "正文"
	case strings.HasPrefix(part, "word/header"):
		return "页眉"
	case strings.HasPrefix(part, "word/footer"):
		return "页脚"
	case part == "word/footnotes.xml":
		return "脚注"
	case part == "word/endnotes.xml":
		return "尾注"
	default:
		return part
	}
}

func partLabels(parts []string) []string {
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = partLabel(p)
	}
	return out
}

func formatPath(path []int) string {
	parts := make([]string, len(path))
	for i, n := range path {
		parts[i] = fmt.Sprint(n)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// padDisplay 按终端显示宽度补空格（中文占 2 列）。
func padDisplay(s string, width int) string {
	w := displayWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if isWide(r) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func isWide(r rune) bool {
	return r >= 0x1100 && (r <= 0x115F ||
		r == 0x2329 || r == 0x232A ||
		(r >= 0x2E80 && r <= 0xA4CF && r != 0x303F) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE30 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x20000 && r <= 0x2FFFD))
}
