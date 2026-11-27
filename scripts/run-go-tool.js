const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');

const args = process.argv.slice(2);
const ignoreTrailingArgs = args[0] === '--no-files';
const cmd = ignoreTrailingArgs ? args[1] : args.join(' ');
if (!cmd) {
  console.error('Usage: node scripts/run-go-tool.js [--no-files] "<command>"');
  process.exit(1);
}

const env = { ...process.env };
const sep = path.delimiter;
const extraPaths = [];

let goBin = 'go';
if (process.platform === 'win32') {
  const defaultWinGo = 'C:\\Program Files\\Go\\bin';
  if (fs.existsSync(path.join(defaultWinGo, 'go.exe'))) {
    extraPaths.push(defaultWinGo);
    goBin = path.join(defaultWinGo, 'go.exe');
  }
}

try {
  const gopath = execFileSync(goBin, ['env', 'GOPATH'], { encoding: 'utf8', env }).trim();
  if (gopath) {
    extraPaths.push(path.join(gopath, 'bin'));
  }
} catch {
  // Fall back to existing PATH if go is not found
}

if (extraPaths.length > 0) {
  env.PATH = `${extraPaths.join(sep)}${sep}${env.PATH || ''}`;
}

const result = spawnSync(cmd, {
  stdio: 'inherit',
  shell: true,
  env,
});

if (result.error) {
  console.error(result.error.message);
  process.exit(1);
}

process.exit(result.status ?? 1);
