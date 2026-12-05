#!/usr/bin/env bun
import { readFileSync, writeFileSync } from 'node:fs';
import { basename, resolve } from 'node:path';
import { renderDocx } from './core/docx/render.ts';
import { scanDocx } from './core/docx/scan.ts';
import { allTypes, normalizeKey } from './core/placeholder.ts';
import type { Field, FieldType, ScanResult } from './core/types.ts';
import { VERSION } from './version.ts';

const EXIT = { ok: 0, usage: 2, validation: 3, parse: 4, io: 5 } as const;

function usage(stream: NodeJS.WriteStream = process.stdout): void {
  stream.write(`docgen — 本地 Word 模板占位符工具

用法:
  docgen <命令> [参数]

命令:
  lint <文件.docx>...           检查占位符、字段与警告
  inspect <文件.docx>           查看字段与每处锚点（JSON）
  types                         列出字段类型词表
  render --template <文件.docx> --values <values.json> --out <结果.docx>
  version                       版本信息
  help                          显示帮助

选项:
  --json      以 JSON 输出
  --strict    lint 时警告也返回非零退出码
`);
}

function writeJson(value: unknown): void {
  process.stdout.write(`${JSON.stringify(value, null, 2)}\n`);
}

function errorExit(err: unknown): number {
  const code = (err as NodeJS.ErrnoException)?.code;
  if (code === 'ENOENT' || code === 'EACCES') return EXIT.io;
  return EXIT.parse;
}

function cmdLint(args: string[]): number {
  const json = args.includes('--json');
  const strict = args.includes('--strict');
  const files = args.filter((a) => !a.startsWith('--'));
  if (!files.length) {
    process.stderr.write('用法: docgen lint [--json] [--strict] <文件.docx>...\n');
    return EXIT.usage;
  }

  const results: Array<{ file: string; ok: boolean; error?: string; result?: ScanResult }> = [];
  let code: number = EXIT.ok;

  for (const file of files) {
    try {
      const data = new Uint8Array(readFileSync(file));
      const result = scanDocx(data, basename(file));
      results.push({ file, ok: true, result });
      if (strict && result.warnings.length && code === EXIT.ok) code = EXIT.validation;
    } catch (err) {
      results.push({ file, ok: false, error: err instanceof Error ? err.message : String(err) });
      if (code === EXIT.ok) code = errorExit(err);
    }
  }

  if (json) {
    writeJson({ ok: results.every((r) => r.ok), files: results });
    return code;
  }

  for (const item of results) {
    if (!item.ok || !item.result) {
      process.stdout.write(`${item.file}\n  错误: ${item.error}\n`);
      continue;
    }
    const r = item.result;
    process.stdout.write(`${item.file}\n`);
    process.stdout.write(`  字段 ${r.fields.length} 个，占位符 ${r.placeholders} 处\n`);
    for (const f of r.fields) {
      process.stdout.write(`    · ${f.label.padEnd(14)} ${f.type.padEnd(10)} ${f.control.padEnd(10)} x${f.occurrences.length}\n`);
    }
    if (r.warnings.length) {
      process.stdout.write(`  警告 ${r.warnings.length} 条\n`);
      for (const w of r.warnings) {
        process.stdout.write(`    ! [${w.code}] ${w.message}\n`);
      }
    }
  }
  return code;
}

function cmdInspect(args: string[]): number {
  const files = args.filter((a) => !a.startsWith('--'));
  if (files.length !== 1) {
    process.stderr.write('用法: docgen inspect <文件.docx>\n');
    return EXIT.usage;
  }
  try {
    const data = new Uint8Array(readFileSync(files[0]));
    writeJson({ ok: true, result: scanDocx(data, basename(files[0])) });
    return EXIT.ok;
  } catch (err) {
    writeJson({ ok: false, error: err instanceof Error ? err.message : String(err) });
    return errorExit(err);
  }
}

