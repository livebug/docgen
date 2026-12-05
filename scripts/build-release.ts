/**
 * 构建离线单文件：内联 Web -> bun build --compile Linux / Windows。
 * 产物在 dist/，附带 SHA256SUMS.txt。
 */
import { createHash } from 'node:crypto';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = resolve(import.meta.dir, '..');
const dist = join(root, 'dist');
mkdirSync(dist, { recursive: true });

const web = Bun.spawnSync([process.execPath, 'run', 'scripts/build-web.ts'], {
  cwd: root,
  stdout: 'inherit',
  stderr: 'inherit',
});
if (web.exitCode !== 0) process.exit(web.exitCode ?? 1);

const pkg = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8')) as { version: string };
const targets = [
  { target: 'bun-linux-x64', out: `docgen-${pkg.version}-linux-x64` },
  { target: 'bun-windows-x64', out: `docgen-${pkg.version}-windows-x64.exe` },
];

const sums: string[] = [];
for (const { target, out } of targets) {
  const outfile = join(dist, out);
  console.log(`\nbuilding ${out} (${target}) ...`);
  const res = Bun.spawnSync(
    [process.execPath, 'build', '--compile', '--target', target, 'src/server.ts', '--outfile', outfile],
    { cwd: root, stdout: 'inherit', stderr: 'inherit' }
  );
  if (res.exitCode !== 0) process.exit(res.exitCode ?? 1);

  const buf = readFileSync(outfile);
  const sha = createHash('sha256').update(buf).digest('hex');
  sums.push(`${sha}  ${out}`);
  console.log(`${out}: ${(buf.length / 1024 / 1024).toFixed(1)} MB  sha256=${sha}`);
}

writeFileSync(join(dist, 'SHA256SUMS.txt'), `${sums.join('\n')}\n`);
console.log('\nwritten dist/SHA256SUMS.txt');
