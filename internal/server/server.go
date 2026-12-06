package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"

	"docgen/internal/docs"
	"docgen/internal/docx"
	"docgen/internal/merge"
	"docgen/internal/placeholder"
	"docgen/internal/store"
	"docgen/internal/version"
	webassets "docgen/web"
)

const (
	maxFileSize  = 20 << 20
	maxFiles     = 20
	maxBodyBytes = 64 << 20
)

type App struct {
	store   *store.Store
	ui      fs.FS
	token   string
	catalog *docs.Catalog
}

func New(st *store.Store, token string) *App {
	catalog, _ := docs.Load()
	return &App{store: st, ui: webassets.Files, token: token, catalog: catalog}
}

func (a *App) Run(host string, port int) error {
	if host == "" {
		host = "127.0.0.1"
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	fmt.Printf("docgen web: http://%s\n", addr)
	if host != "127.0.0.1" && host != "localhost" {
		fmt.Printf("warning: 监听非本机地址 %s，请确认已设置 --token\n", host)
	}
	return http.ListenAndServe(addr, a)
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if a.token != "" && strings.HasPrefix(r.URL.Path, "/api/") &&
		r.URL.Path != "/api/health" && r.URL.Path != "/api/openapi.json" {
		if r.Header.Get("Authorization") != "Bearer "+a.token {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "需要访问 token", nil)
			return
		}
	}

	switch {
	case r.URL.Path == "/api/health":
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "service": "docgen", "version": version.Version, "templates": a.store.Count(),
		})
	case r.URL.Path == "/api/openapi.json":
		writeJSON(w, http.StatusOK, openAPISpec())
	case r.URL.Path == "/api/docs":
		a.handleDocsList(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/docs/"):
		a.handleDoc(w, r)
	case r.URL.Path == "/api/templates":
		a.handleTemplates(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/templates/"):
		a.handleTemplate(w, r)
	case r.URL.Path == "/api/schemas/merge":
		a.handleMerge(w, r)
	case r.URL.Path == "/api/renders":
		a.handleRender(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/"):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "接口不存在", nil)
	default:
		a.serveUI(w, r)
	}
}

func (a *App) handleTemplates(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		entries := a.store.List()
		list := make([]map[string]any, 0, len(entries))
		for _, entry := range entries {
			list = append(list, publicTemplate(entry))
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "templates": list})
	case http.MethodPost:
		a.handleUpload(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
	}
}

func (a *App) handleUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := r.ParseMultipartForm(maxBodyBytes); err != nil {
		writeError(w, http.StatusBadRequest, "UPLOAD_ERROR", "无法解析上传内容: "+err.Error(), nil)
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, "NO_FILE", "请上传至少一个 .docx 文件", nil)
		return
	}
	if len(files) > maxFiles {
		writeError(w, http.StatusRequestEntityTooLarge, "TOO_MANY_FILES", "一次最多 20 个文件", nil)
		return
	}

	uploaded := make([]map[string]any, 0, len(files))
	for _, header := range files {
		if !strings.HasSuffix(strings.ToLower(header.Filename), ".docx") {
			writeError(w, http.StatusUnprocessableEntity, "UNSUPPORTED_TYPE", "只支持 .docx："+header.Filename, nil)
			return
		}
		if header.Size > maxFileSize {
			writeError(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "文件超过 20 MB："+header.Filename, nil)
			return
		}
		f, err := header.Open()
		if err != nil {
			writeError(w, http.StatusBadRequest, "UPLOAD_ERROR", err.Error(), nil)
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
		f.Close()
		if err != nil {
			writeError(w, http.StatusBadRequest, "UPLOAD_ERROR", err.Error(), nil)
			return
		}
		if len(data) > maxFileSize {
			writeError(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "文件超过 20 MB："+header.Filename, nil)
			return
		}
		scan, err := docx.AnalyzeBytes(data)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "PARSE_ERROR", err.Error(), nil)
			return
		}
		entry, err := a.store.Add(header.Filename, data, scan)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "STORE_ERROR", err.Error(), nil)
			return
		}
		uploaded = append(uploaded, publicTemplate(entry))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "templates": uploaded})
}

func (a *App) handleTemplate(w http.ResponseWriter, r *http.Request) {
	id := path.Base(strings.TrimPrefix(r.URL.Path, "/api/templates/"))
	if id == "" || id == "." || id == "/" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "缺少模板 id", nil)
		return
	}
	switch r.Method {
	case http.MethodGet:
		entry, _, err := a.store.Get(id)
		if err != nil {
			writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "模板不存在", nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "template": publicTemplate(entry)})
	case http.MethodDelete:
		if err := a.store.Delete(id); err != nil {
			writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "模板不存在", nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
	}
}

type resolved struct {
	entry *store.Entry
	data  []byte
}

func (a *App) resolve(ids []string) ([]resolved, error) {
	out := make([]resolved, 0, len(ids))
	for _, id := range ids {
		entry, data, err := a.store.Get(id)
		if err != nil {
			return nil, fmt.Errorf("模板不存在：%s", id)
		}
		out = append(out, resolved{entry: entry, data: data})
	}
	return out, nil
}

type mergeRequest struct {
	TemplateIDs []string `json:"templateIds"`
}

func (a *App) handleMerge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
		return
	}
	var req mergeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error(), nil)
		return
	}
	ids := unique(req.TemplateIDs)
	if len(ids) == 0 {
		writeError(w, http.StatusBadRequest, "NO_TEMPLATE", "请选择至少一个模板", nil)
		return
	}
	items, err := a.resolve(ids)
	if err != nil {
		writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", err.Error(), nil)
		return
	}
	inputs := make([]merge.Input, 0, len(items))
	refs := make([]map[string]string, 0, len(items))
	for _, item := range items {
		inputs = append(inputs, merge.Input{ID: item.entry.ID, Name: item.entry.Name, Scan: item.entry.Scan})
		refs = append(refs, map[string]string{"id": item.entry.ID, "name": item.entry.Name})
	}
	merged := merge.Merge(inputs)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "templates": refs, "fields": merged.Fields,
		"warnings": merged.Warnings, "conflicts": merged.Conflicts,
	})
}

