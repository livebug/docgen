'use strict';

/* docgen Web —— 原生 JS，无构建、无框架。 */

const API_TOKEN = (() => {
  try {
    const fromURL = new URLSearchParams(location.search).get('token');
    if (fromURL) {
      localStorage.setItem('docgen.token', fromURL);
      return fromURL;
    }
    return localStorage.getItem('docgen.token') || '';
  } catch (_) {
    return '';
  }
})();

const $ = (sel, root = document) => root.querySelector(sel);
const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];

const ICONS = {
  logo: '<path d="M7 3.5h6.2L18 8.3V20.5H7z"/><path d="M13.2 3.5v4.8H18"/><path d="M9.5 12h6M9.5 15.5h4"/>',
  doc: '<path d="M7 3.5h6.5L18 8v12.5H7z"/><path d="M13.5 3.5V8H18"/><path d="M9.5 12h6M9.5 15.5h6"/>',
  upload: '<path d="M12 16V4.5"/><path d="m7.5 9 4.5-4.5L16.5 9"/><path d="M5 19.5h14"/>',
  bookmark: '<path d="M6.5 3.5h11v17l-5.5-4-5.5 4z"/>',
  list: '<path d="M9 6h10M9 12h10M9 18h10"/><path d="M4.5 6h.01M4.5 12h.01M4.5 18h.01"/>',
  text: '<path d="M5 6.5V5h14v1.5M12 5v14M9 19h6"/>',
  calendar: '<rect x="4" y="5.5" width="16" height="14" rx="2"/><path d="M8 3.5v4M16 3.5v4M4 10h16"/>',
  paragraph: '<path d="M5 6h14M5 10h14M5 14h9M5 18h9"/>',
  bold: '<path d="M7 4h6.5a4 4 0 0 1 0 8H7z"/><path d="M7 12h7.5a4 4 0 0 1 0 8H7z"/>',
  table: '<rect x="4" y="4.5" width="16" height="15" rx="2"/><path d="M4 9.5h16M9.5 9.5v10M4 15h16"/>',
  image: '<rect x="3.5" y="4.5" width="17" height="15" rx="2"/><circle cx="9" cy="10" r="1.6"/><path d="m5 18 5.5-5.5L15 17l2.5-2.5 2 2"/>',
  heading: '<path d="M6 5v14M18 5v14M6 12h12"/>',
  check: '<path d="m5 12 4.2 4.2L19 6.5"/>',
  chevron: '<path d="m9 5.5 6.5 6.5L9 18.5"/>',
  arrow: '<path d="M4.5 12h15"/><path d="m13.5 6 6 6-6 6"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  trash: '<path d="M5 7h14"/><path d="M9 7V5h6v2"/><path d="M7.5 7l.8 12h7.4l.8-12"/>',
  link: '<path d="M10 13.5a4 4 0 0 0 5.7 0l2.6-2.6a4 4 0 1 0-5.7-5.7L11.4 6.4"/><path d="M14 10.5a4 4 0 0 0-5.7 0l-2.6 2.6a4 4 0 1 0 5.7 5.7l1.2-1.2"/>',
  eraser: '<path d="m7 16 8.5-8.5a2.1 2.1 0 0 1 3 3L10 19H6z"/><path d="M12 19h8"/>',
  info: '<circle cx="12" cy="12" r="8.5"/><path d="M12 11v5M12 8h.01"/>',
  sparkle: '<path d="m12 4 1.8 4.2L18 10l-4.2 1.8L12 16l-1.8-4.2L6 10l4.2-1.8z"/><path d="M18.5 15.5l.7 1.6 1.6.7-1.6.7-.7 1.6-.7-1.6-1.6-.7 1.6-.7z"/>',
  alert: '<path d="M12 4 3.5 19h17z"/><path d="M12 10v4M12 16.5h.01"/>',
  spinner: '<path d="M12 3a9 9 0 1 0 9 9"/>',
  settings: '<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="7" cy="17" r="2"/>',
  terminal: '<path d="m5 7 5 5-5 5"/><path d="M12 17h7"/>'
};

function icon(name, cls = '') {
  return `<svg class="icon ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICONS[name] || ''}</svg>`;
}

const esc = (value) => String(value ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

const TYPE_LABEL = {
  string: '字符串', paragraph: '段落', richtext: '富文本', number: '数字', date: '日期',
  select: '单选', multiselect: '多选', bool: '布尔', list: '列表', table: '表格',
  image: '图片', heading: '标题'
};

const LARGE = new Set(['paragraph', 'richtext', 'list', 'table', 'image']);
const GROUP_ICON = {
  string: 'text', heading: 'heading', number: 'text', date: 'calendar', select: 'list',
  multiselect: 'list', bool: 'check', paragraph: 'paragraph', richtext: 'bold',
  list: 'list', table: 'table', image: 'image'
};

const state = {
  templates: [],
  selected: new Set(),
  active: null,
  routeKey: '',
  layout: 'tab',
  group: null,
  values: {},
  errors: new Set(),
  busy: false,
  layouts: {},
  layoutDraft: null,
  templateQuery: '',
  version: '',
  docsList: null,
  docsDoc: null,
  docsRaw: false,
  docsSearch: '',
  toastTimer: null
};

/* ---------------- API ---------------- */

async function request(url, options = {}) {
  const opts = { ...options };
  opts.headers = new Headers(options.headers || {});
  if (API_TOKEN) opts.headers.set('Authorization', 'Bearer ' + API_TOKEN);
  const res = await fetch(url, opts);
  if (!res.ok) {
    let message = `请求失败（HTTP ${res.status}）`;
    try {
      const body = await res.json();
      if (body && body.message) message = body.message;
      if (res.status === 401) message = '需要访问 token：在 URL 后加 ?token=...';
    } catch (_) { /* ignore */ }
    throw new Error(message);
  }
  return res;
}

async function getJSON(url, options) {
  const res = await request(url, options);
  return res.json();
}

async function loadTemplates() {
  const data = await getJSON('/api/templates');
  state.templates = data.templates || [];
  const ids = new Set(state.templates.map((t) => t.id));
  state.selected = new Set([...state.selected].filter((id) => ids.has(id)));
}

/* ---------------- 基础 UI ---------------- */

function toast(message) {
  const el = $('#toast');
  if (!el) return;
  el.textContent = message;
  el.classList.add('show');
  clearTimeout(state.toastTimer);
  state.toastTimer = setTimeout(() => el.classList.remove('show'), 2600);
}

function appbar() {
  $('#appbar').innerHTML = `
    <a class="brand" href="#" data-action="home"><span class="brand-mark">${icon('logo')}</span>docgen</a>
    <nav class="nav">
      <a href="#" data-action="home">模板库</a>
    </nav>
    <div class="appbar-right">
      <button class="top-link" data-action="docs-open">${icon('doc', 'icon-sm')}文档</button>
      <button class="top-link" data-action="help-ai">${icon('sparkle', 'icon-sm')}AI 接入</button>
      <button class="top-link" data-action="help-api">${icon('terminal', 'icon-sm')}接口</button>
      <span class="pill">Go 内核</span>
      <span class="status"><i></i>本地运行</span>
    </div>`;
}

function showModal(html) {
  $('#modal-root').innerHTML = `
    <div class="modal-backdrop" data-close-modal>
      <div class="modal" role="dialog" aria-modal="true">
        ${html}
      </div>
    </div>`;
}

function closeModal() {
  $('#modal-root').innerHTML = '';
}

function showConflicts(conflicts) {
  const rows = conflicts.map((c) => `
    <div class="conflict-item">
      <strong>${esc(c.label)}</strong>
      <ul>${c.types.map((t) => `<li>${esc(t.templateName)}<span class="chip">${esc(t.typeName)}</span></li>`).join('')}</ul>
    </div>`).join('');
  showModal(`
    <div class="modal-head">
      <h2>字段类型冲突</h2>
      <p>这些字段在不同模板里的类型不兼容，无法一起填写。</p>
    </div>
    <div class="modal-body"><div class="conflict-list">${rows}</div></div>
    <div class="modal-foot"><button class="btn btn-primary" data-close-modal>知道了</button></div>`);
}

function codeBlock(text) {
  return `<div class="code-block"><pre>${esc(text)}</pre><button type="button" class="copy-btn" data-copy="${esc(text)}">复制</button></div>`;
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    toast('已复制');
  } catch (_) {
    const area = document.createElement('textarea');
    area.value = text;
    document.body.appendChild(area);
    area.select();
    try { document.execCommand('copy'); toast('已复制'); } catch (_) { toast('复制失败'); }
    area.remove();
  }
}

