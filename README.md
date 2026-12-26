# 📬 MunuMail

**Local SMTP server for developers · Pelayan SMTP tempatan untuk pembangun**

Capture, preview and manage emails from your app during development, with no real mail server needed.
Tangkap, pratonton dan urus e-mel daripada aplikasi anda semasa pembangunan, tanpa pelayan mel sebenar.

> Easy Setup · Auto-Config · Modern UI · Privacy First
> Mudah Dipasang · Konfigurasi Automatik · UI Moden · Privasi Diutamakan

![MunuMail Web UI](docs/preview.gif)

---

## ✨ Features · Ciri Utama

| English | Bahasa Melayu |
|---|---|
| **Modern Web UI** – clean, responsive inbox | **Web UI Moden** – peti masuk kemas dan responsif |
| **Live Status** – Live/Offline indicator and unread counter | **Status Langsung** – penunjuk Live/Offline dan kiraan mesej baharu |
| **Responsive Preview** – Desktop / Tablet / Mobile widths | **Pratonton Responsif** – lebar Desktop / Tablet / Mobile |
| **Quick Copy** – copy subject, plain text or headers | **Salin Pantas** – salin subjek, teks biasa atau headers |
| **Keyboard Shortcuts** – `/` to search, `Esc` to clear | **Pintasan Papan Kekunci** – `/` untuk cari, `Esc` untuk kosongkan |
| **Light / Dark Theme** – remembered across sessions | **Tema Terang / Gelap** – pilihan disimpan |
| **Auto-Config** – updates SMTP settings in `.env` | **Auto-Config** – kemas kini tetapan SMTP dalam `.env` |
| **Laravel Ready** – auto-runs with `composer dev` (Laravel 11+) | **Sedia untuk Laravel** – auto-run melalui `composer dev` (Laravel 11+) |
| **Real-Time** – live updates via Server-Sent Events | **Masa Nyata** – kemas kini langsung melalui SSE |
| **Lightweight** – in-memory storage, no database | **Ringan** – simpanan dalam RAM, tanpa pangkalan data |
| **Offline Ready** – works 100% offline with bundled assets | **Sedia Luar Talian** – berfungsi 100% tanpa internet |
| **Privacy First** – no analytics or tracking | **Privasi Diutamakan** – tiada analitik atau penjejakan |

---

## 🚀 Quick Start · Pemasangan Pantas

**Requires · Keperluan:** Node.js 18+

### Option 1: Per project (recommended) · Pilihan 1: Dalam projek (disyorkan)

```bash
npm install -D github:nuzlee/munumail && npx munumail
```

MunuMail will automatically · MunuMail akan secara automatik:

1. Set SMTP in `.env` to `127.0.0.1:1025` · Tetapkan SMTP dalam `.env` kepada `127.0.0.1:1025`
2. Add auto-run to `composer dev` (Laravel 11+) · Tambah auto-run pada `composer dev` (Laravel 11+)
3. Generate a modern email layout (`resources/views/emails/layout.blade.php` for Laravel or `emails/layout.html`) · Cipta layout e-mel moden (`resources/views/emails/layout.blade.php` untuk Laravel atau `emails/layout.html`)
4. Add `127.0.0.1 munumail` to `hosts` (run once as Administrator) · Tambah `127.0.0.1 munumail` ke `hosts` (jalankan sekali sebagai Administrator)

🌐 **Web UI:** http://127.0.0.1:8025 · http://munumail:8025

Skip auto-config · Langkau konfigurasi automatik:

```bash
npx munumail --no-config
```

### Option 2: Auto-run with Laragon / XAMPP / DevBox Pro (Windows) · Pilihan 2: Auto-run bersama Laragon / XAMPP / DevBox Pro

```bash
npm install -g https://github.com/nuzlee/munumail/tarball/main && munumail --autostart
```

> **Windows note · Nota Windows:** `npm install -g github:nuzlee/munumail` can leave an empty junction folder on Windows, so use the tarball URL above. · `npm install -g github:nuzlee/munumail` boleh meninggalkan folder kosong (*junction*) pada Windows, jadi guna URL tarball di atas.

`munumail --autostart` registers the background watcher once (it is also attempted automatically by `postinstall`) and disables conflicting mail relays using ports `1025` & `8025`. · `munumail --autostart` mendaftarkan pemantau latar belakang sekali sahaja (ia turut dicuba secara automatik oleh `postinstall`) dan mematikan semua mail relay yang menggunakan port `1025` & `8025`.

