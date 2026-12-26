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

## 🚀 Quick Start · Pemasangan Pantas

**Requires · Keperluan:** Node.js 18+ · **OS:** Windows, Linux, macOS (Macintosh)

### Per project (recommended) · Dalam projek (disyorkan)

```bash
npm install -D github:nuzlee/munumail && npx munumail
```

Automatically · Secara automatik:
- Sets SMTP in `.env` to `127.0.0.1:1025` · Tetapkan SMTP dalam `.env` kepada `127.0.0.1:1025`
- Adds auto-run to `composer dev` · Tambah auto-run pada `composer dev`
- Generates a modern email layout automatically (`resources/views/emails/layout.blade.php` for Laravel or `emails/layout.html`) · Auto-install & jana layout e-mel moden (`resources/views/emails/layout.blade.php` untuk Laravel atau `emails/layout.html`)
- Adds `127.0.0.1 munumail` to `hosts` (run once as Administrator) · Tambah `127.0.0.1 munumail` ke `hosts` (jalankan sekali sebagai Administrator)

**Email Layout (auto-installed) · Cara guna layout e-mel:**
- For **Laravel**, use `@extends('emails.layout')` with `@section('heading')`, `@section('content')`, and optional `@section('cta_url')` / `@section('cta_text')`. · Untuk **Laravel**, guna `@extends('emails.layout')` bersama `@section('heading')`, `@section('content')`, dan pilihan `@section('cta_url')` / `@section('cta_text')`.
- For **other projects**, edit the generated `emails/layout.html` directly. · Untuk **projek lain**, ubah suai fail `emails/layout.html` yang dijana.
- Existing layout files are never overwritten. · Fail layout sedia ada tidak akan ditimpa.

🌐 **Web UI:** http://127.0.0.1:8025 · http://munumail:8025

Skip auto-config · Langkau auto-config: `npx munumail --no-config`

### Global auto-run (Windows: Laragon / XAMPP / DevBox Pro)

```bash
npm install -g https://github.com/nuzlee/munumail/tarball/main && munumail --autostart
```

- Starts automatically with your stack, frees ports `1025` & `8025` and opens the Web UI. Bermula bersama stack anda, membebaskan port `1025` & `8025` dan membuka Web UI.
- On Laragon, adds MunuMail to `usr\Procfile` and comments out active mail relays using ports `1025` & `8025` (backup: `Procfile.munumail.bak`). Restart Laragon afterwards. · Pada Laragon, MunuMail ditambah ke `usr\Procfile` dan semua mail relay aktif yang menggunakan port `1025` & `8025` dikomen (sandaran: `Procfile.munumail.bak`). Mulakan semula Laragon.
- Does not modify project files automatically. To enable `.env` auto-config and auto-install the email layout for a specific project, run `cd <project-folder> && munumail` once (it will create `resources/views/emails/layout.blade.php` for Laravel or `emails/layout.html`). · Tidak mengubah fail projek secara automatik. Untuk aktifkan auto-config `.env` dan pasang layout e-mel pada sesuatu projek, jalankan `cd <folder-projek> && munumail` sekali (ia akan mencipta `resources/views/emails/layout.blade.php` untuk Laravel atau `emails/layout.html`).
- Remove · Buang: `munumail --remove-autostart`
- Use the tarball URL on Windows; `github:` installs may leave an empty folder. Guna URL tarball pada Windows; pemasangan `github:` boleh meninggalkan folder kosong.

### Linux / macOS

```bash
npm install -g github:nuzlee/munumail && munumail
```

- Core features (SMTP, Web UI, REST API, SSE, auto-config, port cleanup via `lsof`, browser open via `open`/`xdg-open`, and `/etc/hosts` with `sudo`) work natively. · Ciri teras (SMTP, Web UI, REST API, SSE, auto-config, bebas port melalui `lsof`, buka pelayar melalui `open`/`xdg-open`, dan `/etc/hosts` dengan `sudo`) disokong sepenuhnya.
- `--autostart` / `--remove-autostart` (Laragon, XAMPP, DevBox Pro) are Windows-only. · `--autostart` / `--remove-autostart` hanya untuk Windows.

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
| `--autostart` / `--remove-autostart` | – | – | Add / remove auto-run · Tambah / buang auto-run |

---

## 🛠️ Troubleshooting (Windows) · Penyelesaian Masalah

**`EBUSY` / `EPERM` on global update · semasa kemas kini global:** open **PowerShell** in your project or Laragon folder first, then run this single command. Buka **PowerShell** dalam folder projek atau Laragon dahulu, kemudian jalankan satu arahan ini.

```powershell
Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'munumail') -or ($_.Name -eq 'cmd.exe' -and $_.CommandLine -match 'Procfile\.bat.*munumail') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; npm install -g https://github.com/nuzlee/munumail/tarball/main; if ($?) { munumail --autostart }
```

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
