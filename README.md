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

## Auto-run

`munumail` tidak bermula secara automatik bersama Laragon/XAMPP seperti Mailpit, tetapi anda boleh jadikannya auto-run dengan salah satu cara berikut:

### 1. Laravel 11+ (`composer dev`)

Tambah `"npx munumail"` ke dalam skrip `dev` di `composer.json`:

```json
"dev": [
  "Composer\\Config::disableProcessTimeout",
  "npx concurrently -c \"#93c5fd,#c4b5fd,#fb7185,#fdba74,#34d399\" \"php artisan serve\" \"php artisan queue:listen --tries=1\" \"php artisan pail --timeout=0\" \"npm run dev\" \"npx munumail\" --names=server,queue,logs,vite,mail"
]
```

### 2. Projek Node (`package.json`)

Gabungkan bersama pelayan pembangunan menggunakan `concurrently`:

```bash
npm install -D concurrently
```

```json
{
  "scripts": {
    "dev": "concurrently \"vite\" \"munumail\""
  }
}
```

### 3. Latar Belakang (PM2 — alternatif servis Laragon/XAMPP)

```bash
npm install -g github:nuzlee/munumail pm2
pm2 start munumail --name munumail
pm2 save
```

> **Nota Laragon:** Matikan *Mail Catcher / Mailpit* terbina dalam Laragon terlebih dahulu supaya tidak bertembung port `1025` dan `8025` (atau tukar port `munumail` dengan `--smtp-port` / `--http-port`).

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
