import type { MergeResponse, Template } from './types.ts';

async function readError(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { message?: string };
    if (body?.message) return body.message;
  } catch {
    // ignore
  }
  return `请求失败（HTTP ${res.status}）`;
}

export async function listTemplates(): Promise<Template[]> {
  const res = await fetch('/api/templates');
  if (!res.ok) throw new Error(await readError(res));
  const body = (await res.json()) as { templates: Template[] };
  return body.templates;
}

export async function uploadTemplates(files: File[]): Promise<Template[]> {
  const form = new FormData();
  for (const file of files) form.append('files', file);
  const res = await fetch('/api/templates', { method: 'POST', body: form });
  if (!res.ok) throw new Error(await readError(res));
  const body = (await res.json()) as { templates: Template[] };
  return body.templates;
}

export async function mergeTemplates(templateIds: string[]): Promise<MergeResponse> {
  const res = await fetch('/api/schemas/merge', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ templateIds }),
  });
  if (!res.ok) throw new Error(await readError(res));
  return (await res.json()) as MergeResponse;
}

export async function renderDocuments(templateIds: string[], values: Record<string, unknown>): Promise<Blob> {
  const res = await fetch('/api/renders', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ templateIds, values }),
  });
  if (!res.ok) throw new Error(await readError(res));
  return res.blob();
}
