#!/usr/bin/env node
const fs = require('fs');
const os = require('os');
const path = require('path');
const { execSync, execFileSync, spawn } = require('child_process');
const { renderEmailLayout } = require('../src/email-layout');
const env = process.env;
const o = {
  smtpPort: +env.MUNUMAIL_SMTP_PORT || 1025,
  httpPort: +env.MUNUMAIL_HTTP_PORT || 8025,
  host: env.MUNUMAIL_HOST || '127.0.0.1',
  max: +env.MUNUMAIL_MAX || 500,
  autoConfig: !env.MUNUMAIL_NO_CONFIG,
  autoKill: true,
  autoOpen: !env.CI,
  watch: false,
  installAutostart: false,
  removeAutostart: false,
  postinstall: false,
};
const a = process.argv.slice(2);
for (let i = 0; i < a.length; i++) {
  if (a[i] === '--smtp-port') o.smtpPort = +a[++i];
  else if (a[i] === '--http-port') o.httpPort = +a[++i];
  else if (a[i] === '--host') o.host = a[++i];
  else if (a[i] === '--max') o.max = +a[++i];
  else if (a[i] === '--no-config') o.autoConfig = false;
  else if (a[i] === '--no-kill') o.autoKill = false;
  else if (a[i] === '--no-open') o.autoOpen = false;
  else if (a[i] === '--watch') o.watch = true;
  else if (a[i] === '--autostart') o.installAutostart = true;
  else if (a[i] === '--remove-autostart') o.removeAutostart = true;
  else if (a[i] === '--postinstall') o.postinstall = true;
  else if (a[i] === '-h' || a[i] === '--help') {
    console.log(`munumail [pilihan]
  --smtp-port <n>     Port SMTP (lalai 1025)
  --http-port <n>     Port UI web (lalai 8025)
  --host <alamat>     Alamat bind (lalai 127.0.0.1; guna 0.0.0.0 untuk Docker/LAN)
  --max <n>           Bilangan maksimum email disimpan (lalai 500)
  --no-config         Langkau auto-config package.json dan .env projek
  --no-kill           Langkau auto-kill mail relay pada port yang bertembung
  --no-open           Jangan buka pelayar secara automatik
  --autostart         Pasang auto-run bila Laragon/XAMPP/DevBox Pro dibuka (Windows)
  --remove-autostart  Buang auto-run Laragon/XAMPP/DevBox Pro (Windows)`);
    process.exit(0);
  }
}

function laragonProcfilePath() {
  if (process.platform !== 'win32') return null;
  for (const drive of ['C:', 'D:', 'E:']) {
    const p = path.join(drive, 'laragon', 'usr', 'Procfile');
    if (fs.existsSync(p)) return p;
  }
  return null;
}

function setLaragonProcfileEntry(enable) {
  if (enable && /[\\/](_npx|_cacache)[\\/]/i.test(__filename)) return;
  const procfile = laragonProcfilePath();
  if (!procfile) return;
  try {
    const raw = fs.readFileSync(procfile, 'utf8');
    const eol = raw.includes('\r\n') ? '\r\n' : '\n';
    const lines = raw.split(/\r?\n/).filter((l) => !/^\s*munumail\s*:/i.test(l));
    while (lines.length && lines[lines.length - 1].trim() === '') lines.pop();
    if (enable) {
      const prefix = path.resolve(__dirname, '..', '..', '..');
      if (!fs.existsSync(path.join(prefix, 'munumail.cmd'))) return;
      lines.push(`Munumail : autorun munumail.cmd MUNUMAIL_NO_CONFIG=1 PWD=${prefix}`);
    }
    const next = lines.join(eol) + eol;
    if (next !== raw) {
      fs.writeFileSync(procfile, next, 'utf8');
      console.log(`  Auto-config: ${enable ? 'tambah' : 'buang'} Munumail dalam Laragon Procfile (${procfile})`);
    }
  } catch {}
}

const MAIL_RELAYS = ['mailpit.exe', 'mailhog.exe', 'mailcatcher.exe'];

