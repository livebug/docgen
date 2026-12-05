package server

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"docgen/internal/docx"
	"docgen/internal/merge"
	"docgen/internal/placeholder"
	"docgen/internal/version"
	webassets "docgen/web"
)

const (
	maxFileSize  = 20 << 20
	maxFiles     = 20
	maxBodyBytes = 64 << 20
)

type StoredTemplate struct {
	ID        string
	Name      string
	Bytes     []byte
	Scan      *docx.Result
	CreatedAt string
}

type Store struct {
	mu        sync.RWMutex
	templates map[string]*StoredTemplate
	order     []string
}

func NewStore() *Store {
	return &Store{templates: make(map[string]*StoredTemplate)}
}

type App struct {
	store *Store
	ui    fs.FS
}

func New() *App {
	sub, err := fs.Sub(webassets.Dist, "dist")
	if err != nil {
		panic(err)
	}
	return &App{store: NewStore(), ui: sub}
}

func (a *App) Run(port int) error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	srv := &http.Server{Addr: addr, Handler: a}
	fmt.Printf("docgen listening on http://%s\n", addr)
	return srv.ListenAndServe()
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	switch {
	case r.URL.Path == "/api/health":
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "service": "docgen", "version": version.Version, "templates": a.store.count(),
		})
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
		a.store.mu.RLock()
		list := make([]map[string]any, 0, len(a.store.order))
		for _, id := range a.store.order {
			if item := a.store.templates[id]; item != nil {
				list = append(list, publicTemplate(item))
			}
		}
		a.store.mu.RUnlock()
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
		item := &StoredTemplate{
			ID: newID(), Name: header.Filename, Bytes: data, Scan: scan,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		a.store.add(item)
		uploaded = append(uploaded, publicTemplate(item))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "templates": uploaded})
}

func (a *App) handleTemplate(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/templates/")
	id = path.Base(id)
	if id == "" || id == "." || id == "/" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "缺少模板 id", nil)
		return
	}
	switch r.Method {
	case http.MethodGet:
		item := a.store.get(id)
		if item == nil {
			writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "模板不存在或已过期", nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "template": publicTemplate(item)})
	case http.MethodDelete:
		if !a.store.delete(id) {
			writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", "模板不存在或已过期", nil)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "方法不支持", nil)
	}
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
	items, err := a.store.resolve(ids)
	if err != nil {
		writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", err.Error(), nil)
		return
	}
	merged := merge.Merge(toMergeInputs(items))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"templates": templateRefs(items),
		"fields":    merged.Fields,
		"warnings":  merged.Warnings,
		"conflicts": merged.Conflicts,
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
	items, err := a.store.resolve(ids)
	if err != nil {
		writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", err.Error(), nil)
		return
	}
	merged := merge.Merge(toMergeInputs(items))
	if len(merged.Conflicts) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "SCHEMA_CONFLICT", "多个模板的字段类型冲突，无法一起填写", merged.Conflicts)
		return
	}

	normalized := normalize(req.Values)
	missing := make([]map[string]string, 0)
	for _, field := range merged.Fields {
		if field.Required && isEmpty(normalized[field.Key]) {
			missing = append(missing, map[string]string{
				"field": field.Label, "pointer": "/values/" + field.Key, "message": "不能为空",
			})
		}
	}
	if len(missing) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "字段校验未通过", missing)
		return
	}

	types := make(map[string]placeholder.Type, len(merged.Fields))
	for _, field := range merged.Fields {
		types[field.Key] = field.Type
	}
	options := docx.RenderOptions{Types: types}

	if len(items) == 1 {
		out, err := docx.RenderBytes(items[0].Bytes, req.Values, options)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "RENDER_ERROR", err.Error(), nil)
			return
		}
		filename := strings.TrimSuffix(items[0].Name, path.Ext(items[0].Name)) + "_已填.docx"
		writeFile(w, out, filename, "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
		return
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	used := map[string]bool{}
	for _, item := range items {
		out, err := docx.RenderBytes(item.Bytes, req.Values, options)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "RENDER_ERROR", item.Name+": "+err.Error(), nil)
			return
		}
		base := strings.TrimSuffix(item.Name, path.Ext(item.Name))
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
	clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if clean == "." || clean == "" {
		a.writeIndex(w, r)
		return
	}
	if info, err := fs.Stat(a.ui, clean); err == nil && !info.IsDir() {
		if strings.HasPrefix(clean, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.FileServer(http.FS(a.ui)).ServeHTTP(w, r)
		return
	}
	a.writeIndex(w, r)
}

func (a *App) writeIndex(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(a.ui, "index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "UI_NOT_BUILT", "前端未构建，请先 npm run build:web", nil)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func publicTemplate(t *StoredTemplate) map[string]any {
	return map[string]any{
		"id": t.ID, "name": t.Name, "fieldCount": len(t.Scan.Fields),
		"placeholders": t.Scan.Placeholders, "fields": t.Scan.Fields,
		"warnings": t.Scan.Warnings, "createdAt": t.CreatedAt,
	}
}

func templateRefs(items []*StoredTemplate) []map[string]string {
	out := make([]map[string]string, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]string{"id": item.ID, "name": item.Name})
	}
	return out
}

func toMergeInputs(items []*StoredTemplate) []merge.Input {
	out := make([]merge.Input, 0, len(items))
	for _, item := range items {
		out = append(out, merge.Input{ID: item.ID, Name: item.Name, Scan: item.Scan})
	}
	return out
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
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	return decoder.Decode(target)
}

func writeFile(w http.ResponseWriter, data []byte, filename, contentType string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func newID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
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
	for i := 2; ; i++ {
		name := fmt.Sprintf("%s(%d).docx", strings.TrimSuffix(base, ".docx"), i)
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

// Store methods.

func (s *Store) add(item *StoredTemplate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.templates[item.ID] = item
	s.order = append([]string{item.ID}, s.order...)
}

func (s *Store) get(id string) *StoredTemplate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.templates[id]
}

func (s *Store) delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.templates[id]; !ok {
		return false
	}
	delete(s.templates, id)
	for i, existing := range s.order {
		if existing == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	return true
}

func (s *Store) resolve(ids []string) ([]*StoredTemplate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*StoredTemplate, 0, len(ids))
	for _, id := range ids {
		item := s.templates[id]
		if item == nil {
			return nil, fmt.Errorf("模板不存在或已过期：%s", id)
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Store) count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.templates)
}
