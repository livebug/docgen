#!/usr/bin/env bun
import { randomUUID } from 'node:crypto';
import { zipSync } from 'fflate';
import { renderDocx } from './core/docx/render.ts';
import { scanDocx } from './core/docx/scan.ts';
import { mergeScans } from './core/merge.ts';
import { WEB_INDEX_HTML } from './generated/web-assets.ts';
import { VERSION } from './version.ts';
import type { FieldType, ScanResult } from './core/types.ts';
import { isEmptyValue, normalizeValueMap } from './core/values.ts';

const PORT = Number(process.env.PORT ?? 8787);
const MAX_FILE = 20 * 1024 * 1024;
const MAX_FILES = 20;

interface StoredTemplate {
  id: string;
  name: string;
  bytes: Uint8Array;
  scan: ScanResult;
  createdAt: string;
}

const templates = new Map<string, StoredTemplate>();

const cors = {
  'Access-Control-Allow-Origin': '*',
  'Access-Control-Allow-Methods': 'GET,POST,DELETE,OPTIONS',
  'Access-Control-Allow-Headers': 'Content-Type',
};

const json = (data: unknown, status = 200): Response =>
  new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json; charset=utf-8', ...cors },
  });

const fail = (status: number, code: string, message: string, details?: unknown): Response =>
  json({ ok: false, code, message, details }, status);

const publicTemplate = (t: StoredTemplate) => ({
  id: t.id,
  name: t.name,
  fieldCount: t.scan.fields.length,
  placeholders: t.scan.placeholders,
  fields: t.scan.fields,
  warnings: t.scan.warnings,
  createdAt: t.createdAt,
});

async function handleUpload(req: Request): Promise<Response> {
  const form = await req.formData();
  const files = form.getAll('files').filter((f): f is File => f instanceof File);
  if (!files.length) return fail(400, 'NO_FILE', '请上传至少一个 .docx 文件');
  if (files.length > MAX_FILES) return fail(413, 'TOO_MANY_FILES', `一次最多 ${MAX_FILES} 个文件`);

  const uploaded: unknown[] = [];
  for (const file of files) {
    if (!file.name.toLowerCase().endsWith('.docx')) {
      return fail(422, 'UNSUPPORTED_TYPE', `只支持 .docx：${file.name}`);
    }
    if (file.size > MAX_FILE) return fail(413, 'FILE_TOO_LARGE', `文件超过 20 MB：${file.name}`);

    const bytes = new Uint8Array(await file.arrayBuffer());
    let scan: ScanResult;
    try {
      scan = scanDocx(bytes, file.name);
    } catch (err) {
      return fail(422, 'PARSE_ERROR', err instanceof Error ? err.message : String(err));
    }

    const id = randomUUID();
    const stored: StoredTemplate = { id, name: file.name, bytes, scan, createdAt: new Date().toISOString() };
    templates.set(id, stored);
    uploaded.push(publicTemplate(stored));
  }

  return json({ ok: true, templates: uploaded }, 201);
}

async function handleMerge(req: Request): Promise<Response> {
  const body = (await req.json()) as { templateIds?: string[] };
  const ids = [...new Set(body.templateIds ?? [])];
  if (!ids.length) return fail(400, 'NO_TEMPLATE', '请选择至少一个模板');

  const list: StoredTemplate[] = [];
  for (const id of ids) {
    const template = templates.get(id);
    if (!template) return fail(404, 'TEMPLATE_NOT_FOUND', `模板不存在或已过期：${id}`);
    list.push(template);
  }

  const merged = mergeScans(list.map((t) => ({ id: t.id, name: t.name, scan: t.scan })));
  return json({
    ok: true,
    templates: list.map((t) => ({ id: t.id, name: t.name })),
    fields: merged.fields,
    warnings: merged.warnings,
    conflicts: merged.conflicts,
  });
}

const uniqueDocxName = (base: string, used: Set<string>): string => {
  let name = `${base}_已填.docx`;
  let i = 2;
  while (used.has(name)) name = `${base}_已填(${i++}).docx`;
  used.add(name);
  return name;
};