function cmdTypes(args: string[]): number {
  if (args.includes('--json')) {
    writeJson({ ok: true, types: allTypes() });
    return EXIT.ok;
  }
  for (const t of allTypes()) {
    process.stdout.write(`${t.name} (${t.id}) control=${t.control}${t.large ? ' [Tab 独占]' : ''}\n`);
    process.stdout.write(`  别名: ${t.aliases.join(', ')}\n`);
    process.stdout.write(`  ${t.description}\n`);
  }
  return EXIT.ok;
}

const isEmptyValue = (value: unknown): boolean => {
  if (value === undefined || value === null) return true;
  if (typeof value === 'string') return value.trim().length === 0;
  if (Array.isArray(value)) return value.length === 0;
  if (typeof value === 'object') return Object.keys(value as object).length === 0;
  return false;
};

function normalizeValues(values: Record<string, unknown>): Map<string, unknown> {
  const map = new Map<string, unknown>();
  for (const [key, value] of Object.entries(values)) map.set(normalizeKey(key), value);
  return map;
}

function cmdRender(args: string[]): number {
  const json = args.includes('--json');
  const get = (flag: string): string | undefined => {
    const i = args.indexOf(flag);
    return i >= 0 ? args[i + 1] : undefined;
  };
  const template = get('--template');
  const valuesPath = get('--values');
  const out = get('--out');

  if (!template || !valuesPath || !out) {
    process.stderr.write('用法: docgen render --template <文件.docx> --values <values.json> --out <结果.docx>\n');
    return EXIT.usage;
  }

  try {
    const templateData = new Uint8Array(readFileSync(template));
    const scan = scanDocx(templateData, basename(template));

    const rawValues = JSON.parse(readFileSync(valuesPath, 'utf8')) as Record<string, unknown>;
    const values = normalizeValues(rawValues);

    const missing: Field[] = scan.fields.filter((f) => f.required && isEmptyValue(values.get(f.key)));
    if (missing.length) {
      const message = `缺少必填字段: ${missing.map((f) => f.label).join(', ')}`;
      if (json) writeJson({ ok: false, code: 'VALIDATION_ERROR', message, fields: missing.map((f) => f.key) });
      else process.stderr.write(`${message}\n`);
      return EXIT.validation;
    }

    const types: Record<string, FieldType> = {};
    for (const f of scan.fields) types[f.key] = f.type;

    const output = renderDocx(templateData, rawValues, { types });
    writeFileSync(out, output);

    const after = scanDocx(output, basename(out));
    if (json) {
      writeJson({
        ok: true,
        out: resolve(out),
        bytes: output.byteLength,
        placeholdersLeft: after.placeholders,
        warnings: after.warnings,
      });
    } else {
      process.stdout.write(`已生成: ${resolve(out)} (${output.byteLength} bytes)\n`);
      if (after.placeholders) process.stdout.write(`提醒: 仍有 ${after.placeholders} 处占位符未填充\n`);
    }
    return EXIT.ok;
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    if (json) writeJson({ ok: false, error: message });
    else process.stderr.write(`错误: ${message}\n`);
    return errorExit(err);
  }
}

function main(argv: string[]): number {
  const [cmd, ...rest] = argv;
  switch (cmd) {
    case 'lint':
      return cmdLint(rest);
    case 'inspect':
      return cmdInspect(rest);
    case 'types':
      return cmdTypes(rest);
    case 'render':
      return cmdRender(rest);
    case 'version':
      if (rest.includes('--json')) writeJson({ name: 'docgen', version: VERSION, runtime: `bun ${Bun.version}` });
      else process.stdout.write(`docgen ${VERSION} (bun ${Bun.version})\n`);
      return EXIT.ok;
    case 'help':
    case '--help':
    case '-h':
    case undefined:
      usage();
      return EXIT.ok;
    default:
      process.stderr.write(`未知命令 ${cmd}\n`);
      usage(process.stderr);
      return EXIT.usage;
  }
}

process.exit(main(process.argv.slice(2)));