function openAIHelp() {
  showModal(`
    <div class="modal-head">
      <h2>AI 接入</h2>
      <p>CLI-first：stdout 只输出 JSON，stderr 走日志；不需要 MCP。</p>
    </div>
    <div class="modal-body">
      <div class="help-step"><b>1. 发现字段</b>${codeBlock('docgen lint template.docx --json')}</div>
      <div class="help-step"><b>2. 取 values schema</b>${codeBlock('docgen schema --template template.docx')}</div>
      <div class="help-step"><b>3. 渲染</b>${codeBlock('docgen render --template template.docx --values values.json --out filled.docx --json')}</div>
      <div class="help-step"><b>4. 只校验</b>${codeBlock('docgen render --template template.docx --values values.json --dry-run')}</div>
      <p class="help-link">完整说明：<a href="https://github.com/livebug/docgen/blob/main/docs/ai-integration.md" target="_blank" rel="noreferrer">AI 接入说明</a> · <a href="https://github.com/livebug/docgen/blob/main/docs/api.md" target="_blank" rel="noreferrer">接口文档</a></p>
    </div>
    <div class="modal-foot"><button class="btn btn-primary" data-close-modal>关闭</button></div>`);
}

function openAPIHelp() {
  showModal(`
    <div class="modal-head">
      <h2>HTTP 接口</h2>
      <p>单端口同时提供 Web 与 API；完整 OpenAPI 3.1 可直接导入。</p>
    </div>
    <div class="modal-body">
      <div class="api-list">
        <div><code>GET /api/health</code><span>健康检查</span></div>
        <div><code>GET/POST /api/templates</code><span>列表 / 上传</span></div>
        <div><code>GET/DELETE /api/templates/{id}</code><span>详情 / 删除</span></div>
        <div><code>POST /api/schemas/merge</code><span>多模板字段合并</span></div>
        <div><code>POST /api/renders</code><span>单模板 docx / 批量 zip</span></div>
        <div><code>GET /api/openapi.json</code><span>OpenAPI 3.1</span></div>
      </div>
      <div class="help-step"><b>上传</b>${codeBlock('curl -X POST http://127.0.0.1:8787/api/templates -F "files=@template.docx"')}</div>
      <div class="help-step"><b>渲染</b>${codeBlock('curl -X POST http://127.0.0.1:8787/api/renders -H "Content-Type: application/json" -d @request.json -o out.docx')}</div>
      <p class="help-link"><a href="/api/openapi.json" target="_blank" rel="noreferrer">打开 OpenAPI JSON</a> · <a href="https://github.com/livebug/docgen/blob/main/docs/api.md" target="_blank" rel="noreferrer">接口说明</a></p>
    </div>
    <div class="modal-foot"><button class="btn btn-primary" data-close-modal>关闭</button></div>`);
}

async function openDocs() {
  if (!state.docsList) {
    try {
      const data = await getJSON('/api/docs');
      state.docsList = data.docs || [];
    } catch (err) {
      toast(err.message);
      return;
    }
  }
  renderDocsOverlay();
  if (!state.docsDoc && state.docsList.length) {
    loadDoc(state.docsList[0].id);
  }
}

function closeDocs() {
  $('#docs-root').innerHTML = '';
}

function docsGroups() {
  const groups = [];
  const map = new Map();
  for (const doc of state.docsList || []) {
    if (!map.has(doc.group)) {
      map.set(doc.group, []);
      groups.push(doc.group);
    }
    map.get(doc.group).push(doc);
  }
  return groups.map((name) => ({ name, docs: map.get(name) }));
}

function docsNavHTML() {
  const q = state.docsSearch.trim().toLowerCase();
  const groups = docsGroups();
  return groups.map((group) => {
    const docs = group.docs.filter((d) => !q || d.title.toLowerCase().includes(q) || d.path.toLowerCase().includes(q));
    if (!docs.length) return '';
    return `<div class="docs-group"><p>${esc(group.name)}</p>${docs.map((d) => `
      <button class="docs-item ${state.docsDoc && state.docsDoc.id === d.id ? 'active' : ''}" data-doc-id="${esc(d.id)}">
        <span>${esc(d.title)}</span><small>${esc(d.path)}</small>
      </button>`).join('')}</div>`;
  }).join('') || `<p class="docs-empty">没有匹配文档</p>`;
}

function refreshDocsNav() {
  const nav = document.querySelector('#docs-root .docs-nav-list');
  if (nav) nav.innerHTML = docsNavHTML();
}

function renderDocsOverlay() {
  const list = state.docsList || [];
  const doc = state.docsDoc;
  const article = doc ? `
    <div class="docs-article-head">
      <div>
        <h1>${esc(doc.title)}</h1>
        <p>${esc(doc.path)} · 内嵌离线文档</p>
      </div>
      <button class="btn btn-ghost" data-action="docs-raw">${state.docsRaw ? '渲染视图' : 'Markdown 源码'}</button>
    </div>
    ${state.docsRaw
      ? `<pre class="docs-raw">${esc(doc.markdown)}</pre>`
      : `<div class="markdown">${doc.html}</div>`}` : `
    <div class="docs-empty-article">
      <div class="empty-icon">${icon('doc')}</div>
      <h2>项目文档</h2>
      <p>从左侧选择文档，内容直接显示在这里，不跳转外部链接。</p>
    </div>`;

  $('#docs-root').innerHTML = `<div class="docs-overlay">
    <div class="docs-top">
      <div class="docs-brand"><span class="brand-mark">${icon('doc')}</span><div><b>项目文档</b><span>${list.length} 篇 · 编译进二进制 · 离线可读</span></div></div>
      <div class="docs-top-actions">
        <button class="btn btn-quiet" data-action="docs-close">关闭</button>
      </div>
    </div>
    <div class="docs-body">
      <aside class="docs-nav">
        <div class="docs-search"><input class="input" type="search" data-docs-search value="${esc(state.docsSearch)}" placeholder="搜索文档…" /></div>
        <div class="docs-nav-list">${docsNavHTML()}</div>
      </aside>
      <article class="docs-article">${article}</article>
    </div>
  </div>`;
}

