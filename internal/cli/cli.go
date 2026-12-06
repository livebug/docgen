package cli

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"docgen/internal/docs"
	"docgen/internal/docx"
	"docgen/internal/merge"
	"docgen/internal/placeholder"
	"docgen/internal/schema"
	"docgen/internal/version"
)

const (
	exitOK         = 0
	exitUsage      = 2
	exitValidation = 3
	exitParse      = 4
	exitIO         = 5
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ", ") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func Help(w io.Writer) {
	fmt.Fprint(w, `docgen — 本地 Word 模板填充工具（CLI-first）

用法:
  docgen <命令> [参数]

命令:
  lint <文件.docx>...                检查占位符、字段与警告
  inspect <文件.docx>                查看字段与每处锚点（JSON）
  schema --template <文件.docx>      输出 values 的 JSON Schema
  ai [--json] [--skill|--guide]      AI 接入快速说明
  render --template <文件.docx> \
         --values <values.json|-> \
         --out <结果.docx|结果.zip>   回填并导出（可重复 --template 批量）
  types                              列出字段类型词表
  serve [--port 8787]                启动 Web + API
  version                            版本信息
  help                               显示帮助

选项:
  --json       以 JSON 输出（错误也输出 JSON）
  --strict     lint 时警告也返回非零退出码
  --dry-run    render 只校验、不写文件
  --port       serve 端口，默认 8787
`)
}

func writeJSON(w io.Writer, value any) int {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		fmt.Fprintf(w, `{"ok":false,"code":"JSON_ERROR","message":%q}`+"\n", err.Error())
		return exitIO
	}
	if _, err := w.Write(append(data, '\n')); err != nil {
		return exitIO
	}
	return exitOK
}

func fail(w io.Writer, jsonOut bool, status int, code, message string, details any) int {
	if jsonOut {
		writeJSON(w, map[string]any{"ok": false, "code": code, "message": message, "details": details})
	} else {
		fmt.Fprintf(w, "错误: %s\n", message)
	}
	return status
}

func exitCode(err error) int {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		return exitIO
	}
	return exitParse
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		Help(stdout)
		return exitOK
	}
	switch args[0] {
	case "lint":
		return cmdLint(args[1:], stdout, stderr)
	case "inspect":
		return cmdInspect(args[1:], stdout, stderr)
	case "schema":
		return cmdSchema(args[1:], stdout, stderr)
	case "ai":
		return cmdAI(args[1:], stdout, stderr)
	case "render":
		return cmdRender(args[1:], stdout, stderr)
	case "types":
		return cmdTypes(args[1:], stdout)
	case "version":
		return cmdVersion(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		Help(stdout)
		return exitOK
	default:
		fmt.Fprintf(stderr, "未知命令 %q\n\n", args[0])
		Help(stderr)
		return exitUsage
	}
}

func cmdVersion(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "JSON 输出")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if *jsonOut {
		return writeJSON(stdout, map[string]any{
			"name": "docgen", "version": version.Version, "runtime": runtime.Version(),
		})
	}
	fmt.Fprintf(stdout, "docgen %s (%s)\n", version.Version, runtime.Version())
	return exitOK
}

func cmdTypes(args []string, stdout io.Writer) int {
	if len(args) > 0 && args[0] == "--json" {
		return writeJSON(stdout, map[string]any{"ok": true, "types": placeholder.All()})
	}
	for _, t := range placeholder.All() {
		fmt.Fprintf(stdout, "%s (%s) control=%s\n", t.Name, t.ID, t.Control)
		fmt.Fprintf(stdout, "  别名: %s\n", strings.Join(t.Aliases, ", "))
		fmt.Fprintf(stdout, "  %s\n", t.Description)
	}
	return exitOK
}

type lintFile struct {
	File   string       `json:"file"`
	OK     bool         `json:"ok"`
	Error  string       `json:"error,omitempty"`
	Result *docx.Result `json:"result,omitempty"`
}