function disableLaragonMailRelays() {
  if (process.platform !== 'win32') return;
  for (const drive of ['C:', 'D:', 'E:']) {
    const procfile = path.join(drive, 'laragon', 'usr', 'Procfile');
    if (!fs.existsSync(procfile)) continue;
    try {
      const raw = fs.readFileSync(procfile, 'utf8');
      const eol = raw.includes('\r\n') ? '\r\n' : '\n';
      let changed = false;
      const next = raw.split(/\r?\n/).map((line) => {
        if (/^\s*(mailpit|mailhog|mailcatcher)(\.exe|\s+admin)?\s*:/i.test(line)) {
          changed = true;
          return `; ${line.trim()}  ; disabled by munumail`;
        }
        return line;
      }).join(eol);
      if (changed) {
        fs.writeFileSync(procfile + '.munumail.bak', raw, 'utf8');
        fs.writeFileSync(procfile, next, 'utf8');
        console.log(`  Auto-config: disable mail relay (1025 & 8025) dalam Laragon (${procfile})`);
      }
    } catch {}
    break;
  }
}

function autoConfig() {
  const cwd = process.cwd();
  const smtpHost = o.host === '0.0.0.0' ? '127.0.0.1' : o.host;
  let isSelf = false;
  try {
    const pkgPath = path.join(cwd, 'package.json');
    if (fs.existsSync(pkgPath)) {
      const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf8'));
      isSelf = pkg.name === 'munumail';
      if (!isSelf) {
        pkg.scripts = pkg.scripts || {};
        if (!pkg.scripts.mail) {
          pkg.scripts.mail = 'munumail';
          fs.writeFileSync(pkgPath, JSON.stringify(pkg, null, 2) + '\n', 'utf8');
          console.log('  Auto-config: tambah skrip "mail": "munumail" dalam package.json');
        }
      }
    }
  } catch {}
  try {
    const envPath = path.join(cwd, '.env');
    if (fs.existsSync(envPath)) {
      let raw = fs.readFileSync(envPath, 'utf8');
      if (/^MAIL_(MAILER|HOST)=/m.test(raw)) {
        const updates = {
          MAIL_MAILER: 'smtp',
          MAIL_HOST: smtpHost,
          MAIL_PORT: String(o.smtpPort),
          MAIL_USERNAME: 'null',
          MAIL_PASSWORD: 'null',
          MAIL_ENCRYPTION: 'null',
        };
        let next = raw;
        for (const [k, v] of Object.entries(updates)) {
          const re = new RegExp(`^${k}=.*$`, 'm');
          if (re.test(next)) next = next.replace(re, `${k}=${v}`);
        }
        if (next !== raw) {
          fs.writeFileSync(envPath, next, 'utf8');
          console.log(`  Auto-config: kemas kini tetapan SMTP dalam .env (${smtpHost}:${o.smtpPort})`);
        }
      }
    }
  } catch {}
  try {
    if (!isSelf) {
      const isLaravel = fs.existsSync(path.join(cwd, 'artisan')) || fs.existsSync(path.join(cwd, 'resources', 'views'));
      const layoutPath = isLaravel
        ? path.join(cwd, 'resources', 'views', 'emails', 'layout.blade.php')
        : path.join(cwd, 'emails', 'layout.html');
      if (!fs.existsSync(layoutPath)) {
        fs.mkdirSync(path.dirname(layoutPath), { recursive: true });
        fs.writeFileSync(layoutPath, renderEmailLayout(isLaravel), 'utf8');
        console.log(`  Auto-config: cipta layout email moden di ${path.relative(cwd, layoutPath)}`);
      }
      const composerPath = path.join(cwd, 'composer.json');
      if (isLaravel && fs.existsSync(composerPath)) {
        const composer = JSON.parse(fs.readFileSync(composerPath, 'utf8'));
        const dev = composer.scripts && composer.scripts.dev;
        if (Array.isArray(dev)) {
          const idx = dev.findIndex((s) => typeof s === 'string' && s.includes('concurrently') && !s.includes('munumail'));
          if (idx !== -1) {
            let cmd = dev[idx];
            if (cmd.includes('--names=')) {
              cmd = cmd.replace(/--names=([^\s]+)/, '--names=$1,mail').replace(/\s+--names=/, ' "npx munumail" --names=');
            } else {
              cmd += ' "npx munumail"';
            }
            dev[idx] = cmd;
            fs.writeFileSync(composerPath, JSON.stringify(composer, null, 4) + '\n', 'utf8');
            console.log('  Auto-config: tambah auto-run "npx munumail" dalam composer.json (composer dev)');
          }
        }
      }
    }
  } catch {}
  try {
    const hostsPath = process.platform === 'win32'
      ? path.join(process.env.SystemRoot || 'C:\\Windows', 'System32', 'drivers', 'etc', 'hosts')
      : '/etc/hosts';
    if (fs.existsSync(hostsPath)) {
      const hosts = fs.readFileSync(hostsPath, 'utf8');
      if (!/^\s*127\.0\.0\.1\s+.*\bmunumail\b/m.test(hosts)) {
        try {
          const eol = process.platform === 'win32' ? '\r\n' : '\n';
          const prefix = hosts.endsWith('\n') ? '' : eol;
          fs.appendFileSync(hostsPath, `${prefix}127.0.0.1 munumail${eol}`, 'utf8');
          console.log('  Auto-config: tambah "127.0.0.1 munumail" dalam hosts');
        } catch (e) {
          if (e.code === 'EACCES' || e.code === 'EPERM') {
            console.log('  Nota: jalankan sekali sebagai Administrator untuk auto-tambah "127.0.0.1 munumail" ke hosts');
          }
        }
      }
    }
  } catch {}
  disableLaragonMailRelays();
  setLaragonProcfileEntry(true);
}