async function loadDoc(id) {
  try {
    const data = await getJSON('/api/docs/' + encodeURIComponent(id));
    state.docsDoc = data.doc;
    state.docsRaw = false;
    renderDocsOverlay();
  } catch (err) {
    toast(err.message);
  }
}

function handleDocsLink(href) {
  if (!href || href.startsWith('#')) return;
  if (/^https?:/i.test(href)) {
    toast('离线文档：外部链接不会打开');
    return;
  }
  if (/\.pdf($|[?#])/i.test(href)) {
    toast('PDF 不在内嵌 Markdown 文档中');
    return;
  }
  const base = (state.docsDoc && state.docsDoc.path) || 'README.md';
  let target = href;
  try {
    target = decodeURIComponent(new URL(href, 'http://local/' + base).pathname.replace(/^\/+/, ''));
  } catch (_) { /* keep href */ }
  const match = (state.docsList || []).find((d) => d.path === target);
  if (match) {
    loadDoc(match.id);
  } else {
    toast('文档未收录：' + target);
  }
}

/* ---------------- 模板库 ---------------- */

function sidebarRow(t) {
  const checked = state.selected.has(t.id);
  const active = state.active && !state.active.batchIds && state.active.id === t.id;
  return `<div class="tpl-row ${active ? 'active' : ''}" data-open="${esc(t.id)}">
    <input class="tpl-check" type="checkbox" data-select="${esc(t.id)}" ${checked ? 'checked' : ''} aria-label="选择 ${esc(t.name)}" />
    <div class="tpl-main">
      <b title="${esc(t.name)}">${esc(t.name)}</b>
      <span>${t.fieldCount} 字段 · ${t.placeholders} 占位符</span>
    </div>
    <button class="icon-btn danger tpl-del" data-action="delete" data-id="${esc(t.id)}" title="删除模板">${icon('trash', 'icon-sm')}</button>
  </div>`;
}

function filteredTemplates() {
  const q = state.templateQuery.trim().toLowerCase();
  if (!q) return state.templates;
  return state.templates.filter((t) => t.name.toLowerCase().includes(q));
}

function refreshSidebarList() {
  const list = document.querySelector('.sidebar-list');
  if (!list) return;
  const visible = filteredTemplates();
  list.innerHTML = visible.length
    ? visible.map(sidebarRow).join('')
    : `<div class="sidebar-empty"><b>没有匹配的模板</b><span>换个关键词试试</span></div>`;
  const count = document.querySelector('.sidebar-head .count-pill');
  if (count) count.textContent = state.templateQuery.trim() ? `${visible.length}/${state.templates.length}` : `${state.templates.length}`;
}

function sidebarHTML() {
  const n = state.templates.length;
  const visible = filteredTemplates();
  const selected = state.selected.size;
  return `<div class="sidebar-inner">
    <div class="sidebar-head">
      <div><h2>模板</h2><span class="count-pill">${state.templateQuery.trim() ? `${visible.length}/${n}` : n}</span></div>
      <button class="btn btn-primary" data-action="upload">${icon('plus', 'icon-sm')}上传</button>
    </div>
    <div class="sidebar-drop" data-action="upload" role="button" tabindex="0">
      ${icon('upload', 'icon-sm')} 拖拽 .docx 到这里，或点击上传
    </div>
    <input id="file-input" type="file" accept=".docx" multiple hidden />
    <div class="sidebar-search"><input class="input" type="search" data-template-search value="${esc(state.templateQuery)}" placeholder="搜索模板…" autocomplete="off" /></div>
    <div class="sidebar-list">
      ${n ? (visible.length ? visible.map(sidebarRow).join('') : `<div class="sidebar-empty"><b>没有匹配的模板</b><span>换个关键词试试</span></div>`) : `<div class="sidebar-empty">
        <div class="empty-icon" style="width:40px;height:40px;border-radius:10px">${icon('doc', 'icon-sm')}</div>
        <b>还没有模板</b><span>上传一份带占位符的 .docx</span>
      </div>`}
    </div>
    <div class="sidebar-foot">
      <div class="sidebar-tools">
        <span>${n} 个模板${state.version ? ` · v${state.version}` : ''}</span>
        ${visible.length > 1 ? `<button class="link-btn" data-action="select-all">${visible.every((t) => state.selected.has(t.id)) ? '取消全选' : '全选'}</button>` : ''}
      </div>
      ${selected >= 2 ? `<div class="batch-box">
        <div><b>已选 ${selected} 个</b><span>同名字段合并，右侧一次填写</span></div>
        <div class="batch-actions">
          <button class="link-btn" data-action="clear-selection">清空</button>
          <button class="btn btn-primary" data-action="batch">批量填写</button>
        </div>
      </div>` : ''}
      <p class="sidebar-hint">${selected === 1 ? '已选 1 个模板，右侧为当前表单' : '点击模板，右侧直接填写；不需要跳转'}</p>
    </div>
  </div>`;
}

function emptyMainHTML() {
  return `<div class="empty-workspace">
    <div class="empty-icon">${icon('doc')}</div>
    <h1>选择一个模板开始</h1>
    <p>左侧选择模板后，表单会直接出现在这里；上传、填写、生成全部在同一页完成。</p>
    <div class="quick-cards">
      <button class="quick-card" data-action="upload">
        <span class="quick-icon">${icon('upload')}</span>
        <b>上传模板</b><span>拖拽或选择 .docx</span>
      </button>
      <button class="quick-card" data-action="help-ai">
        <span class="quick-icon">${icon('sparkle')}</span>
        <b>AI 接入</b><span>CLI / JSON 调用</span>
      </button>
      <button class="quick-card" data-action="help-api">
        <span class="quick-icon">${icon('terminal')}</span>
        <b>HTTP 接口</b><span>OpenAPI / curl</span>
      </button>
    </div>
  </div>`;
}

function renderWorkspace() {
  appbar();
  const main = state.active ? formMainHTML() : emptyMainHTML();
  $('#app').innerHTML = `<div class="workspace"><aside class="sidebar">${sidebarHTML()}</aside><section class="main-pane">${main}</section></div>`;
}

function renderTemplates() {
  renderWorkspace();
}

/* ---------------- 表单 ---------------- */

function buildGroups(fields) {
  const groups = [];
  const small = fields.filter((f) => !LARGE.has(f.type));
  if (small.length) groups.push({ id: 'base', name: '基本信息', fields: small });
  fields.filter((f) => LARGE.has(f.type)).forEach((f) => groups.push({ id: 'f_' + f.key, name: f.label, fields: [f] }));
  return groups;
}

function defaultLayout(fields) {
  const groups = [];
  const small = fields.filter((f) => !LARGE.has(f.type));
  if (small.length) groups.push({ id: 'base', name: '基本信息', fields: small });
  fields.filter((f) => LARGE.has(f.type)).forEach((f) => groups.push({ id: 'g_' + f.key, name: f.label, fields: [f] }));
  return groups;
}

function storageKey(id) {
  return 'docgen.layout.' + id;
}

function loadLayout(id) {
  try {
    const raw = localStorage.getItem(storageKey(id));
    return raw ? JSON.parse(raw) : null;
  } catch (_) {
    return null;
  }
}

function normalizeLayout(layout, fields) {
  if (!layout || !Array.isArray(layout.groups)) return defaultLayout(fields);
  const byKey = new Map(fields.map((f) => [f.key, f]));
  const used = new Set();
  const groups = [];
  for (const raw of layout.groups) {
    if (!raw || !Array.isArray(raw.fields)) continue;
    const groupFields = [];
    for (const key of raw.fields) {
      const field = byKey.get(key);
      if (!field || used.has(key)) continue;
      used.add(key);
      groupFields.push(field);
    }
    groups.push({ id: raw.id || ('g_' + groups.length), name: raw.name || '分组', fields: groupFields });
  }
  if (!groups.length) groups.push({ id: 'base', name: '基本信息', fields: [] });
  const remaining = fields.filter((f) => !used.has(f.key));
  if (remaining.length) groups[0].fields.push(...remaining);
  return groups;
}

function groupsFor(active) {
  if (!active || active.id === 'batch') return defaultLayout(active ? active.fields : []);
  if (!(active.id in state.layouts)) state.layouts[active.id] = loadLayout(active.id);
  const custom = state.layouts[active.id];
  return custom ? normalizeLayout(custom, active.fields) : defaultLayout(active.fields);
}

function openLayoutSettings() {
  const active = state.active;
  if (!active || active.id === 'batch') return;
  const groups = groupsFor(active);
  state.layoutDraft = groups.map((g) => ({ id: g.id, name: g.name, fields: g.fields.map((f) => f.key) }));
  renderLayoutModal();
}

function renderLayoutModal() {
  const active = state.active;
  if (!active || !state.layoutDraft) return;
  const draft = state.layoutDraft;
  const byKey = new Map(active.fields.map((f) => [f.key, f]));
  const groupOptions = (selected) => draft.map((g, i) => `<option value="${i}" ${i === selected ? 'selected' : ''}>${esc(g.name || '未命名分组')}</option>`).join('');
  const rows = draft.map((group, gi) => {
    const fields = group.fields.map((key) => {
      const field = byKey.get(key);
      if (!field) return '';
      return `<div class="layout-field-row">
        <span class="layout-field-name">${esc(field.label)}${field.required ? ' <b class="req">*</b>' : ''}</span>
        <span class="chip">${TYPE_LABEL[field.type] || field.type}</span>
        <select class="select layout-move" data-layout-move="${esc(key)}">${groupOptions(gi)}</select>
      </div>`;
    }).join('');
    return `<div class="layout-group">
      <div class="layout-group-head">
        <input class="input layout-name" data-layout-name="${gi}" value="${esc(group.name)}" />
        <button type="button" class="icon-btn" data-action="layout-up" data-index="${gi}" title="上移">↑</button>
        <button type="button" class="icon-btn" data-action="layout-down" data-index="${gi}" title="下移">↓</button>
        <button type="button" class="icon-btn danger" data-action="layout-del" data-index="${gi}" title="删除分组">${icon('trash', 'icon-sm')}</button>
      </div>
      <div class="layout-fields">${fields || '<p class="muted small">暂无字段</p>'}</div>
    </div>`;
  }).join('');
  showModal(`
    <div class="modal-head">
      <h2>分组设置</h2>
      <p>改名、排序，或把字段移动到其他分组；保存后只影响当前浏览器。</p>
    </div>
    <div class="modal-body">
      <div class="layout-editor">${rows}</div>
      <div style="margin-top:12px"><button class="btn btn-ghost" data-action="layout-add">${icon('plus', 'icon-sm')}新建分组</button></div>
    </div>
    <div class="modal-foot">
      <button class="btn btn-quiet" data-action="layout-reset">恢复默认</button>
      <button class="btn btn-quiet" data-close-modal>取消</button>
      <button class="btn btn-primary" data-action="layout-save">保存</button>
    </div>`);
}

function saveLayout() {
  const active = state.active;
  if (!active || !state.layoutDraft) return;
  const layout = { groups: state.layoutDraft.map((g) => ({ id: g.id, name: g.name, fields: g.fields.slice() })) };
  state.layouts[active.id] = layout;
  try { localStorage.setItem(storageKey(active.id), JSON.stringify(layout)); } catch (_) { /* ignore */ }
  state.layoutDraft = null;
  closeModal();
  renderForm();
}

function isFilled(field, value) {
  if (field.type === 'richtext') {
    const div = document.createElement('div');
    div.innerHTML = String(value || '');
    return (div.textContent || '').trim().length > 0;
  }
  if (field.type === 'list') return Array.isArray(value) && value.some((v) => String(v || '').trim());
  if (field.type === 'bool') return value === true;
  if (field.type === 'table') {
    if (!value || typeof value !== 'object' || !Array.isArray(value.rows)) return false;
    return value.rows.some((row) => Array.isArray(row) && row.some((cell) => String(cell || '').trim()));
  }
  if (field.type === 'image') {
    if (!value) return false;
    if (typeof value === 'string') return value.trim().length > 0;
    return typeof value.data === 'string' && value.data.trim().length > 0;
  }
  return String(value ?? '').trim().length > 0;
}

function initValues(fields) {
  const values = {};
  for (const f of fields) {
    if (f.type === 'list') values[f.key] = [''];
    else if (f.type === 'bool') values[f.key] = false;
    else if (f.type === 'table') values[f.key] = { columns: ['列 1', '列 2'], rows: [['', '']] };
    else if (f.type === 'image') values[f.key] = null;
    else values[f.key] = '';
  }
  return values;
}

function fieldControl(field, value) {
  const key = esc(field.key);
  const id = 'fld_' + field.key;
  const invalid = state.errors.has(field.key);

  if (field.type === 'richtext') {
    return `<div class="rte">
      <div class="rte-toolbar">
        <button type="button" data-cmd="bold" title="加粗">B</button>
        <button type="button" data-cmd="italic" title="斜体" style="font-style:italic">I</button>
        <button type="button" data-cmd="underline" title="下划线" style="text-decoration:underline">U</button>
        <span class="sep"></span>
        <button type="button" data-cmd="insertUnorderedList" title="项目符号">${icon('list', 'icon-sm')}</button>
        <button type="button" data-cmd="createLink" title="链接">${icon('link', 'icon-sm')}</button>
        <span class="sep"></span>
        <button type="button" data-cmd="removeFormat" title="清除格式">${icon('eraser', 'icon-sm')}</button>
      </div>
      <div class="rte-area" id="${esc(id)}" contenteditable="true" data-rich="${key}"
           data-placeholder="输入背景、说明等带格式内容…">${value || ''}</div>
    </div>`;
  }

  if (field.type === 'paragraph') {
    return `<textarea class="textarea" id="${esc(id)}" rows="5" data-field="${key}" placeholder="请输入…">${esc(value ?? '')}</textarea>`;
  }

  if (field.type === 'list') {
    const items = Array.isArray(value) && value.length ? value : [''];
    return `<div class="list-editor">
      ${items.map((item, i) => `
        <div class="list-row">
          <span class="drag-dots">⋮⋮</span>
          <input class="input" data-list="${key}" data-index="${i}" value="${esc(item)}" placeholder="第 ${i + 1} 条" />
          <button type="button" class="icon-btn danger" data-action="del-list" data-key="${key}" data-index="${i}" title="删除">${icon('trash', 'icon-sm')}</button>
        </div>`).join('')}
      <div><button type="button" class="btn btn-ghost" data-action="add-list" data-key="${key}">${icon('plus', 'icon-sm')}添加条目</button></div>
    </div>`;
  }

  if (field.type === 'table') {
    return tableEditor(key, state.values[field.key]);
  }

  if (field.type === 'image') {
    return imageEditor(key, state.values[field.key]);
  }

  if (field.type === 'bool') {
    return `<label class="checkbox" style="display:flex;align-items:center;gap:8px;height:42px">
      <input type="checkbox" id="${esc(id)}" data-field="${key}" ${value === true ? 'checked' : ''} style="width:16px;height:16px;accent-color:var(--accent)" />
      <span>是</span>
    </label>`;
  }

  if (field.type === 'date') {
    return `<input class="input" id="${esc(id)}" type="date" data-field="${key}" value="${esc(value ?? '')}" />`;
  }

  if (field.type === 'number') {
    return `<input class="input" id="${esc(id)}" type="number" data-field="${key}" value="${esc(value ?? '')}" placeholder="请输入数字" />`;
  }

  return `<input class="input" id="${esc(id)}" data-field="${key}" value="${esc(value ?? '')}" placeholder="请输入…" autocomplete="off" />`;
}

function tableEditor(key, value) {
  let tv = value;
  if (!tv || typeof tv !== 'object' || !Array.isArray(tv.columns)) {
    tv = { columns: ['列 1', '列 2'], rows: [['', '']] };
    state.values[key] = tv;
  }
  const cols = tv.columns.length ? tv.columns : ['列 1'];
  const rows = Array.isArray(tv.rows) && tv.rows.length ? tv.rows : [cols.map(() => '')];
  tv.rows = rows;
  while (tv.rows.some((r) => !Array.isArray(r))) tv.rows = tv.rows.map((r) => (Array.isArray(r) ? r : []));
  for (const row of tv.rows) while (row.length < cols.length) row.push('');
  const head = cols.map((col, i) => `
    <th><input data-table-head data-key="${key}" data-index="${i}" value="${esc(col)}" /></th>`).join('');
  const body = tv.rows.map((row, ri) => `<tr>
    ${cols.map((_, ci) => `<td><input data-table-cell data-key="${key}" data-row="${ri}" data-col="${ci}" value="${esc(row[ci] ?? '')}" placeholder=" " /></td>`).join('')}
    <td class="row-action"><button type="button" class="icon-btn danger" data-action="del-table-row" data-key="${key}" data-index="${ri}" title="删除行">${icon('trash', 'icon-sm')}</button></td>
  </tr>`).join('');
  return `<div class="table-editor">
    <div class="table-toolbar">
      <span class="muted">${cols.length} 列 × ${tv.rows.length} 行</span>
      <button type="button" class="btn btn-ghost" data-action="add-table-row" data-key="${key}">${icon('plus', 'icon-sm')}行</button>
      <button type="button" class="btn btn-ghost" data-action="add-table-col" data-key="${key}">${icon('plus', 'icon-sm')}列</button>
      <button type="button" class="btn btn-quiet" data-action="del-table-col" data-key="${key}">删末列</button>
    </div>
    <div class="table-scroll"><table class="data-table">
      <thead><tr>${head}<th class="row-action"></th></tr></thead>
      <tbody>${body}</tbody>
    </table></div>
  </div>`;
}

function imageSource(value) {
  if (!value) return '';
  if (typeof value === 'string') return value;
  return typeof value.data === 'string' ? value.data : '';
}

function imageEditor(key, value) {
  const src = imageSource(value);
  const name = value && typeof value === 'object' && value.name ? value.name : '';
  if (src) {
    return `<div class="image-editor has-image" data-image-editor="${key}">
      <input type="file" accept="image/png,image/jpeg,image/gif" data-image-input="${key}" hidden />
      <div class="image-preview">
        <img src="${esc(src)}" alt="图片预览" />
        <div class="image-meta"><b>${esc(name || '已选择图片')}</b><span>PNG / JPEG / GIF</span></div>
      </div>
      <div class="image-actions">
        <button type="button" class="btn btn-ghost" data-action="choose-image" data-key="${key}">${icon('upload', 'icon-sm')}更换</button>
        <button type="button" class="btn btn-quiet" data-action="clear-image" data-key="${key}">移除</button>
      </div>
    </div>`;
  }
  return `<div class="image-editor" data-image-editor="${key}">
    <input type="file" accept="image/png,image/jpeg,image/gif" data-image-input="${key}" hidden />
    <div class="image-empty">
      <span class="dropzone-icon">${icon('image')}</span>
      <div><strong>选择一张图片</strong><p class="muted small" style="margin:2px 0 0">PNG / JPEG / GIF，≤ 20 MB</p></div>
    </div>
    <div class="image-actions"><button type="button" class="btn btn-ghost" data-action="choose-image" data-key="${key}">${icon('upload', 'icon-sm')}选择图片</button></div>
  </div>`;
}

function fieldHTML(field) {
  const invalid = state.errors.has(field.key);
  const hint = field.type === 'richtext' ? '支持加粗、列表、链接'
    : field.type === 'paragraph' ? '换行会拆成段落'
    : field.type === 'date' ? '输出：YYYY年M月D日' : '';
  return `<div class="field ${invalid ? 'invalid' : ''}" data-field-wrap="${esc(field.key)}">
    <label for="fld_${esc(field.key)}">${esc(field.label)}${field.required ? ' <span class="req">*</span>' : ''}${hint ? `<span class="hint">${hint}</span>` : ''}</label>
    ${fieldControl(field, state.values[field.key])}
    <p class="field-error">请填写「${esc(field.label)}」</p>
  </div>`;
}

function groupCount(group) {
  const req = group.fields.filter((f) => f.required);
  const done = req.filter((f) => isFilled(f, state.values[f.key])).length;
  return { done, total: req.length };
}

function formMainHTML() {
  const active = state.active;
  if (!active) return;
  const groups = groupsFor(active);
  if (!state.group || !groups.some((g) => g.id === state.group)) state.group = groups[0] && groups[0].id;
  const group = groups.find((g) => g.id === state.group) || groups[0];
  const required = active.fields.filter((f) => f.required);
  const done = required.filter((f) => isFilled(f, state.values[f.key])).length;
  const pct = required.length ? Math.round((done / required.length) * 100) : 100;
  const isBatch = !!(active.batchIds && active.batchIds.length > 1);
  const title = isBatch ? '批量填写' : active.name.replace(/\.docx$/i, '');
  const badge = isBatch ? `${active.batchIds.length} 个模板` : '.docx';

  const panel = group ? `
    <div class="panel">
      <div class="panel-head">
        <div>
          <h2>${esc(group.name)}</h2>
          <p>${group.fields.filter((f) => f.required).length} 个必填项 · 共 ${group.fields.length} 个字段</p>
        </div>
        <span class="chip">${TYPE_LABEL[group.fields[0] && group.fields[0].type] || ''}</span>
      </div>
      ${group.fields.map(fieldHTML).join('')}
      ${groups[groups.length - 1].id !== group.id ? `<div class="panel-foot"><button class="btn btn-ghost" data-action="next-group">下一组 ${icon('arrow', 'icon-sm')}</button></div>` : ''}
    </div>` : '';

  const tabHTML = groups.map((g) => {
    const count = groupCount(g);
    return `<button class="tab-item ${g.id === (group && group.id) ? 'active' : ''}" data-action="tab" data-group="${esc(g.id)}">
      <span class="tab-icon">${icon(GROUP_ICON[g.fields[0] && g.fields[0].type] || 'text', 'icon-sm')}</span>
      <span class="tab-name">${esc(g.name)}</span>
      <span class="tab-count ${count.done === count.total ? 'done' : ''}" data-count="${esc(g.id)}">${count.done}/${count.total}</span>
    </button>`;
  }).join('');

  const longHTML = groups.map((g) => {
    const count = groupCount(g);
    return `<section class="long-section" id="sec_${esc(g.id)}">
      <div class="long-head">
        <div><h2>${esc(g.name)}</h2><p>${count.total ? `${count.done}/${count.total} 个必填已完成` : '全部选填'}</p></div>
        <span class="chip">${g.fields.length} 个字段</span>
      </div>
      ${g.fields.map(fieldHTML).join('')}
    </section>`;
  }).join('');

  const navHTML = groups.map((g) => `<a href="#sec_${esc(g.id)}" data-anchor="${esc(g.id)}">${esc(g.name)}<span>${g.fields.length}</span></a>`).join('');

  return `
    <div class="form-page">
      <div class="form-head">
        <div>
          <div class="title-line">
            <h1>${esc(title)}</h1>
            <span class="badge">${esc(badge)}</span>
            <span class="badge badge-soft">${active.fields.length} 个字段</span>
          </div>
          <p class="meta">${isBatch ? `同名字段已合并 · 生成 ${active.batchIds.length} 份文档并打包 zip` : `${active.placeholders} 处占位符 · 结构解析完成 · ${(active.warnings || []).length} 条警告`}</p>
        </div>
        <div class="head-right">
          ${isBatch ? '' : `<button class="btn btn-ghost" data-action="layout-settings">${icon('settings', 'icon-sm')}分组</button>`}
          <div class="segmented">
            <button class="${state.layout === 'tab' ? 'active' : ''}" data-action="layout" data-layout="tab">${icon('bookmark', 'icon-sm')}书签 Tab</button>
            <button class="${state.layout === 'long' ? 'active' : ''}" data-action="layout" data-layout="long">${icon('list', 'icon-sm')}单页长表单</button>
          </div>
          <div class="progress">
            <span data-progress-text>已完成 ${done}/${required.length}</span>
            <div class="progress-bar"><i data-progress-bar style="width:${pct}%"></i></div>
          </div>
        </div>
      </div>

      <div class="banner">${icon('info', 'icon-sm')}${isBatch ? `正在一起填写 ${active.batchIds.length} 个模板：同名字段只填一次，生成后打包为 zip。` : '字段来自真实解析；富文本按受控子集回填（加粗/斜体/下划线/颜色/列表/链接）。'}</div>

      ${state.layout === 'tab'
        ? `<div class="form-shell"><aside class="tab-rail">${tabHTML}</aside>${panel}</div>`
        : `<div class="long-shell"><div class="long-main">${longHTML}</div><aside class="long-nav"><p class="nav-title">分组导航</p>${navHTML}</aside></div>`}
    </div>
    <footer class="actionbar">
      <div class="actionbar-inner">
        <span class="autosave">${icon('check', 'icon-sm')}本地渲染 · 文件不上传</span>
        <span class="spacer"></span>
        <button class="btn btn-quiet" data-action="back">关闭</button>
        <button class="btn btn-primary" data-action="submit" ${state.busy ? 'disabled' : ''}>
          ${icon(state.busy ? 'spinner' : 'sparkle', state.busy ? 'spin' : '')}${state.busy ? '生成中…' : '生成文档'}
        </button>
      </div>
    </footer>`;
}

function renderForm() {
  const pane = document.querySelector('.main-pane');
  if (!pane) {
    renderWorkspace();
    return;
  }
  pane.innerHTML = state.active ? formMainHTML() : emptyMainHTML();
}

function refreshProgress() {
  const active = state.active;
  if (!active) return;
  const required = active.fields.filter((f) => f.required);
  const done = required.filter((f) => isFilled(f, state.values[f.key])).length;
  const pct = required.length ? Math.round((done / required.length) * 100) : 100;
  const text = $('[data-progress-text]');
  if (text) text.textContent = `已完成 ${done}/${required.length}`;
  const bar = $('[data-progress-bar]');
  if (bar) bar.style.width = pct + '%';
  for (const group of groupsFor(active)) {
    const count = groupCount(group);
    const el = document.querySelector(`[data-count="${group.id}"]`);
    if (!el) continue;
    el.textContent = `${count.done}/${count.total}`;
    el.classList.toggle('done', count.done === count.total);
  }
}

/* ---------------- 事件 ---------------- */

function readFileInputs(files) {
  if (!files || !files.length) return;
  uploadFiles([...files]);
}

async function uploadFiles(files) {
  const valid = files.filter((f) => f.name.toLowerCase().endsWith('.docx'));
  if (!valid.length) {
    toast('请选择 .docx 文件');
    return;
  }
  const form = new FormData();
  for (const file of valid) form.append('files', file);
  try {
    const data = await getJSON('/api/templates', { method: 'POST', body: form });
    toast(`已解析 ${data.templates.length} 个模板`);
    await loadTemplates();
    if (!state.active && state.templates.length) {
      activateTemplate(state.templates[0].id);
      return;
    }
    renderWorkspace();
  } catch (err) {
    toast(err.message);
  }
}

async function deleteTemplate(id) {
  if (!confirm('删除这个模板？')) return;
  try {
    await request(`/api/templates/${encodeURIComponent(id)}`, { method: 'DELETE' });
    state.selected.delete(id);
    toast('已删除');
    if (state.active && (state.active.id === id || (state.active.batchIds || []).includes(id))) {
      state.active = null;
    }
    await loadTemplates();
    if (!state.active && state.templates.length) {
      activateTemplate(state.templates[0].id);
      return;
    }
    renderWorkspace();
  } catch (err) {
    toast(err.message);
  }
}

async function submitForm() {
  const active = state.active;
  if (!active || state.busy) return;
  const missing = active.fields.filter((f) => f.required && !isFilled(f, state.values[f.key]));
  state.errors = new Set(missing.map((f) => f.key));
  if (missing.length) {
    if (state.layout === 'tab') {
      const group = groupsFor(active).find((g) => g.fields.some((f) => f.key === missing[0].key));
      if (group) state.group = group.id;
    }
    renderForm();
    toast(`还有 ${missing.length} 个必填项未完成`);
    setTimeout(() => {
      const el = document.querySelector('.field.invalid input, .field.invalid textarea, .field.invalid .rte-area');
      if (el) {
        el.focus({ preventScroll: true });
        el.scrollIntoView({ block: 'center', behavior: 'smooth' });
      }
    }, 60);
    return;
  }

  state.busy = true;
  renderForm();
  try {
    const payload = active.batchIds && active.batchIds.length > 1
      ? { templateIds: active.batchIds, values: state.values }
      : { templateId: active.id, values: state.values };
    const res = await request('/api/renders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = active.batchIds && active.batchIds.length > 1
      ? `批量填写_${active.batchIds.length}个模板_已填.zip`
      : `${active.name.replace(/\.docx$/i, '')}_已填.docx`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1500);
    toast(active.batchIds && active.batchIds.length > 1 ? `已生成 ${active.batchIds.length} 份文档并打包下载` : '已生成并开始下载');
  } catch (err) {
    toast(err.message);
  } finally {
    state.busy = false;
    renderForm();
  }
}

function activateTemplate(id, keepSelection = false) {
  const template = state.templates.find((t) => t.id === id);
  if (!template) {
    toast('模板不存在');
    return;
  }
  if (!keepSelection) state.selected.clear();
  state.active = { ...template, batchIds: null };
  state.values = initValues(template.fields);
  state.group = null;
  state.layout = 'tab';
  state.errors.clear();
  renderWorkspace();
}

async function activateBatch(ids) {
  if (!Array.isArray(ids) || ids.length < 2) return;
  try {
    const data = await getJSON('/api/schemas/merge', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ templateIds: ids })
    });
    if (data.conflicts && data.conflicts.length) {
      showConflicts(data.conflicts);
      state.active = null;
      state.selected.clear();
      renderWorkspace();
      return;
    }
    state.active = {
      id: 'batch',
      name: '批量填写',
      fields: data.fields,
      warnings: data.warnings || [],
      placeholders: data.fields.reduce((n, f) => n + (f.occurrences || []).length, 0),
      batchIds: ids
    };
    state.values = initValues(data.fields);
    state.group = null;
    state.layout = 'tab';
    state.errors.clear();
    renderWorkspace();
  } catch (err) {
    toast(err.message);
    state.active = null;
    renderWorkspace();
  }
}