func cmdLint(args []string, stdout, stderr io.Writer) int {
	jsonOut := false
	strict := false
	files := make([]string, 0, len(args))
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOut = true
		case "--strict":
			strict = true
		case "-h", "--help":
			fmt.Fprintln(stderr, "用法: docgen lint [--json] [--strict] <文件.docx>...")
			return exitOK
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(stderr, "未知参数: %s\n", arg)
				return exitUsage
			}
			files = append(files, arg)
		}
	}
	if len(files) == 0 {
		fmt.Fprintln(stderr, "用法: docgen lint [--json] [--strict] <文件.docx>...")
		return exitUsage
	}

	results := make([]lintFile, 0, len(files))
	code := exitOK
	for _, file := range files {
		result, err := docx.AnalyzeFile(file)
		if err != nil {
			results = append(results, lintFile{File: file, OK: false, Error: err.Error()})
			if code == exitOK {
				code = exitCode(err)
			}
			continue
		}
		results = append(results, lintFile{File: file, OK: true, Result: result})
		if strict && len(result.Warnings) > 0 && code == exitOK {
			code = exitValidation
		}
	}

	if jsonOut {
		writeJSON(stdout, map[string]any{"ok": code == exitOK, "files": results})
		return code
	}
	for _, item := range results {
		if !item.OK || item.Result == nil {
			fmt.Fprintf(stdout, "%s\n  错误: %s\n", item.File, item.Error)
			continue
		}
		r := item.Result
		fmt.Fprintf(stdout, "%s\n  字段 %d 个，占位符 %d 处\n", item.File, len(r.Fields), r.Placeholders)
		for _, field := range r.Fields {
			fmt.Fprintf(stdout, "    %s\t%s\t%s\tx%d\n", field.Label, field.Type, field.Control, len(field.Occurrences))
		}
		if len(r.Warnings) > 0 {
			fmt.Fprintf(stdout, "  警告 %d 条\n", len(r.Warnings))
			for _, warning := range r.Warnings {
				fmt.Fprintf(stdout, "    [%s] %s\n", warning.Code, warning.Message)
			}
		}
	}
	return code
}
func cmdInspect(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "用法: docgen inspect <文件.docx>")
		return exitUsage
	}
	result, err := docx.AnalyzeFile(fs.Arg(0))
	if err != nil {
		return fail(stdout, true, exitParse, "PARSE_ERROR", err.Error(), nil)
	}
	return writeJSON(stdout, map[string]any{"ok": true, "result": result})
}

func cmdAI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ai", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "JSON 输出")
	skill := fs.Bool("skill", false, "输出 SKILL.md")
	guide := fs.Bool("guide", false, "输出 AI 接入说明")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	catalog, err := docs.Load()
	if err != nil {
		return fail(stdout, *jsonOut, exitIO, "DOCS_ERROR", err.Error(), nil)
	}
	if *skill {
		doc, err := catalog.Get("skill-docgen")
		if err != nil {
			return fail(stdout, *jsonOut, exitIO, "DOCS_ERROR", err.Error(), nil)
		}
		fmt.Fprintln(stdout, doc.Markdown)
		return exitOK
	}
	if *guide {
		doc, err := catalog.Get("ai-integration")
		if err != nil {
			return fail(stdout, *jsonOut, exitIO, "DOCS_ERROR", err.Error(), nil)
		}
		fmt.Fprintln(stdout, doc.Markdown)
		return exitOK
	}
	commands := []string{
		"docgen lint template.docx --json",
		"docgen schema --template template.docx",
		"docgen render --template template.docx --values values.json --dry-run --json",
		"docgen render --template template.docx --values values.json --out filled.docx --json",
	}
	if *jsonOut {
		return writeJSON(stdout, map[string]any{
			"ok": true, "version": version.Version,
			"skill": "skills/docgen/SKILL.md", "guide": "docs/ai-integration.md",
			"commands": commands,
			"note":     "CLI-first；检查 placeholdersLeft == 0；Release AI bundle 含 skills/docs。",
		})
	}
	fmt.Fprintf(stdout, `docgen %s — AI 接入

CLI-first，不需要 MCP。推荐流程：
  1. docgen lint template.docx --json
  2. docgen schema --template template.docx
  3. docgen render --template template.docx --values values.json --dry-run --json
  4. docgen render --template template.docx --values values.json --out filled.docx --json

检查最终 JSON 的 placeholdersLeft == 0。
Skill：docgen ai --skill
说明：docgen ai --guide
Release 的 AI bundle 已包含 skills/ 与 docs/ai-integration.md。
`, version.Version)
	return exitOK
}

func cmdSchema(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("schema", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", true, "JSON 输出")
	template := fs.String("template", "", "模板路径")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if *template == "" {
		fmt.Fprintln(stderr, "用法: docgen schema --template <文件.docx> [--json]")
		return exitUsage
	}
	result, err := docx.AnalyzeFile(*template)
	if err != nil {
		return fail(stdout, *jsonOut, exitParse, "PARSE_ERROR", err.Error(), nil)
	}
	return writeJSON(stdout, schema.Build(result.Fields))
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []any:
		return len(v) == 0
	case []string:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	}
	return false
}

func normalizeValues(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[placeholder.NormalizeKey(key)] = value
	}
	return out
}

