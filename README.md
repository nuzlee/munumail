# munumail

Peti mel SMTP tempatan untuk pembangunan. Tangkap semua email daripada aplikasi anda dan lihat dalam UI web moden. Port lalai sama seperti Mailpit: **SMTP 1025**, **UI 8025**.

## Pasang

```bash
npm install -D github:USERNAME/munumail
npx munumail
```

Atau global: `npm i -g github:USERNAME/munumail` kemudian `munumail`.

Buka http://127.0.0.1:8025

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
- Font Poppins dimuat dari Google Fonts; tanpa internet, UI guna font sistem.