function openBatch() {
  activateBatch([...state.selected]);
}

let templatesLoaded = false;
async function ensureTemplates() {
  if (templatesLoaded) return;
  try {
    await loadTemplates();
    templatesLoaded = true;
  } catch (err) {
    toast(err.message);
  }
}

function clearError(key) {
  if (!state.errors.delete(key)) return;
  const wrap = document.querySelector(`[data-field-wrap="${key}"]`);
  if (wrap) wrap.classList.remove('invalid');
}

document.addEventListener('click', (e) => {
  if (e.target.classList && e.target.classList.contains('modal-backdrop')) {
    closeModal();
    return;
  }
  if (e.target.closest('button[data-close-modal]')) {
    closeModal();
    return;
  }

  const copyBtn = e.target.closest('[data-copy]');
  if (copyBtn) {
    copyText(copyBtn.dataset.copy);
    return;
  }

  const docsLink = e.target.closest('#docs-root .docs-article a');
  if (docsLink) {
    e.preventDefault();
    handleDocsLink(docsLink.getAttribute('href') || '');
    return;
  }

  const cmd = e.target.closest('[data-cmd]');
  if (cmd) {
    const rte = cmd.closest('.rte');
    const area = rte && rte.querySelector('[data-rich]');
    if (!area) return;
    area.focus();
    const name = cmd.dataset.cmd;
    if (name === 'createLink') {
      const url = prompt('链接地址', 'https://');
      if (!url) return;
      document.execCommand('createLink', false, url);
    } else {
      document.execCommand(name, false, null);
    }
    area.dispatchEvent(new Event('input', { bubbles: true }));
    return;
  }

  const anchor = e.target.closest('[data-anchor]');
  if (anchor) {
    e.preventDefault();
    const section = document.getElementById('sec_' + anchor.dataset.anchor);
    if (section) section.scrollIntoView({ behavior: 'smooth', block: 'start' });
    return;
  }

  const docItem = e.target.closest('[data-doc-id]');
  if (docItem) {
    loadDoc(docItem.dataset.docId);
    return;
  }

  const row = e.target.closest('[data-open]');
  if (row && !e.target.closest('input,button')) {
    activateTemplate(row.dataset.open);
    return;
  }

  const el = e.target.closest('[data-action]');
  if (!el) return;
  const action = el.dataset.action;

  if (action === 'docs-open') {
    if (document.querySelector('#docs-root .docs-overlay')) closeDocs();
    else openDocs();
    return;
  }
  if (action === 'docs-close') {
    closeDocs();
    return;
  }
  if (action === 'docs-raw') {
    state.docsRaw = !state.docsRaw;
    renderDocsOverlay();
    return;
  }
  if (action === 'help-ai') {
    openAIHelp();
    return;
  }
  if (action === 'help-api') {
    openAPIHelp();
    return;
  }
  if (action === 'home') {
    e.preventDefault();
    closeDocs();
    state.active = null;
    state.selected.clear();
    renderWorkspace();
    return;
  }
  if (action === 'upload') {
    const input = $('#file-input');
    if (input) input.click();
    return;
  }
  if (action === 'open') {
    activateTemplate(el.dataset.id);
    return;
  }
  if (action === 'delete') {
    deleteTemplate(el.dataset.id);
    return;
  }
  if (action === 'select-all') {
    const visible = filteredTemplates();
    if (!visible.length) return;
    const ids = visible.map((t) => t.id);
    const allSelected = ids.every((id) => state.selected.has(id));
    if (allSelected) ids.forEach((id) => state.selected.delete(id));
    else ids.forEach((id) => state.selected.add(id));
    if (state.selected.size >= 2) {
      openBatch();
      return;
    }
    if (state.selected.size === 1) {
      activateTemplate([...state.selected][0], true);
      return;
    }
    state.active = null;
    renderWorkspace();
    return;
  }
  if (action === 'clear-selection') {
    state.selected.clear();
    if (state.active && state.active.batchIds) state.active = null;
    renderWorkspace();
    return;
  }
  if (action === 'batch') {
    openBatch();
    return;
  }
  if (action === 'layout-settings') {
    openLayoutSettings();
    return;
  }
  if (action === 'layout-add') {
    if (!state.layoutDraft) return;
    state.layoutDraft.push({ id: 'g_' + Date.now(), name: '新分组', fields: [] });
    renderLayoutModal();
    return;
  }
  if (action === 'layout-del') {
    if (!state.layoutDraft) return;
    const index = Number(el.dataset.index);
    if (state.layoutDraft.length <= 1) return;
    const [removed] = state.layoutDraft.splice(index, 1);
    state.layoutDraft[0].fields.push(...removed.fields);
    renderLayoutModal();
    return;
  }
  if (action === 'layout-up' || action === 'layout-down') {
    if (!state.layoutDraft) return;
    const index = Number(el.dataset.index);
    const target = action === 'layout-up' ? index - 1 : index + 1;
    if (target < 0 || target >= state.layoutDraft.length) return;
    const [group] = state.layoutDraft.splice(index, 1);
    state.layoutDraft.splice(target, 0, group);
    renderLayoutModal();
    return;
  }
  if (action === 'layout-save') {
    saveLayout();
    return;
  }
  if (action === 'layout-reset') {
    if (!state.active) return;
    state.layouts[state.active.id] = null;
    try { localStorage.removeItem(storageKey(state.active.id)); } catch (_) { /* ignore */ }
    state.layoutDraft = defaultLayout(state.active.fields).map((g) => ({ id: g.id, name: g.name, fields: g.fields.map((f) => f.key) }));
    renderLayoutModal();
    return;
  }
  if (action === 'layout') {
    state.layout = el.dataset.layout;
    renderForm();
    return;
  }
  if (action === 'tab') {
    state.group = el.dataset.group;
    renderForm();
    return;
  }
  if (action === 'next-group') {
    const groups = groupsFor(state.active);
    const index = groups.findIndex((g) => g.id === state.group);
    if (groups[index + 1]) {
      state.group = groups[index + 1].id;
      renderForm();
    }
    return;
  }
  if (action === 'submit') {
    submitForm();
    return;
  }
  if (action === 'back') {
    state.active = null;
    state.selected.clear();
    renderWorkspace();
    return;
  }
  if (action === 'add-table-row') {
    const key = el.dataset.key;
    const tv = state.values[key];
    if (!tv || !Array.isArray(tv.rows)) return;
    const cols = Array.isArray(tv.columns) ? tv.columns.length : 0;
    tv.rows.push(Array(cols).fill(''));
    renderForm();
    return;
  }
  if (action === 'del-table-row') {
    const key = el.dataset.key;
    const index = Number(el.dataset.index);
    const tv = state.values[key];
    if (!tv || !Array.isArray(tv.rows)) return;
    if (tv.rows.length > 1) tv.rows.splice(index, 1);
    else tv.rows[0] = tv.rows[0].map(() => '');
    renderForm();
    return;
  }
  if (action === 'add-table-col') {
    const key = el.dataset.key;
    const tv = state.values[key];
    if (!tv || !Array.isArray(tv.columns)) return;
    tv.columns.push(`列 ${tv.columns.length + 1}`);
    tv.rows.forEach((row) => row.push(''));
    renderForm();
    return;
  }
  if (action === 'del-table-col') {
    const key = el.dataset.key;
    const tv = state.values[key];
    if (!tv || !Array.isArray(tv.columns) || tv.columns.length <= 1) return;
    tv.columns.pop();
    tv.rows.forEach((row) => row.pop());
    renderForm();
    return;
  }
  if (action === 'choose-image') {
    const root = el.closest('.image-editor');
    const input = root && root.querySelector('input[type=file]');
    if (input) input.click();
    return;
  }
  if (action === 'clear-image') {
    state.values[el.dataset.key] = null;
    renderForm();
    return;
  }
  if (action === 'add-list') {
    const key = el.dataset.key;
    if (!Array.isArray(state.values[key])) state.values[key] = [''];
    state.values[key].push('');
    renderForm();
    return;
  }
  if (action === 'del-list') {
    const key = el.dataset.key;
    const index = Number(el.dataset.index);
    if (Array.isArray(state.values[key])) {
      state.values[key].splice(index, 1);
      if (!state.values[key].length) state.values[key] = [''];
      renderForm();
    }
    return;
  }
});