func uniqueName(base string, used map[string]bool) string {
	name := base + "_已填.docx"
	if !used[name] {
		used[name] = true
		return name
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s_已填(%d).docx", base, i)
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

type renderInput struct {
	Input merge.Input
	data  []byte
}

func cmdRender(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "JSON 输出")
	dryRun := fs.Bool("dry-run", false, "只校验，不写文件")
	var templates stringList
	fs.Var(&templates, "template", "模板路径，可重复")
	valuesPath := fs.String("values", "", "values.json 或 -")
	outPath := fs.String("out", "", "输出 .docx 或 .zip")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	errWriter := io.Writer(stderr)
	if *jsonOut {
		errWriter = stdout
	}
	if len(templates) == 0 {
		return fail(errWriter, *jsonOut, exitUsage, "USAGE", "至少需要一个 --template", nil)
	}
	if *valuesPath == "" {
		return fail(errWriter, *jsonOut, exitUsage, "USAGE", "缺少 --values", nil)
	}
	if *outPath == "" && !*dryRun {
		return fail(errWriter, *jsonOut, exitUsage, "USAGE", "缺少 --out", nil)
	}

	var raw []byte
	var err error
	if *valuesPath == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(*valuesPath)
	}
	if err != nil {
		return fail(errWriter, *jsonOut, exitIO, "IO_ERROR", err.Error(), nil)
	}
	var values map[string]any
	if err := json.Unmarshal(raw, &values); err != nil {
		return fail(errWriter, *jsonOut, exitUsage, "VALUES_ERROR", "values 必须是 JSON 对象: "+err.Error(), nil)
	}
	normalized := normalizeValues(values)

	inputs := make([]renderInput, 0, len(templates))
	for _, path := range templates {
		data, err := os.ReadFile(path)
		if err != nil {
			return fail(errWriter, *jsonOut, exitIO, "IO_ERROR", err.Error(), nil)
		}
		result, err := docx.AnalyzeBytes(data)
		if err != nil {
			return fail(errWriter, *jsonOut, exitParse, "PARSE_ERROR", path+": "+err.Error(), nil)
		}
		inputs = append(inputs, renderInput{
			Input: merge.Input{ID: path, Name: filepath.Base(path), Scan: result},
			data:  data,
		})
	}

	mergeInputs := make([]merge.Input, len(inputs))
	for i := range inputs {
		mergeInputs[i] = inputs[i].Input
	}
	merged := merge.Merge(mergeInputs)
	if len(merged.Conflicts) > 0 {
		return fail(errWriter, *jsonOut, exitValidation, "SCHEMA_CONFLICT", "字段类型冲突", merged.Conflicts)
	}

	missing := make([]map[string]string, 0)
	for _, field := range merged.Fields {
		if field.Required && isEmptyValue(normalized[field.Key]) {
			missing = append(missing, map[string]string{
				"field": field.Label, "pointer": "/values/" + field.Key, "message": "不能为空",
			})
		}
	}
	if len(missing) > 0 {
		return fail(errWriter, *jsonOut, exitValidation, "VALIDATION_ERROR", "字段校验未通过", missing)
	}

	if *dryRun {
		if *jsonOut {
			return writeJSON(stdout, map[string]any{
				"ok": true, "dryRun": true, "templates": len(inputs), "fields": len(merged.Fields),
			})
		}
		fmt.Fprintf(stdout, "校验通过: %d 个模板，%d 个字段\n", len(inputs), len(merged.Fields))
		return exitOK
	}

	types := make(map[string]placeholder.Type, len(merged.Fields))
	for _, field := range merged.Fields {
		types[field.Key] = field.Type
	}
	options := docx.RenderOptions{Types: types}

	outputs := make([]struct {
		name string
		data []byte
	}, 0, len(inputs))
	leftovers := 0
	for _, input := range inputs {
		rendered, err := docx.RenderBytes(input.data, values, options)
		if err != nil {
			return fail(errWriter, *jsonOut, exitParse, "RENDER_ERROR", input.Input.Name+": "+err.Error(), nil)
		}
		base := strings.TrimSuffix(input.Input.Name, filepath.Ext(input.Input.Name))
		outputs = append(outputs, struct {
			name string
			data []byte
		}{name: base, data: rendered})
		if after, err := docx.AnalyzeBytes(rendered); err == nil {
			leftovers += after.Placeholders
		}
	}

	var final []byte
	if len(outputs) == 1 {
		final = outputs[0].data
	} else {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		used := map[string]bool{}
		for _, output := range outputs {
			w, err := zw.Create(uniqueName(output.name, used))
			if err != nil {
				return fail(errWriter, *jsonOut, exitIO, "ZIP_ERROR", err.Error(), nil)
			}
			if _, err := w.Write(output.data); err != nil {
				return fail(errWriter, *jsonOut, exitIO, "ZIP_ERROR", err.Error(), nil)
			}
		}
		if err := zw.Close(); err != nil {
			return fail(errWriter, *jsonOut, exitIO, "ZIP_ERROR", err.Error(), nil)
		}
		final = buf.Bytes()
	}

	if err := os.WriteFile(*outPath, final, 0o644); err != nil {
		return fail(errWriter, *jsonOut, exitIO, "IO_ERROR", err.Error(), nil)
	}

	if *jsonOut {
		return writeJSON(stdout, map[string]any{
			"ok": true, "out": *outPath, "bytes": len(final), "templates": len(outputs), "placeholdersLeft": leftovers,
		})
	}
	fmt.Fprintf(stdout, "已生成: %s (%d bytes)\n", *outPath, len(final))
	if leftovers > 0 {
		fmt.Fprintf(stdout, "提醒: 仍有 %d 处占位符未填充\n", leftovers)
	}
	return exitOK
}
