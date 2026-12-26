const { SMTPServer } = require('smtp-server');
const { simpleParser } = require('mailparser');
const http = require('http');
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');

const addr = (a) => (a ? a.value.map((x) => ({ name: x.name || '', address: x.address || '' })) : []);

function extractOtp(subject, text, html) {
  const raw = text || String(html || '').replace(/<style[\s\S]*?<\/style>/gi, ' ').replace(/<script[\s\S]*?<\/script>/gi, ' ').replace(/<[^>]+>/g, ' ');
  const plain = raw
    .replace(/https?:\/\/\S+/gi, ' ')
    .replace(/:\d{2,5}\b/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
  const hay = `${subject || ''}\n${plain}`;
  if (!/\b(otp|one[- ]time|verification|verify|passcode|pin|access\s*code|login\s*code|security\s*code|auth(?:entication)?\s*code|kod\s*(?:pengesahan|otp|akses|keselamatan|log\s*masuk|laluan))\b/i.test(hay)) return '';
  const direct = plain.match(/(?:otp|code|kod|passcode|pin)\s*(?:is|ialah|anda|:|-|\s){0,12}\b(\d{4,8})\b/i);
  if (direct) return direct[1];
  const six = plain.match(/\b(\d{6})\b/);
  if (six) return six[1];
  const spaced = plain.match(/\b(\d(?:\s+\d){5})\b/);
  if (spaced) return spaced[1].replace(/\s+/g, '');
  const any = plain.match(/\b(\d{4,8})\b/);
  return any ? any[1] : '';
}

function start({ smtpPort = 1025, httpPort = 8025, host = '127.0.0.1', max = 500 } = {}) {
  const messages = [];
  const clients = new Set();
  const publicDir = path.join(__dirname, '../public');
  const assetsDir = path.join(publicDir, 'assets');
  const page = fs.readFileSync(path.join(publicDir, 'index.html'));
  const mime = { '.js': 'application/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.woff2': 'font/woff2', '.svg': 'image/svg+xml' };
  const emit = (ev, data) => clients.forEach((c) => c.write(`event: ${ev}\ndata: ${JSON.stringify(data)}\n\n`));
  const summary = (m) => ({
    id: m.id, from: m.from, to: m.to, subject: m.subject, date: m.date, size: m.size,
    attachments: m.attachments.length, snippet: m.snippet, otp: m.otp || '',
  });

  const smtp = new SMTPServer({
    authOptional: true,
    disabledCommands: ['STARTTLS'],
    size: 25 * 1024 * 1024,
    onAuth: (_a, _s, cb) => cb(null, { user: 'munumail' }),
    onData(stream, session, cb) {
      const chunks = [];
      stream.on('data', (c) => chunks.push(c));
      stream.on('end', async () => {
        try {
          const raw = Buffer.concat(chunks);
          const p = await simpleParser(raw);
          const text = p.text || '';
          const m = {
            id: crypto.randomUUID().slice(0, 8),
            from: addr(p.from)[0] || { name: '', address: session.envelope.mailFrom.address || '' },
            to: addr(p.to), cc: addr(p.cc),
            rcpt: session.envelope.rcptTo.map((r) => r.address),
            subject: p.subject || '(no subject)',
            date: (p.date || new Date()).toISOString(),
            size: raw.length,
            html: p.html || '', text,
            otp: extractOtp(p.subject, text, p.html),
            snippet: text.replace(/\s+/g, ' ').trim().slice(0, 120),
            headers: (p.headerLines || []).map((h) => h.line),
            attachments: (p.attachments || []).map((a) => ({
              filename: a.filename || 'attachment', contentType: a.contentType, size: a.size, content: a.content,
            })),
          };
          messages.unshift(m);
          if (messages.length > max) messages.length = max;
          emit('new', summary(m));
          cb();
        } catch (e) { cb(e); }
      });
    },
  });
  smtp.on('error', (e) => console.error('SMTP:', e.message));

  const json = (res, data, code = 200) => {
    res.writeHead(code, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify(data));
  };

  const web = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://x');
    const parts = url.pathname.split('/').filter(Boolean);
    if (parts[0] === 'assets') {
      const filePath = path.resolve(assetsDir, ...parts.slice(1));
      if (!filePath.startsWith(assetsDir + path.sep) || !fs.existsSync(filePath) || fs.statSync(filePath).isDirectory()) {
        res.writeHead(404);
        return res.end('Not found');
      }
      const ext = path.extname(filePath);
      res.writeHead(200, { 'Content-Type': mime[ext] || 'application/octet-stream', 'Cache-Control': 'public, max-age=86400' });
      return fs.createReadStream(filePath).pipe(res);
    }
    if (parts[0] !== 'api') {
      res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
      return res.end(page);
    }
    if (parts[1] === 'events') {
      res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-cache', Connection: 'keep-alive' });
      res.write(': ok\n\n');
      clients.add(res);
      return req.on('close', () => clients.delete(res));
    }
    if (parts[1] !== 'messages') return json(res, { error: 'Not found' }, 404);
    const id = parts[2];
    const m = id && messages.find((x) => x.id === id);
    if (req.method === 'GET' && !id) return json(res, messages.map(summary));
    if (req.method === 'DELETE' && !id) { messages.length = 0; emit('clear', {}); return json(res, { ok: true }); }
    if (!m) return json(res, { error: 'Message not found' }, 404);
    if (req.method === 'DELETE') {
      messages.splice(messages.indexOf(m), 1); emit('delete', { id }); return json(res, { ok: true });
    }
    if (parts[3] === 'attachments') {
      const a = m.attachments[+parts[4]];
      if (!a) return json(res, { error: 'Attachment not found' }, 404);
      res.writeHead(200, {
        'Content-Type': a.contentType,
        'Content-Disposition': `attachment; filename*=UTF-8''${encodeURIComponent(a.filename)}`,
      });
      return res.end(a.content);
    }
    const { attachments, ...rest } = m;
    json(res, { ...rest, attachments: attachments.map((a) => ({ filename: a.filename, contentType: a.contentType, size: a.size })) });
  });

  return new Promise((resolve, reject) => {
    smtp.once('error', reject);
    web.once('error', reject);
    smtp.listen(smtpPort, host, () => web.listen(httpPort, host, () => resolve({ smtp, web, messages })));
  });
}

module.exports = { start };
