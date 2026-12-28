# 📬 MunuMail

**Pelayan SMTP tempatan untuk pembangun**

Tangkap, pratonton dan urus e-mel semasa pembangunan, tanpa pelayan mel sebenar.

🌐 [English](README.md) · **Bahasa Melayu**

![MunuMail Web UI](docs/preview.gif)

## ✨ Ciri Utama

- **Web UI Moden** – peti masuk responsif, tema terang/gelap
- **Masa Nyata** – status langsung, kiraan mesej baharu, SSE
- **Pratonton Responsif** – Desktop / Tablet / Mobile
- **Salin Pantas & Pintasan** – salin subjek, teks, headers; `/` cari, `Esc` kosongkan
- **Auto-Config** – tetapkan SMTP dalam `.env`, auto-run melalui `composer dev` (Laravel 11+)
- **Ringan & Luar Talian** – dalam RAM, tanpa pangkalan data, aset disertakan
- **Privasi Diutamakan** – tiada analitik atau penjejakan

---

## 🚀 Bermula

**Keperluan:** Node.js 18+ · Windows, Linux, macOS

> Di Windows, jalankan terminal sebagai **Administrator** supaya `hosts` (`127.0.0.1 munumail`) boleh dikemas kini secara automatik.

### Langkah 1: Pasang

Jalankan **satu** arahan dalam folder projek. Semua dikonfigurasi secara automatik.

```bash
npm install -D github:nuzlee/munumail && npx munumail
```

MunuMail secara automatik:

- Tetapkan SMTP dalam `.env` kepada `127.0.0.1:1025`
- Tambah auto-run pada `composer dev`
- Pasang layout e-mel moden (`resources/views/emails/layout.blade.php` untuk Laravel, `emails/layout.html` untuk projek lain)
- Tambah `127.0.0.1 munumail` ke hosts (Windows: jalankan sekali sebagai Administrator; Linux/macOS: `sudo`)

### Langkah 2: Buka peti masuk

🌐 http://127.0.0.1:8025 atau http://munumail:8025

### Langkah 3: Hantar e-mel

Hantar e-mel daripada aplikasi seperti biasa. Ia terus muncul dalam peti masuk.

### Langkah 4: Guna layout e-mel (pilihan)

- **Laravel:** `@extends('emails.layout')` bersama `@section('heading')`, `@section('content')`, dan pilihan `@section('cta_url')` / `@section('cta_text')`.
- **Projek lain:** ubah suai fail `emails/layout.html` yang dijana.
- Fail layout sedia ada tidak akan ditimpa.

Langkau auto-config: `npx munumail --no-config`

---

## 🖥️ Pemasangan Global

Pasang sekali, guna untuk semua projek.

| Platform | Arahan satu baris |
|---|---|
| **Windows** (Laragon / XAMPP / DevBox Pro) | `npm install -g https://github.com/nuzlee/munumail/tarball/main && munumail --autostart` |
| **Linux / macOS** | `npm install -g github:nuzlee/munumail && munumail` |

**Windows:**
- Bermula bersama stack anda, membebaskan port 1025 & 8025 dan membuka Web UI.
- Laragon: MunuMail ditambah ke `usr\Procfile` dan mana-mana mail relay yang menggunakan port 1025 & 8025 dikomen (sandaran: `Procfile.munumail.bak`). Mulakan semula Laragon.
- Guna URL tarball; pemasangan `github:` boleh meninggalkan folder kosong.
- Buang: `munumail --remove-autostart`

**Tetapan setiap projek:** pemasangan global tidak mengubah fail projek secara automatik. Jalankan sekali dalam setiap projek (tidak perlu pasang semula) untuk auto-config `.env`, `composer dev` dan pasang layout e-mel:

```bash
cd path/to/your-project && munumail
```

> `--autostart` hanya untuk Windows.

---

## 🛠️ Penyelesaian Masalah (Windows)

**EBUSY / EPERM semasa kemas kini:** buka PowerShell, kemudian jalankan satu arahan ini (henti MunuMail, pasang semula, aktif semula auto-run).

```powershell
Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'munumail') -or ($_.Name -eq 'cmd.exe' -and $_.CommandLine -match 'Procfile\.bat.*munumail') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; npm install -g https://github.com/nuzlee/munumail/tarball/main; if ($?) { munumail --autostart }
```

---

## ⚙️ Konfigurasi

| CLI | Pemboleh Ubah Env | Lalai | Keterangan |
|---|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | `1025` | Port SMTP |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | `8025` | Port Web UI |
| `--host` | `MUNUMAIL_HOST` | `127.0.0.1` | Alamat ikatan |
| `--max` | `MUNUMAIL_MAX` | `500` | Had e-mel disimpan |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Langkau auto-config |
| `--no-kill` | – | – | Kekalkan mail relay lain |
| `--no-open` | – | – | Jangan buka pelayar |
| `--autostart` / `--remove-autostart` | – | – | Tambah / buang auto-run (Windows) |

## 🔌 REST API

| Method | Endpoint | Keterangan |
|---|---|---|
| `GET` | `/api/messages` | Senarai e-mel |
| `GET` | `/api/messages/:id` | Butiran e-mel |
| `DELETE` | `/api/messages` | Padam semua |
| `DELETE` | `/api/messages/:id` | Padam satu |
| `GET` | `/api/events` | SSE masa nyata |

## 🔐 Keselamatan

- **Dalam RAM:** e-mel dipadam apabila MunuMail dihentikan.
- **Pembangunan sahaja:** bukan untuk production.
- **Rangkaian:** kekalkan `--host` pada `127.0.0.1`; `0.0.0.0` mendedahkan e-mel kepada rangkaian.

---

Sesuai untuk Laravel, PHP, Node.js, Laragon, XAMPP, DevBox Pro dan mana-mana aplikasi SMTP.

**Pembangun:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail

**Capture Emails. Preview Instantly. Develop Faster.**
