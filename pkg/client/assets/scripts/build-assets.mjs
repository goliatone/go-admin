#!/usr/bin/env node

import { spawnSync } from 'node:child_process';
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  writeLegacyComponentStylesheet,
} from './component-styles.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');

const distDir = resolve(root, 'dist');
const distStagingDir = resolve(root, '.dist-staging');
const distPrevDir = resolve(root, '.dist-prev');
const distTypesDir = resolve(root, 'dist-types');

function resolveLocalBinary(command) {
  const executableName = process.platform === 'win32' ? `${command}.cmd` : command;
  const binaryPath = resolve(root, 'node_modules', '.bin', executableName);
  if (existsSync(binaryPath)) {
    return binaryPath;
  }
  return command;
}

function run(command, args, env = {}) {
  const result = spawnSync(resolveLocalBinary(command), args, {
    cwd: root,
    stdio: 'inherit',
    env: { ...process.env, ...env },
    shell: process.platform === 'win32',
  });

  if (result.error) {
    throw result.error;
  }

  if (result.status !== 0) {
    process.exit(result.status ?? 1);
  }
}

function removeDir(dirPath) {
  rmSync(dirPath, { recursive: true, force: true });
}

function ensureDir(dirPath) {
  mkdirSync(dirPath, { recursive: true });
}

function copyFile(from, to) {
  ensureDir(dirname(to));
  copyFileSync(from, to);
}

function writeConcatenatedFile(target, sources) {
  const content = sources.map((filePath) => readFileSync(filePath, 'utf8')).join('\n');
  ensureDir(dirname(target));
  writeFileSync(target, content);
}

// Keep static controls and the common data-driven navigation icons in the
// first stylesheet. The full upstream file remains available to custom menus.
function stageIconoir(target) {
  const source = resolve(root, 'node_modules/iconoir/css/iconoir.css');
  copyFile(source, resolve(target, 'iconoir.css'));
  const css = readFileSync(source, 'utf8');
  const rules = [...css.matchAll(/\.(iconoir-[\w-]+)::before\{[^}]+\}/g)];
  const header = css.slice(0, rules[0]?.index);
  if (!rules.length || header + rules.map(match => match[0]).join('') !== css) {
    throw new Error('Unexpected Iconoir CSS format. Check the shell subset before upgrading.');
  }

  const common = new Set([
    'activity', 'book', 'book-stack', 'building', 'calendar', 'compass', 'cube', 'dashboard',
    'dashboard-dots', 'flash', 'folder', 'group', 'key', 'label', 'page-edit',
    'plus', 'profile-circle', 'reports', 'settings', 'shield', 'star', 'user-circle',
    'collapse', 'expand', 'package', 'switch-on', 'users', 'xmark',
  ].map(name => 'iconoir-' + name));
  for (const dir of [resolve(root, '../templates'), resolve(root, 'src')]) {
    for (const file of readdirSync(dir, { recursive: true })) {
      if (!/\.(html|ts|js)$/.test(file)) continue;
      const content = readFileSync(resolve(dir, file), 'utf8');
      for (const name of content.match(/\biconoir-[a-z0-9-]+/g) || []) common.add(name);
    }
  }
  const shell = rules.filter(([, name]) => common.has(name)).map(([rule]) => rule);
  const remaining = rules.filter(([, name]) => !common.has(name)).map(([, name]) => name.slice(8));
  writeFileSync(resolve(target, 'shell.css'), header + shell.join('\n') + '\n');
  const loader = readFileSync(resolve(root, 'src/runtime/iconoir.js'), 'utf8');
  writeFileSync(resolve(target, 'loader.js'), loader.replace('__OTHER_ICONS__', remaining.join(' ')));
}