async function handleRender(req: Request): Promise<Response> {
  const body = (await req.json()) as {
    templateId?: string;
    templateIds?: string[];
    values?: Record<string, unknown>;
  };
  const ids = [...new Set(body.templateIds ?? (body.templateId ? [body.templateId] : []))];
  const values = body.values ?? {};

  if (!ids.length) return fail(400, 'NO_TEMPLATE', '缺少 templateId');
  if (ids.length > MAX_FILES) return fail(413, 'TOO_MANY_TEMPLATES', `一次最多渲染 ${MAX_FILES} 个模板`);

  const list: StoredTemplate[] = [];
  for (const id of ids) {
    const template = templates.get(id);
    if (!template) return fail(404, 'TEMPLATE_NOT_FOUND', `模板不存在或已过期：${id}`);
    list.push(template);
  }

  const merged = mergeScans(list.map((t) => ({ id: t.id, name: t.name, scan: t.scan })));
  if (merged.conflicts.length) {
    return fail(422, 'SCHEMA_CONFLICT', '多个模板的字段类型冲突，无法一起填写', merged.conflicts);
  }

  const normalized = normalizeValueMap(values);
  const missing = merged.fields.filter((f) => f.required && isEmptyValue(normalized.get(f.key)));
  if (missing.length) {
    return fail(
      422,
      'VALIDATION_ERROR',
      '字段校验未通过',
      missing.map((f) => ({ field: f.label, pointer: `/values/${f.key}`, message: '不能为空' }))
    );
  }

  const types: Record<string, FieldType> = {};
  for (const field of merged.fields) types[field.key] = field.type;

  try {
    if (list.length === 1) {
      const template = list[0];
      const output = renderDocx(template.bytes, values, { types });
      const filename = `${template.name.replace(/\.docx$/i, '')}_已填.docx`;
      return new Response(output as unknown as BodyInit, {
        status: 200,
        headers: {
          'Content-Type': 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
          'Content-Disposition': `attachment; filename*=UTF-8''${encodeURIComponent(filename)}`,
          ...cors,
        },
      });
    }

    const used = new Set<string>();
    const entries: Record<string, Uint8Array> = {};
    for (const template of list) {
      const base = template.name.replace(/\.docx$/i, '');
      entries[uniqueDocxName(base, used)] = renderDocx(template.bytes, values, { types });
    }
    const zip = zipSync(entries, { level: 6 });
    const filename = `批量填写_${list.length}个模板.zip`;
    return new Response(zip as unknown as BodyInit, {
      status: 200,
      headers: {
        'Content-Type': 'application/zip',
        'Content-Disposition': `attachment; filename*=UTF-8''${encodeURIComponent(filename)}`,
        ...cors,
      },
    });
  } catch (err) {
    return fail(500, 'RENDER_ERROR', err instanceof Error ? err.message : String(err));
  }
}

const server = Bun.serve({
  port: PORT,
  hostname: '127.0.0.1',
  async fetch(req) {
    const url = new URL(req.url);
    const method = req.method.toUpperCase();

    if (method === 'OPTIONS') return new Response(null, { status: 204, headers: cors });

    if (url.pathname === '/api/health') {
      return json({ ok: true, service: 'docgen', version: VERSION, templates: templates.size });
    }
    if (url.pathname === '/api/templates' && method === 'POST') return handleUpload(req);
    if (url.pathname === '/api/templates' && method === 'GET') {
      return json({ ok: true, templates: [...templates.values()].map(publicTemplate) });
    }
    if (url.pathname === '/api/schemas/merge' && method === 'POST') return handleMerge(req);
    if (url.pathname === '/api/renders' && method === 'POST') return handleRender(req);

    const match = /^\/api\/templates\/([^/]+)$/.exec(url.pathname);
    if (match) {
      const template = templates.get(match[1]);
      if (!template) return fail(404, 'TEMPLATE_NOT_FOUND', '模板不存在');
      if (method === 'GET') return json({ ok: true, template: publicTemplate(template) });
      if (method === 'DELETE') {
        templates.delete(match[1]);
        return json({ ok: true });
      }
    }

    if (url.pathname === '/favicon.ico') {
      return new Response(null, { status: 204, headers: cors });
    }
    if (!url.pathname.startsWith('/api') && method === 'GET') {
      return new Response(WEB_INDEX_HTML, {
        headers: { 'Content-Type': 'text/html; charset=utf-8' },
      });
    }

    return fail(404, 'NOT_FOUND', '接口不存在');
  },
});

console.log(`docgen api listening on http://${server.hostname}:${server.port}`);