document.addEventListener('mousedown', (e) => {
  if (e.target.closest('[data-cmd]')) e.preventDefault();
});

document.addEventListener('input', (e) => {
  const target = e.target;
  if (target.matches('[data-docs-search]')) {
    state.docsSearch = target.value;
    refreshDocsNav();
    return;
  }
  if (target.matches('[data-template-search]')) {
    state.templateQuery = target.value;
    refreshSidebarList();
    return;
  }
  const active = state.active;
  if (!active) return;
  if (target.matches('[data-layout-name]')) {
    if (state.layoutDraft) {
      const index = Number(target.dataset.layoutName);
      if (state.layoutDraft[index]) state.layoutDraft[index].name = target.value;
    }
    return;
  }
  if (target.matches('[data-field]')) {
    const key = target.dataset.field;
    state.values[key] = target.type === 'checkbox' ? target.checked : target.value;
    clearError(key);
    refreshProgress();
    return;
  }
  if (target.matches('[data-rich]')) {
    const key = target.dataset.rich;
    state.values[key] = target.innerHTML;
    clearError(key);
    refreshProgress();
    return;
  }
  if (target.matches('[data-table-head]')) {
    const key = target.dataset.key;
    const index = Number(target.dataset.index);
    const tv = state.values[key];
    if (tv && Array.isArray(tv.columns)) tv.columns[index] = target.value;
    clearError(key);
    refreshProgress();
    return;
  }
  if (target.matches('[data-table-cell]')) {
    const key = target.dataset.key;
    const row = Number(target.dataset.row);
    const col = Number(target.dataset.col);
    const tv = state.values[key];
    if (tv && Array.isArray(tv.rows) && Array.isArray(tv.rows[row])) tv.rows[row][col] = target.value;
    clearError(key);
    refreshProgress();
    return;
  }
  if (target.matches('[data-list]')) {
    const key = target.dataset.list;
    const index = Number(target.dataset.index);
    if (!Array.isArray(state.values[key])) state.values[key] = [''];
    state.values[key][index] = target.value;
    clearError(key);
    refreshProgress();
  }
});

