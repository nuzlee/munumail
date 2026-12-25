#!/usr/bin/env node
const { start } = require('../src/server');
const env = process.env;
const o = {
  smtpPort: +env.MUNUMAIL_SMTP_PORT || 1025,
  httpPort: +env.MUNUMAIL_HTTP_PORT || 8025,
  host: env.MUNUMAIL_HOST || '127.0.0.1',
  max: +env.MUNUMAIL_MAX || 500,
};
const a = process.argv.slice(2);
for (let i = 0; i < a.length; i++) {
  if (a[i] === '--smtp-port') o.smtpPort = +a[++i];
  else if (a[i] === '--http-port') o.httpPort = +a[++i];
  else if (a[i] === '--host') o.host = a[++i];
  else if (a[i] === '--max') o.max = +a[++i];
  else if (a[i] === '-h' || a[i] === '--help') {
    console.log(`munumail [pilihan]
  --smtp-port <n>   Port SMTP (lalai 1025)
  --http-port <n>   Port UI web (lalai 8025)
  --host <alamat>   Alamat bind (lalai 127.0.0.1; guna 0.0.0.0 untuk Docker/LAN)
  --max <n>         Bilangan maksimum email disimpan (lalai 500)`);
    process.exit(0);
  }
}
start(o).then(() => {
  console.log(`\n  munumail sedia\n  SMTP  ${o.host}:${o.smtpPort}\n  UI    http://${o.host === '0.0.0.0' ? 'localhost' : o.host}:${o.httpPort}\n`);
}).catch((e) => {
  if (e.code === 'EADDRINUSE') console.error(`Port ${e.port} sedang digunakan (Mailpit masih hidup?). Matikannya atau guna --smtp-port / --http-port.`);
  else console.error(e);
  process.exit(1);
});