function stageRuntimeAssets() {
  // Build JS bundles into a staging directory first to avoid exposing partial outputs.
  run('vite', ['build'], { GO_ADMIN_ASSET_OUT_DIR: distStagingDir });

  const esbuildArgs = [
    'src/shared/transport/browser-globals.ts',
    '--bundle',
    '--format=iife',
    '--platform=browser',
    '--target=es2020',
    `--outfile=${resolve(distStagingDir, 'runtime/go-admin-browser.js')}`,
  ];
  if (process.env.NODE_ENV === 'production') {
    esbuildArgs.push('--sourcemap');
  }
  run('esbuild', esbuildArgs);

  // Keep declaration artifacts outside dist so Go embed only tracks runtime assets.
  run('tsc', ['--emitDeclarationOnly', '--outDir', distTypesDir, '--declarationDir', distTypesDir]);

  run('node', ['scripts/build-css.mjs', '--output', resolve(distStagingDir, 'output.css')]);
  copyFile(resolve(distStagingDir, 'output.css'), resolve(root, 'output.css'));

  // Keep the legacy DataGrid stylesheet URL as a generated compatibility copy
  // of the single canonical component source.
  writeLegacyComponentStylesheet(root, resolve(distStagingDir, 'styles/datatable-actions.css'));
  writeConcatenatedFile(resolve(distStagingDir, 'styles/debug.css'), [
    resolve(root, 'src/styles/debug/console.css'),
    resolve(root, 'src/styles/debug/prism-catppuccin.css'),
    resolve(root, 'src/styles/debug/expandable-rows.css'),
    resolve(root, 'src/styles/debug/command-launcher.css'),
  ]);
  copyFile(resolve(root, 'src/styles/console/console.css'), resolve(distStagingDir, 'styles/console.css'));
  copyFile(resolve(root, 'src/styles/widgets.css'), resolve(distStagingDir, 'styles/widgets.css'));
  copyFile(resolve(root, 'src/styles/error-page.css'), resolve(distStagingDir, 'styles/error-page.css'));
  copyFile(resolve(root, 'src/styles/export.css'), resolve(distStagingDir, 'styles/export.css'));
  copyFile(resolve(root, 'src/styles/activity.css'), resolve(distStagingDir, 'styles/activity.css'));
  copyFile(resolve(root, 'src/styles/site-runtime.css'), resolve(distStagingDir, 'styles/site-runtime.css'));
  copyFile(resolve(root, 'node_modules/pdfjs-dist/build/pdf.worker.min.mjs'), resolve(distStagingDir, 'pdf.worker.min.mjs'));

  // Package the browser dependencies used directly by the shared document.
  // Keeping these in the normal build makes offline/default rendering
  // deterministic and avoids hidden runtime dependence on public CDNs.
  // "vendor" is reserved by the Go module archive format. Files below a
  // nested vendor/<package>/ path are removed when a release is downloaded,
  // even though they are present in the tagged source checkout.
  const thirdPartyDir = resolve(distStagingDir, 'third-party');
  stageIconoir(resolve(thirdPartyDir, 'iconoir'));
  copyFile(resolve(root, 'node_modules/iconoir/LICENSE'), resolve(thirdPartyDir, 'iconoir/LICENSE'));
  copyFile(resolve(root, 'node_modules/simple-datatables/dist/style.css'), resolve(thirdPartyDir, 'simple-datatables/style.css'));
  copyFile(resolve(root, 'node_modules/simple-datatables/LICENSE'), resolve(thirdPartyDir, 'simple-datatables/LICENSE'));
  copyFile(resolve(root, 'node_modules/echarts/dist/echarts.min.js'), resolve(thirdPartyDir, 'echarts/echarts.min.js'));
  copyFile(resolve(root, 'node_modules/echarts/LICENSE'), resolve(thirdPartyDir, 'echarts/LICENSE'));
  copyFile(resolve(root, 'node_modules/echarts/NOTICE'), resolve(thirdPartyDir, 'echarts/NOTICE'));

  copyFile(resolve(root, 'src/runtime/cms-relationship-actions.js'), resolve(distStagingDir, 'runtime/cms-relationship-actions.js'));
  copyFile(resolve(root, 'src/site/site-runtime.js'), resolve(distStagingDir, 'runtime/site-runtime.js'));
}

function swapDistAtomically() {
  let movedPrevious = false;
  try {
    // Ensure .dist-prev is removed before rename (may exist from previous failed build)
    removeDir(distPrevDir);
    if (existsSync(distDir)) {
      renameSync(distDir, distPrevDir);
      movedPrevious = true;
    }
    renameSync(distStagingDir, distDir);
    removeDir(distPrevDir);
  } catch (err) {
    // Roll back to previous dist if swap failed mid-way.
    if (existsSync(distStagingDir)) {
      removeDir(distStagingDir);
    }
    if (movedPrevious && !existsSync(distDir) && existsSync(distPrevDir)) {
      renameSync(distPrevDir, distDir);
    }
    throw err;
  }
}

function main() {
  removeDir(distStagingDir);
  removeDir(distPrevDir);
  removeDir(distTypesDir);
  ensureDir(distStagingDir);

  stageRuntimeAssets();
  swapDistAtomically();
}

main();
