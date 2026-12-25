# munumail

Peti mel SMTP tempatan untuk pembangunan. Tangkap semua email daripada aplikasi anda dan lihat dalam UI web moden. Port lalai sama seperti Mailpit: **SMTP 1025**, **UI 8025**.

![Paparan UI munumail](docs/preview.png)

## Cara Paling Senang Pasang & Auto-Run

Keperluan: **Node.js 18+**.

### Pilihan 1: Pasang dalam projek (Auto-Config & Auto-Run — tiada edit manual)

Jalankan 2 arahan ini sahaja dalam folder projek anda:

```bash
npm install -D github:nuzlee/munumail
npx munumail
```

Semuanya akan **dikonfigurasi secara automatik**:
- Mengemas kini tetapan SMTP dalam `.env` (`127.0.0.1:1025`) secara automatik.
- Menambah `"npx munumail"` ke dalam `composer.json` (`composer dev`) secara automatik untuk projek Laravel 11+ supaya ia **auto-run** setiap kali anda jalankan `composer dev`.
- Mencipta **layout email moden** (fon Poppins + AnimateIcons) di `resources/views/emails/layout.blade.php` (Laravel) atau `emails/layout.html` (projek lain).

Buka UI web di http://127.0.0.1:8025.

> Guna `npx munumail --no-config` jika tidak mahu auto-config.

### Pilihan 2: Sentiasa hidup di latar belakang (untuk semua projek / Laragon / XAMPP)

Pasang sekali sahaja secara global bersama PM2 — tidak perlu pasang dalam setiap projek:

```bash
npm install -g github:nuzlee/munumail pm2
pm2 start munumail --name munumail && pm2 save
```

> **Nota Laragon:** Matikan Mail Catcher / Mailpit terbina dalam Laragon terlebih dahulu supaya tidak bertembung pada port `1025` dan `8025`.

## Pilihan CLI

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

- **Penyimpanan:** Semua email disimpan dalam memori (RAM) dan dipadam apabila munumail dihentikan.
- **Keselamatan:** Untuk persekitaran pembangunan tempatan sahaja. Tidak sesuai digunakan pada production atau didedahkan kepada internet awam.
- **Mod Offline:** Font Poppins dan ikon AnimateIcons tersedia secara tempatan (`public/assets`), tanpa memerlukan sambungan internet.
- **Privasi:** Tiada pengumpulan data, analitik atau penjejakan pengguna.
- **Sasaran Pengguna:** Developer dan programmer.
- **Pembangun:** nuzlee.dev
