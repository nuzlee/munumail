# munumail

Peti mel SMTP tempatan untuk pembangunan. Tangkap semua email daripada aplikasi anda dan lihat dalam UI web moden. Port lalai sama seperti Mailpit: **SMTP 1025**, **UI 8025**.

![Paparan UI munumail](docs/preview.png)

## Muat Turun & Pasang

Keperluan: **Node.js 18+**.

### 1. Pasang terus dalam projek (disyorkan — auto-config)

```bash
npm install -D github:nuzlee/munumail
npx munumail
```

Apabila `npx munumail` dijalankan dalam folder projek anda, ia akan **auto-config secara automatik**:
- Mengemas kini tetapan SMTP (`MAIL_MAILER`, `MAIL_HOST`, `MAIL_PORT`, dll.) dalam `.env` secara automatik jika projek mempunyai `.env` (seperti Laravel).
- Mencipta **layout email moden** (dengan fon Poppins & ikon `@animateicons/vanilla` Lucide yang beranimasi apabila di-hover):
  - **Laravel:** `resources/views/emails/layouts/munumail.blade.php`
  - **Projek lain:** `emails/munumail-layout.html`
- Guna `npx munumail --no-config` jika tidak mahu auto-config.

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

Jika `.env` sudah ada, `npx munumail` akan kemas kini tetapan ini secara automatik:

```env
MAIL_MAILER=smtp
MAIL_HOST=127.0.0.1
MAIL_PORT=1025
MAIL_USERNAME=null
MAIL_PASSWORD=null
MAIL_ENCRYPTION=null
```

## Auto-Run (Cara Paling Senang)

### 1. Auto-run bersama projek (Laravel `composer dev` / `npm run dev`)

Dalam projek **Laravel 11+**, tambah `"npx munumail"` ke dalam skrip `"dev"` di `composer.json` supaya ia hidup sekali bila anda jalankan `composer dev`:

```json
"dev": [
    "Composer\\Config::disableProcessTimeout",
    "npx concurrently -c \"#93c5fd,#c4b5fd,#fb7185,#fdba74\" \"php artisan serve\" \"php artisan queue:listen --tries=1\" \"npm run dev\" \"npx munumail\" --names=server,queue,vite,mail"
]
```

### 2. Sentiasa hidup di latar belakang (seperti Laragon/XAMPP Mailpit)

Pasang secara global bersama **PM2** (2 arahan sahaja):

```bash
npm install -g github:nuzlee/munumail pm2
pm2 start munumail --name munumail && pm2 save
```

> **Nota Laragon:** Matikan Mail Catcher / Mailpit terbina dalam Laragon terlebih dahulu supaya tidak bertembung pada port `1025` dan `8025`.

## Pilihan

| Bendera | Env | Lalai |
|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | 1025 |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | 8025 |
| `--host` | `MUNUMAIL_HOST` | 127.0.0.1 |
| `--max` | `MUNUMAIL_MAX` | 500 |
| `--no-config` | — | Langkau auto-config projek |

## API

`GET /api/messages`, `GET /api/messages/:id`, `DELETE /api/messages`, `DELETE /api/messages/:id`, `GET /api/events` (SSE).

## Nota

- Email disimpan dalam memori dan hilang bila munumail dimatikan.
- Hanya untuk pembangunan tempatan. Jangan dedahkan ke internet.
- Font Poppins (Google Fonts) dan ikon AnimateIcons (jsDelivr) dimuat melalui CDN; tanpa internet, UI tetap berfungsi dengan font sistem.