While Laragon, XAMPP or DevBox Pro is running, MunuMail keeps conflicting mail relays on ports `1025` & `8025` stopped, starts automatically and opens `http://munumail:8025` in your browser.
Semasa Laragon, XAMPP atau DevBox Pro berjalan, MunuMail memastikan semua mail relay yang menggunakan port `1025` & `8025` dimatikan, bermula secara automatik dan membuka `http://munumail:8025` dalam pelayar.

On Laragon, `munumail --autostart` also adds a `Munumail : autorun ...` line to `laragon\usr\Procfile` and comments out existing mail relay lines that use ports `1025` & `8025` (backup: `Procfile.munumail.bak`). · Pada Laragon, `munumail --autostart` turut menambah baris `Munumail : autorun ...` dalam `laragon\usr\Procfile` dan mengomen baris mail relay sedia ada yang menggunakan port `1025` & `8025` (sandaran: `Procfile.munumail.bak`).

> **Note · Nota:** Global auto-run does not modify project files. To auto-config `.env` and generate the email layout for a specific project, run `munumail` once inside that project folder.
> Auto-run global tidak mengubah fail projek. Untuk auto-config `.env` dan jana layout e-mel bagi sesuatu projek, jalankan `munumail` sekali di dalam folder projek tersebut.

To remove · Untuk buang: `munumail --remove-autostart`.

---

## ⚙️ Configuration · Konfigurasi

| CLI | Environment Variable | Default | Description · Keterangan |
|---|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | `1025` | SMTP port · Port SMTP |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | `8025` | Web UI port · Port Web UI |
| `--host` | `MUNUMAIL_HOST` | `127.0.0.1` | Bind address · Alamat ikatan |
| `--max` | `MUNUMAIL_MAX` | `500` | Max stored emails · Had e-mel disimpan |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Skip auto-config · Langkau auto-config |
| `--no-kill` | – | – | Skip auto-kill mail relay · Langkau auto-kill mail relay |
| `--no-open` | – | – | Skip auto-open browser · Jangan buka pelayar automatik |
| `--autostart` | – | – | Auto-run when Laragon/XAMPP/DevBox Pro opens · Auto-run bila Laragon/XAMPP/DevBox Pro dibuka |
| `--remove-autostart` | – | – | Remove Laragon/XAMPP/DevBox Pro auto-run · Buang auto-run Laragon/XAMPP/DevBox Pro |

---

## 🛠️ Updating & Troubleshooting (Windows) · Kemas Kini & Penyelesaian Masalah

**`EBUSY` / `EPERM` when updating globally · `EBUSY` / `EPERM` semasa kemas kini global:**
Stop running MunuMail processes first so `node_modules\munumail` is not locked, then reinstall using the tarball URL:
Hentikan proses MunuMail yang sedang berjalan supaya `node_modules\munumail` tidak dikunci, kemudian pasang semula menggunakan URL tarball:

```powershell
Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'munumail') -or ($_.Name -eq 'cmd.exe' -and $_.CommandLine -match 'Procfile\.bat.*munumail') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
npm install -g https://github.com/nuzlee/munumail/tarball/main
munumail --autostart
```

**Laragon `usr\Procfile` & Mail Relays (`1025` & `8025`):**
- MunuMail automatically comments out conflicting mail relay entries (`mailpit`, `mailhog`, `mailcatcher`) in `laragon\usr\Procfile` (backup saved as `Procfile.munumail.bak`).
- It adds `Munumail : autorun munumail.cmd MUNUMAIL_NO_CONFIG=1 PWD=<node-prefix>` (matching the format required by `Procfile.bat`, with no quoted arguments).
- Restart Laragon completely after running `munumail --autostart` for the change to take effect.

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

## 🔐 Security & Storage · Keselamatan & Simpanan

- **In-memory:** emails are erased when MunuMail stops. · E-mel dipadam apabila MunuMail dihentikan.
- **Development only:** not for production. · Untuk pembangunan sahaja, bukan production.
- **Network:** keep `--host` at `127.0.0.1`; `0.0.0.0` exposes emails to your network. · Kekalkan `--host` pada `127.0.0.1`; `0.0.0.0` mendedahkan e-mel kepada rangkaian.

---

## 👨‍💻 Built for Developers · Dibina untuk Pembangun

Works with Laravel, PHP, Node.js, Laragon, XAMPP, DevBox Pro and any SMTP-capable app.
Sesuai untuk Laravel, PHP, Node.js, Laragon, XAMPP, DevBox Pro dan mana-mana aplikasi yang menyokong SMTP.

**Developer:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail

**Capture Emails. Preview Instantly. Develop Faster.**
