# munumail

Peti mel SMTP tempatan untuk pembangunan. Tangkap semua email daripada aplikasi anda dan lihat dalam UI web moden. Port lalai sama seperti Mailpit: **SMTP 1025**, **UI 8025**.

![Paparan UI munumail](docs/preview.png)

## Muat Turun & Pasang

Keperluan: **Node.js 18+**.

### 1. Pasang terus dalam projek (disyorkan)

```bash
npm install -D github:nuzlee/munumail
```

Jalankan dengan:

```bash
npx munumail
```

Atau tambah skrip dalam `package.json` projek anda:

```json
{
  "scripts": {
    "mail": "munumail"
  }
}
```

Kemudian jalankan `npm run mail`.

### 2. Pasang secara global

```bash
npm install -g github:nuzlee/munumail
munumail
```

### 3. Muat turun manual (Git Clone)

```bash
git clone https://github.com/nuzlee/munumail.git
cd munumail
npm install
node bin/munumail.js
```

Selepas dijalankan, buka UI web di http://127.0.0.1:8025.

## Laravel

```env
MAIL_MAILER=smtp
MAIL_HOST=127.0.0.1
MAIL_PORT=1025
MAIL_USERNAME=null
MAIL_PASSWORD=null
MAIL_ENCRYPTION=null
```

Pilihan: tambah skrip `"mail": "munumail"` dalam `package.json` projek, kemudian `npm run mail`.

## Pilihan

| Bendera | Env | Lalai |
|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | 1025 |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | 8025 |
| `--host` | `MUNUMAIL_HOST` | 127.0.0.1 |
| `--max` | `MUNUMAIL_MAX` | 500 |

## API

`GET /api/messages`, `GET /api/messages/:id`, `DELETE /api/messages`, `DELETE /api/messages/:id`, `GET /api/events` (SSE).

## Nota

- Email disimpan dalam memori dan hilang bila munumail dimatikan.
- Hanya untuk pembangunan tempatan. Jangan dedahkan ke internet.
- Font Poppins (Google Fonts) dan ikon AnimateIcons (jsDelivr) dimuat melalui CDN; tanpa internet, UI tetap berfungsi dengan font sistem.