function getPortPids(port) {
  const pids = new Set();
  try {
    if (process.platform === 'win32') {
      const out = execFileSync('netstat', ['-ano', '-p', 'tcp'], { encoding: 'utf8', windowsHide: true, stdio: ['ignore', 'pipe', 'ignore'] });
      for (const line of out.split(/\r?\n/)) {
        const cols = line.trim().split(/\s+/);
        if (cols.length >= 5 && cols[3] === 'LISTENING' && cols[1].endsWith(`:${port}`)) {
          const pid = +cols[4];
          if (pid && pid !== process.pid) pids.add(pid);
        }
      }
    } else {
      const out = execSync(`lsof -ti tcp:${port} -sTCP:LISTEN`, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] });
      for (const line of out.split(/\r?\n/)) {
        const pid = +line.trim();
        if (pid && pid !== process.pid) pids.add(pid);
      }
    }
  } catch {}
  return [...pids];
}

function autoKillPorts(ports) {
  let killed = 0;
  if (process.platform === 'win32') {
    for (const exe of MAIL_RELAYS) {
      try {
        execFileSync('taskkill', ['/IM', exe, '/F'], { windowsHide: true, stdio: 'ignore' });
        console.log(`  Auto-kill: hentikan ${exe}`);
        killed++;
      } catch {}
    }
  }
  for (const port of [...new Set(ports)]) {
    for (const pid of getPortPids(port)) {
      try {
        if (process.platform === 'win32') {
          execFileSync('taskkill', ['/PID', String(pid), '/F'], { windowsHide: true, stdio: 'ignore' });
        } else {
          process.kill(pid, 'SIGKILL');
        }
        console.log(`  Auto-kill: hentikan mail relay pada port ${port} (PID ${pid})`);
        killed++;
      } catch {}
    }
  }
  return killed;
}

function openBrowser(url) {
  try {
    const cmd = process.platform === 'win32' ? 'cmd' : process.platform === 'darwin' ? 'open' : 'xdg-open';
    const args = process.platform === 'win32' ? ['/c', 'start', '', url] : [url];
    spawn(cmd, args, { detached: true, stdio: 'ignore', windowsHide: true }).unref();
  } catch {}
}

function getRunningProcesses() {
  try {
    return execFileSync('tasklist', ['/NH', '/FO', 'CSV'], { encoding: 'utf8', windowsHide: true, stdio: ['ignore', 'pipe', 'ignore'] });
  } catch {
    return '';
  }
}

function isDevStackRunning(procs = getRunningProcesses()) {
  return /"(laragon|xampp-control|devbox(\s*pro)?)\.exe"/i.test(procs);
}

function killMailRelays(procs = getRunningProcesses()) {
  let killed = false;
  for (const exe of MAIL_RELAYS) {
    if (!new RegExp(`"${exe.replace('.', '\\.')}"`, 'i').test(procs)) continue;
    try {
      execFileSync('taskkill', ['/IM', exe, '/F'], { windowsHide: true, stdio: 'ignore' });
      killed = true;
    } catch {}
  }
  return killed;
}

