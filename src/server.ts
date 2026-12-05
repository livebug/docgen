#!/usr/bin/env bun
import { randomUUID } from 'node:crypto';
import { renderDocx } from './docx/render.ts';
import { scanDocx } from './docx/scan.ts';
import type { FieldType, ScanResult } from './types.ts';
import { isEmptyValue, normalizeValueMap } from './values.ts';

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

async function handleRender(req: Request): Promise<Response> {
  const body = (await req.json()) as {
    templateId?: string;
    templateIds?: string[];
    values?: Record<string, unknown>;
  };
  const ids = body.templateIds ?? (body.templateId ? [body.templateId] : []);
  const values = body.values ?? {};

  if (!ids.length) return fail(400, 'NO_TEMPLATE', '缺少 templateId');
  if (ids.length > 1) return fail(400, 'NOT_IMPLEMENTED', '批量渲染尚未实现（M5）');

  const template = templates.get(ids[0]);
  if (!template) return fail(404, 'TEMPLATE_NOT_FOUND', '模板不存在或已过期');

  const normalized = normalizeValueMap(values);
  const missing = template.scan.fields.filter((f) => f.required && isEmptyValue(normalized.get(f.key)));
  if (missing.length) {
    return fail(
      422,
      'VALIDATION_ERROR',
      '字段校验未通过',
      missing.map((f) => ({ field: f.label, pointer: `/values/${f.key}`, message: '不能为空' }))
    );
  }

  const types: Record<string, FieldType> = {};
  for (const field of template.scan.fields) types[field.key] = field.type;

  try {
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
      return json({ ok: true, service: 'docgen', version: '0.2.0-dev', templates: templates.size });
    }
    if (url.pathname === '/api/templates' && method === 'POST') return handleUpload(req);
    if (url.pathname === '/api/templates' && method === 'GET') {
      return json({ ok: true, templates: [...templates.values()].map(publicTemplate) });
    }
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

    return fail(404, 'NOT_FOUND', '接口不存在');
  },
});

console.log(`docgen api listening on http://${server.hostname}:${server.port}`);