type renderRequest struct {
	TemplateID  string         `json:"templateId"`
	TemplateIDs []string       `json:"templateIds"`
	Values      map[string]any `json:"values"`
}

func (a *App) handleRender(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
		return
	}
	var req renderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error(), nil)
		return
	}
	ids := req.TemplateIDs
	if len(ids) == 0 && req.TemplateID != "" {
		ids = []string{req.TemplateID}
	}
	ids = unique(ids)
	if len(ids) == 0 {
		writeError(w, http.StatusBadRequest, "NO_TEMPLATE", "缺少 templateId", nil)
		return
	}
	if len(ids) > maxFiles {
		writeError(w, http.StatusRequestEntityTooLarge, "TOO_MANY_TEMPLATES", "一次最多渲染 20 个模板", nil)
		return
	}
	items, err := a.resolve(ids)
	if err != nil {
		writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", err.Error(), nil)
		return
	}

	inputs := make([]merge.Input, 0, len(items))
	for _, item := range items {
		inputs = append(inputs, merge.Input{ID: item.entry.ID, Name: item.entry.Name, Scan: item.entry.Scan})
	}
	merged := merge.Merge(inputs)
	if len(merged.Conflicts) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "SCHEMA_CONFLICT", "多个模板的字段类型冲突，无法一起填写", merged.Conflicts)
		return
	}
	normalized := normalize(req.Values)
	missing := make([]map[string]string, 0)
	for _, f := range merged.Fields {
		if f.Required && isEmpty(normalized[f.Key]) {
			missing = append(missing, map[string]string{"field": f.Label, "pointer": "/values/" + f.Key, "message": "不能为空"})
		}
	}
	if len(missing) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "字段校验未通过", missing)
		return
	}

	types := make(map[string]placeholder.Type, len(merged.Fields))
	for _, f := range merged.Fields {
		types[f.Key] = f.Type
	}
	options := docx.RenderOptions{Types: types}

	if len(items) == 1 {
		out, err := docx.RenderBytes(items[0].data, req.Values, options)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "RENDER_ERROR", err.Error(), nil)
			return
		}
		filename := strings.TrimSuffix(items[0].entry.Name, path.Ext(items[0].entry.Name)) + "_已填.docx"
		writeFile(w, out, filename, "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
		return
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	used := map[string]bool{}
	for _, item := range items {
		out, err := docx.RenderBytes(item.data, req.Values, options)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "RENDER_ERROR", item.entry.Name+": "+err.Error(), nil)
			return
		}
		base := strings.TrimSuffix(item.entry.Name, path.Ext(item.entry.Name))
		name := uniqueDocxName(base+"_已填.docx", used)
		entry, err := zw.Create(name)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "ZIP_ERROR", err.Error(), nil)
			return
		}
		if _, err := entry.Write(out); err != nil {
			writeError(w, http.StatusInternalServerError, "ZIP_ERROR", err.Error(), nil)
			return
		}
	}
	if err := zw.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "ZIP_ERROR", err.Error(), nil)
		return
	}
	writeFile(w, buf.Bytes(), fmt.Sprintf("批量填写_%d个模板.zip", len(items)), "application/zip")
}

func (a *App) serveUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	if info, err := fs.Stat(a.ui, name); err == nil && !info.IsDir() {
		http.FileServer(http.FS(a.ui)).ServeHTTP(w, r)
		return
	}
	// 单页应用兜底
	data, err := fs.ReadFile(a.ui, "index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "UI_MISSING", "web/index.html 缺失", nil)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func (a *App) handleDocsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
		return
	}
	if a.catalog == nil {
		writeError(w, http.StatusInternalServerError, "DOCS_ERROR", "文档未加载", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "docs": a.catalog.List()})
}

func (a *App) handleDoc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
		return
	}
	if a.catalog == nil {
		writeError(w, http.StatusInternalServerError, "DOCS_ERROR", "文档未加载", nil)
		return
	}
	id := path.Base(strings.TrimPrefix(r.URL.Path, "/api/docs/"))
	if id == "" || id == "." || id == "/" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "缺少文档 id", nil)
		return
	}
	doc, err := a.catalog.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "DOC_NOT_FOUND", "文档不存在", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "doc": doc})
}

func publicTemplate(e *store.Entry) map[string]any {
	return map[string]any{
		"id": e.ID, "name": e.Name, "fieldCount": len(e.Scan.Fields),
		"placeholders": e.Scan.Placeholders, "fields": e.Scan.Fields,
		"warnings": e.Scan.Warnings, "createdAt": e.CreatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string, details any) {
	writeJSON(w, status, map[string]any{"ok": false, "code": code, "message": message, "details": details})
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 32<<20)).Decode(target)
}

func writeFile(w http.ResponseWriter, data []byte, filename, contentType string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func unique(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func uniqueDocxName(base string, used map[string]bool) string {
	if !used[base] {
		used[base] = true
		return base
	}
	stem := strings.TrimSuffix(base, ".docx")
	for i := 2; ; i++ {
		name := fmt.Sprintf("%s(%d).docx", stem, i)
		if !used[name] {
			used[name] = true
			return name
		}
	}
}

func normalize(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[placeholder.NormalizeKey(key)] = value
	}
	return out
}

func isEmpty(value any) bool {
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