document.addEventListener('change', (e) => {
  const target = e.target;
  if (target.matches('[data-select]')) {
    const id = target.dataset.select;
    if (target.checked) state.selected.add(id);
    else state.selected.delete(id);
    if (state.selected.size >= 2) {
      openBatch();
      return;
    }
    if (state.selected.size === 1) {
      activateTemplate([...state.selected][0], true);
      return;
    }
    state.active = null;
    renderWorkspace();
  }
});

document.addEventListener('dragover', (e) => {
  const zone = e.target.closest('.sidebar-drop');
  if (zone) {
    e.preventDefault();
    zone.classList.add('drag');
  }
});

document.addEventListener('dragleave', (e) => {
  const zone = e.target.closest('.sidebar-drop');
  if (zone) zone.classList.remove('drag');
});

document.addEventListener('drop', (e) => {
  const zone = e.target.closest('.sidebar-drop');
  if (!zone) return;
  e.preventDefault();
  zone.classList.remove('drag');
  readFileInputs(e.dataTransfer.files);
});

document.addEventListener('change', (e) => {
  if (e.target.id === 'file-input') {
    readFileInputs(e.target.files);
    e.target.value = '';
  }
});

document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && document.querySelector('#docs-root .docs-overlay')) closeDocs();
});

(async function init() {
  if (location.hash) history.replaceState(null, '', location.pathname + location.search);
  await ensureTemplates();
  try {
    const health = await getJSON('/api/health');
    state.version = health.version || '';
  } catch (_) { /* ignore */ }
  if (!state.active && state.templates.length) {
    state.active = { ...state.templates[0], batchIds: null };
    state.values = initValues(state.templates[0].fields);
  }
  renderWorkspace();
})();


document.addEventListener('change', (e) => {
  const target = e.target;
  if (!target.matches('[data-image-input]')) return;
  const key = target.dataset.imageInput;
  const file = target.files && target.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = () => {
    state.values[key] = { data: String(reader.result || ''), mime: file.type, name: file.name };
    clearError(key);
    renderForm();
  };
  reader.readAsDataURL(file);
  target.value = '';
});


document.addEventListener('change', (e) => {
  const target = e.target;
  if (!target.matches('[data-layout-move]') || !state.layoutDraft) return;
  const key = target.dataset.layoutMove;
  const to = Number(target.value);
  if (!Number.isInteger(to) || !state.layoutDraft[to]) return;
  for (const group of state.layoutDraft) {
    group.fields = group.fields.filter((item) => item !== key);
  }
  state.layoutDraft[to].fields.push(key);
  renderLayoutModal();
});
