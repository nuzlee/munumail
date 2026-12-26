# 📬 MunuMail

**Local SMTP server for developers · Pelayan SMTP tempatan untuk pembangun**

Capture, preview and manage emails during development, with no real mail server needed. Tangkap, pratonton dan urus e-mel semasa pembangunan, tanpa pelayan mel sebenar.

![MunuMail Web UI](docs/preview.gif)

---

## ✨ Features · Ciri Utama

| English | Bahasa Melayu |
|---|---|
| **Modern Web UI** – responsive inbox, light/dark theme | **Web UI Moden** – peti masuk responsif, tema terang/gelap |
| **Real-Time** – live status, unread counter, SSE updates | **Masa Nyata** – status langsung, kiraan mesej baharu, SSE |
| **Responsive Preview** – Desktop / Tablet / Mobile | **Pratonton Responsif** – Desktop / Tablet / Mobile |
| **Quick Copy & Shortcuts** – copy subject, text, headers; `/` search, `Esc` clear | **Salin Pantas & Pintasan** – salin subjek, teks, headers; `/` cari, `Esc` kosongkan |
| **Auto-Config** – sets SMTP in `.env`, auto-runs with `composer dev` (Laravel 11+) | **Auto-Config** – tetapkan SMTP dalam `.env`, auto-run melalui `composer dev` (Laravel 11+) |
| **Lightweight & Offline** – in-memory, no database, bundled assets | **Ringan & Luar Talian** – dalam RAM, tanpa pangkalan data, aset disertakan |
| **Privacy First** – no analytics or tracking | **Privasi Diutamakan** – tiada analitik atau penjejakan |

---

## 🚀 Getting Started · Bermula

**Requires · Keperluan:** Node.js 18+ · Windows, Linux, macOS

### Step 1 · Langkah 1: Install · Pasang

Run one command in your project folder. Everything is configured automatically. Jalankan satu arahan dalam folder projek. Semua dikonfigurasi secara automatik.

```bash
npm install -D github:nuzlee/munumail && npx munumail
```

MunuMail automatically · MunuMail secara automatik:
- Sets SMTP in `.env` to `127.0.0.1:1025` · Tetapkan SMTP dalam `.env` kepada `127.0.0.1:1025`
- Adds auto-run to `composer dev` · Tambah auto-run pada `composer dev`
- Installs a modern email layout (`resources/views/emails/layout.blade.php` for Laravel, `emails/layout.html` for other projects) · Pasang layout e-mel moden (`resources/views/emails/layout.blade.php` untuk Laravel, `emails/layout.html` untuk projek lain)
- Adds `127.0.0.1 munumail` to `hosts` (Windows: run once as Administrator; Linux/macOS: `sudo`) · Tambah `127.0.0.1 munumail` ke `hosts` (Windows: jalankan sekali sebagai Administrator; Linux/macOS: `sudo`)

### Step 2 · Langkah 2: Open the inbox · Buka peti masuk

🌐 http://127.0.0.1:8025 or · atau http://munumail:8025

### Step 3 · Langkah 3: Send an email · Hantar e-mel

Send mail from your app as usual. It appears in the inbox instantly. Hantar e-mel daripada aplikasi seperti biasa. Ia terus muncul dalam peti masuk.

### Step 4 · Langkah 4: Use the email layout (optional) · Guna layout e-mel (pilihan)

- **Laravel:** `@extends('emails.layout')` with `@section('heading')`, `@section('content')`, and optional `@section('cta_url')` / `@section('cta_text')`.
- **Other projects · Projek lain:** edit the generated `emails/layout.html`. · Ubah suai fail `emails/layout.html` yang dijana.
- Existing layout files are never overwritten. · Fail layout sedia ada tidak ditimpa.

Skip auto-config · Langkau auto-config: `npx munumail --no-config`

---

## 🖥️ Global Install · Pemasangan Global

Install once, use for every project. · Pasang sekali, guna untuk semua projek.

| Platform | One-line command · Arahan satu baris |
|---|---|
| Windows (Laragon / XAMPP / DevBox Pro) | `npm install -g https://github.com/nuzlee/munumail/tarball/main && munumail --autostart` |
| Linux / macOS | `npm install -g github:nuzlee/munumail && munumail` |

