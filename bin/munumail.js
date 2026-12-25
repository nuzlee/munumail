#!/usr/bin/env node
const fs = require('fs');
const path = require('path');
const { start } = require('../src/server');
const { bladeLayout, htmlLayout } = require('../src/layout');
const env = process.env;
const o = {
  smtpPort: +env.MUNUMAIL_SMTP_PORT || 1025,
  httpPort: +env.MUNUMAIL_HTTP_PORT || 8025,
  host: env.MUNUMAIL_HOST || '127.0.0.1',
  max: +env.MUNUMAIL_MAX || 500,
  autoConfig: true,
};
const a = process.argv.slice(2);
for (let i = 0; i < a.length; i++) {
  if (a[i] === '--smtp-port') o.smtpPort = +a[++i];
  else if (a[i] === '--http-port') o.httpPort = +a[++i];
  else if (a[i] === '--host') o.host = a[++i];
  else if (a[i] === '--max') o.max = +a[++i];
  else if (a[i] === '--no-config') o.autoConfig = false;
  else if (a[i] === '-h' || a[i] === '--help') {
    console.log(`munumail [pilihan]
  --smtp-port <n>   Port SMTP (lalai 1025)
  --http-port <n>   Port UI web (lalai 8025)
  --host <alamat>   Alamat bind (lalai 127.0.0.1; guna 0.0.0.0 untuk Docker/LAN)
  --max <n>         Bilangan maksimum email disimpan (lalai 500)
  --no-config       Langkau auto-config package.json dan .env projek`);
    process.exit(0);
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
  if (isSelf) return;
  try {
    const viewsDir = path.join(cwd, 'resources', 'views');
    if (fs.existsSync(viewsDir)) {
      const target = path.join(viewsDir, 'emails', 'layouts', 'munumail.blade.php');
      if (!fs.existsSync(target)) {
        fs.mkdirSync(path.dirname(target), { recursive: true });
        fs.writeFileSync(target, bladeLayout, 'utf8');
        console.log('  Auto-config: cipta layout email di resources/views/emails/layouts/munumail.blade.php');
      }
    } else if (fs.existsSync(path.join(cwd, 'package.json'))) {
      const target = path.join(cwd, 'emails', 'munumail-layout.html');
      if (!fs.existsSync(target)) {
        fs.mkdirSync(path.dirname(target), { recursive: true });
        fs.writeFileSync(target, htmlLayout, 'utf8');
        console.log('  Auto-config: cipta layout email di emails/munumail-layout.html');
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
}

if (o.autoConfig) autoConfig();

start(o).then(() => {
  console.log(`\n  munumail sedia\n  SMTP  ${o.host}:${o.smtpPort}\n  UI    http://${o.host === '0.0.0.0' ? 'localhost' : o.host}:${o.httpPort}\n`);
}).catch((e) => {
  if (e.code === 'EADDRINUSE') console.error(`Port ${e.port} sedang digunakan (Mailpit masih hidup?). Matikannya atau guna --smtp-port / --http-port.`);
  else console.error(e);
  process.exit(1);
});
