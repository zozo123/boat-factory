#!/usr/bin/env node
// Installs and launches the released Boatfactory CLI. The CLI itself is written in Blood.
'use strict';
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { spawn } = require('child_process');
const { version } = require('./package.json');

const binary = path.join(__dirname, 'bin', process.platform === 'win32' ? 'boatfactory.exe' : 'boatfactory');

async function get(url) {
  const r = await fetch(url);
  if (!r.ok) throw new Error('Download failed (' + r.status + '): ' + url);
  return Buffer.from(await r.arrayBuffer());
}

async function install() {
  const os = { darwin: 'darwin', linux: 'linux', win32: 'windows' }[process.platform];
  const arch = { x64: 'amd64', arm64: 'arm64' }[process.arch];
  if (!os || !arch) throw new Error('Unsupported platform: ' + process.platform + '/' + process.arch);
  const asset = 'boatfactory-' + os + '-' + arch + (os === 'windows' ? '.exe' : '');
  const base = 'https://github.com/zozo123/boat-factory/releases/download/v' + version;
  const sums = (await get(base + '/checksums.txt')).toString('utf8');
  const match = sums.split(/\r?\n/).map(l => l.trim().split(/\s+/)).find(f => f[1] === asset);
  const expected = match && match[0];
  if (!expected || !/^[0-9a-f]{64}$/.test(expected)) throw new Error('Missing checksum for ' + asset);
  const data = await get(base + '/' + asset);
  const actual = crypto.createHash('sha256').update(data).digest('hex');
  if (actual !== expected) throw new Error('Checksum verification failed for ' + asset);
  fs.mkdirSync(path.dirname(binary), { recursive: true });
  const tmp = binary + '.' + process.pid + '.tmp';
  try {
    fs.writeFileSync(tmp, data, { mode: 0o755 });
    fs.chmodSync(tmp, 0o755);
    fs.renameSync(tmp, binary);
  } finally {
    fs.rmSync(tmp, { force: true });
  }
}

async function main() {
  const args = process.argv.slice(2);
  if (args.length === 1 && args[0] === '--npm-install') return install();
  if (!fs.existsSync(binary)) await install();
  const child = spawn(binary, args, { stdio: 'inherit' });
  for (const sig of ['SIGINT', 'SIGTERM']) process.on(sig, () => child.kill(sig));
  child.on('error', e => { console.error(e.message); process.exit(1); });
  child.on('exit', code => process.exit(code === null ? 1 : code));
}

main().catch(e => { console.error('boatfactory: ' + e.message); process.exit(1); });