**Windows:**
- Starts automatically with your stack, frees ports `1025` & `8025` and opens the Web UI. Bermula bersama stack, membebaskan port `1025` & `8025` dan membuka Web UI.
- Laragon: MunuMail is added to `usr\Procfile` and Mailpit is commented out (backup: `Procfile.munumail.bak`). Restart Laragon afterwards. Laragon: MunuMail ditambah ke `usr\Procfile` dan Mailpit dikomen (sandaran: `Procfile.munumail.bak`). Mulakan semula Laragon.
- Use the tarball URL; `github:` installs may leave an empty folder. Guna URL tarball; pemasangan `github:` boleh meninggalkan folder kosong.
- Remove · Buang: `munumail --remove-autostart`

**Per-project setup · Tetapan setiap projek:** global install does not modify project files automatically. Run this once inside each project (no reinstall needed) to auto-configure `.env`, `composer dev` and install the email layout: Pemasangan global tidak mengubah fail projek secara automatik. Jalankan sekali dalam setiap projek (tidak perlu pasang semula) untuk auto-config `.env`, `composer dev` dan pasang layout e-mel:

```bash
cd path/to/your-project && munumail
```

`--autostart` is Windows-only. · `--autostart` hanya untuk Windows.

---

## 🛠️ Troubleshooting (Windows) · Penyelesaian Masalah

**`EBUSY` / `EPERM` on update · semasa kemas kini:** open PowerShell, then run this single command (stops MunuMail, reinstalls, re-enables auto-run). Buka PowerShell, kemudian jalankan satu arahan ini (henti MunuMail, pasang semula, aktif semula auto-run).

```powershell
Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'munumail') -or ($_.Name -eq 'cmd.exe' -and $_.CommandLine -match 'Procfile\.bat.*munumail') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; npm install -g https://github.com/nuzlee/munumail/tarball/main; if ($?) { munumail --autostart }
```

---

## ⚙️ Configuration · Konfigurasi

| CLI | Env Variable | Default | Description · Keterangan |
|---|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | `1025` | SMTP port · Port SMTP |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | `8025` | Web UI port · Port Web UI |
| `--host` | `MUNUMAIL_HOST` | `127.0.0.1` | Bind address · Alamat ikatan |
| `--max` | `MUNUMAIL_MAX` | `500` | Max emails · Had e-mel |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Skip auto-config · Langkau auto-config |
| `--no-kill` | – | – | Keep other mail relays · Kekalkan mail relay lain |
| `--no-open` | – | – | Don't open browser · Jangan buka pelayar |
| `--autostart` / `--remove-autostart` | – | – | Add / remove auto-run (Windows) · Tambah / buang auto-run (Windows) |

---

## 🔌 REST API

| Method | Endpoint | Description · Keterangan |
|---|---|---|
| `GET` | `/api/messages` | List emails · Senarai e-mel |
| `GET` | `/api/messages/:id` | Email details · Butiran e-mel |
| `DELETE` | `/api/messages` | Delete all · Padam semua |
| `DELETE` | `/api/messages/:id` | Delete one · Padam satu |
| `GET` | `/api/events` | Real-time SSE · SSE masa nyata |

---

## 🔐 Security · Keselamatan

- **In-memory:** emails are erased when MunuMail stops. · E-mel dipadam apabila MunuMail dihentikan.
- **Development only:** not for production. · Untuk pembangunan sahaja.
- **Network:** keep `--host` at `127.0.0.1`; `0.0.0.0` exposes emails to your network. · Kekalkan `--host` pada `127.0.0.1`; `0.0.0.0` mendedahkan e-mel kepada rangkaian.

---

Works with Laravel, PHP, Node.js, Laragon, XAMPP, DevBox Pro and any SMTP-capable app. Sesuai untuk Laravel, PHP, Node.js, Laragon, XAMPP, DevBox Pro dan mana-mana aplikasi SMTP.

**Developer:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail

**Capture Emails. Preview Instantly. Develop Faster.**
