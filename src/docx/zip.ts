import { unzipSync, zipSync } from 'fflate';

export interface DocxPackage {
  files: Record<string, Uint8Array>;
  names: string[];
}

const MAX_TOTAL_UNCOMPRESSED = 256 * 1024 * 1024;

export function openDocx(data: Uint8Array): DocxPackage {
  if (!data || data.length === 0) throw new Error('不是有效的 .docx：文件为空');

  let files: Record<string, Uint8Array>;
  try {
    files = unzipSync(data);
  } catch {
    throw new Error('不是有效的 .docx：无法按 ZIP 解析（.doc 旧格式或文件已加密/损坏）');
  }

  if (files['EncryptedPackage']) throw new Error('文档已加密，请先取消密码');
  if (!files['[Content_Types].xml']) throw new Error('不是有效的 .docx：缺少 [Content_Types].xml');
  if (!files['word/document.xml']) throw new Error('不是有效的 .docx：缺少 word/document.xml');

  let total = 0;
  for (const value of Object.values(files)) total += value.byteLength;
  if (total > MAX_TOTAL_UNCOMPRESSED) throw new Error('文档解压后过大，已拒绝处理');

  return { files, names: Object.keys(files) };
}

export function saveDocx(pkg: DocxPackage): Uint8Array {
  return zipSync(pkg.files, { level: 6 });
}

export function utf8(data: Uint8Array): string {
  let text = new TextDecoder('utf-8', { fatal: false }).decode(data);
  if (text.charCodeAt(0) === 0xfeff) text = text.slice(1);
  return text;
}

const HEADER_RE = /^word\/header(\d+)\.xml$/;
const FOOTER_RE = /^word\/footer(\d+)\.xml$/;

function numbered(names: string[], re: RegExp): string[] {
  return names
    .map((name) => {
      const m = re.exec(name);
      return m ? { name, n: Number(m[1]) } : null;
    })
    .filter((x): x is { name: string; n: number } => x !== null)
    .sort((a, b) => a.n - b.n || a.name.localeCompare(b.name))
    .map((x) => x.name);
}

/** 需要扫描/回填的部件：正文、页眉、页脚、脚注、尾注。 */
export function textParts(pkg: DocxPackage): string[] {
  const parts = ['word/document.xml'];
  parts.push(...numbered(pkg.names, HEADER_RE));
  parts.push(...numbered(pkg.names, FOOTER_RE));
  for (const name of ['word/footnotes.xml', 'word/endnotes.xml']) {
    if (pkg.files[name]) parts.push(name);
  }
  return parts;
}