function handleAutostart() {
  if (process.platform !== 'win32') {
    console.error('  --autostart hanya disokong pada Windows (Laragon/XAMPP/DevBox Pro).');
    process.exit(1);
  }
  const startupDir = path.join(env.APPDATA || '', 'Microsoft', 'Windows', 'Start Menu', 'Programs', 'Startup');
  const vbsPath = path.join(startupDir, 'munumail-autostart.vbs');
  if (o.removeAutostart) {
    if (fs.existsSync(vbsPath)) fs.unlinkSync(vbsPath);
    console.log('  Auto-start Laragon/XAMPP/DevBox Pro telah dibuang.');
    setLaragonProcfileEntry(false);
    process.exit(0);
  }
  disableLaragonMailRelays();
  setLaragonProcfileEntry(true);
  const nodeExe = process.execPath.replace(/"/g, '""');
  const scriptPath = __filename.replace(/"/g, '""');
  const vbs = `Set sh = CreateObject("WScript.Shell")\r\nsh.Run """${nodeExe}"" ""${scriptPath}"" --watch", 0, False\r\n`;
  fs.writeFileSync(vbsPath, vbs, 'utf8');
  spawn(process.execPath, [__filename, '--watch'], { detached: true, stdio: 'ignore', windowsHide: true }).unref();
  console.log(`  Auto-start dipasang: ${vbsPath}`);
  console.log('  Setiap kali Laragon, XAMPP, atau DevBox Pro dibuka, munumail akan auto-run dan buka pelayar secara automatik.');
  process.exit(0);
}

if (o.postinstall) {
  try {
    const inTempCache = /_cacache|git-clone/i.test(__filename);
    if (!inTempCache && process.platform === 'win32' && env.npm_config_global === 'true' && !env.CI) {
      handleAutostart();
    }
  } catch {}
  process.exit(0);
}

if (o.installAutostart || o.removeAutostart) handleAutostart();

if (o.watch) {
  disableLaragonMailRelays();
  setLaragonProcfileEntry(true);
  const lockPath = path.join(os.tmpdir(), 'munumail-watch.pid');
  try {
    if (fs.existsSync(lockPath)) {
      const oldPid = +fs.readFileSync(lockPath, 'utf8').trim();
      if (oldPid && oldPid !== process.pid) {
        try { process.kill(oldPid, 0); process.exit(0); } catch {}
      }
    }
    fs.writeFileSync(lockPath, String(process.pid), 'utf8');
  } catch {}
  process.on('exit', () => { try { if (+fs.readFileSync(lockPath, 'utf8').trim() === process.pid) fs.unlinkSync(lockPath); } catch {} });

  let child = null;
  let opened = false;
  const tick = () => {
    const procs = getRunningProcesses();
    const up = isDevStackRunning(procs);
    if (up) killMailRelays(procs);
    if (up && !child) {
      if (getPortPids(o.httpPort).length) return;
      const args = [__filename, '--no-config'];
      if (opened) args.push('--no-open');
      opened = true;
      child = spawn(process.execPath, args, { stdio: 'ignore', windowsHide: true });
      child.on('exit', () => { child = null; });
    } else if (!up && child) {
      try { child.kill(); } catch {}
      child = null;
      opened = false;
    } else if (!up) {
      opened = false;
    }
  };
  tick();
  setInterval(tick, 3000);
} else {
  if (o.autoConfig) autoConfig();
  const killed = o.autoKill ? autoKillPorts([o.smtpPort, o.httpPort]) : 0;

  (killed ? new Promise((r) => setTimeout(r, 300)) : Promise.resolve())
    .then(() => require('../src/server').start(o))
    .then(() => {
      const hostDisplay = o.host === '0.0.0.0' ? 'localhost' : o.host;
      let hasHostsEntry = false;
      try {
        const hostsPath = process.platform === 'win32'
          ? path.join(process.env.SystemRoot || 'C:\\Windows', 'System32', 'drivers', 'etc', 'hosts')
          : '/etc/hosts';
        hasHostsEntry = fs.existsSync(hostsPath) && /^\s*127\.0\.0\.1\s+.*\bmunumail\b/m.test(fs.readFileSync(hostsPath, 'utf8'));
      } catch {}
      const uiUrl = hasHostsEntry ? `http://munumail:${o.httpPort}` : `http://${hostDisplay}:${o.httpPort}`;
      console.log(`\n  munumail sedia\n  SMTP  ${o.host}:${o.smtpPort}\n  UI    http://${hostDisplay}:${o.httpPort}${hasHostsEntry ? `\n        http://munumail:${o.httpPort}` : ''}\n`);
      if (o.autoOpen) openBrowser(uiUrl);
    }).catch((e) => {
      if (e.code === 'EADDRINUSE') console.error(`Port ${e.port} sedang digunakan oleh mail relay lain. Matikannya atau guna --smtp-port / --http-port.`);
      else console.error(e);
      process.exit(1);
    });
}
