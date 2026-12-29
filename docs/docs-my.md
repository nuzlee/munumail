# 📬 MunuMail — Dokumentasi Lengkap

[← Kembali ke Halaman Utama](https://nuzlee.github.io/munumail/) · [English](docs-eng)

MunuMail ialah pelayan SMTP tempatan yang sangat ringan (satu binari) untuk menangkap, memapar pratonton, menguji dan mengurus e-mel semasa pembangunan.

---

## 1. Pemasangan & Kemas Kini

### Windows

**PowerShell**

```powershell
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile "$env:TEMP\munumail.exe"; if ($?) { & "$env:TEMP\munumail.exe" --install; Remove-Item "$env:TEMP\munumail.exe" -Force -ErrorAction SilentlyContinue }
```

**CMD Windows / Cmder (Laragon)**

```cmd
curl.exe -fL "https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe" -o "%TEMP%\munumail.exe" && "%TEMP%\munumail.exe" --install && del "%TEMP%\munumail.exe"
```

`--install` mengesan dan mengkonfigurasi persekitaran berikut secara automatik:

#### Laragon
- Mengesan Laragon (`LARAGON_ROOT`, `D:\laragon`, `C:\laragon`, `E:\laragon`, `F:\laragon`)
- Memasang `munumail.exe`, `README.md`, `docs/*.md`, dan `LICENSE` ke `<laragon>\bin\munumail\`
- Menambah `<laragon>\bin\munumail` ke `PATH` Pengguna
- Menambah MunuMail ke `usr\Procfile` Laragon
- **Meminta pengesahan sebelum melumpuhkan** geganti mel yang bercanggah (`mailpit`, `mailhog`, `mailcatcher`) — tekan **Enter** untuk melumpuhkan (mencipta `.munumail.bak`) atau taip **`no`** untuk mengekalkannya diaktifkan.

#### XAMPP
- Mengesan XAMPP (`XAMPP_ROOT`, `C:\xampp`, `D:\xampp`, `E:\xampp`, `F:\xampp`)
- Mengemas kini `php\php.ini` (`SMTP`, `smtp_port`) dan `sendmail\sendmail.ini` (`smtp_server`, `smtp_port`, `auth_username`, `auth_password`)
- Tekan **Enter** untuk melumpuhkan (mencipta `.munumail.bak`) atau taip **`no`** untuk mengekalkannya diaktifkan.

#### DevBox Pro
- Mengesan DevBox Pro (`DEVBOX_ROOT`, `devbox`, `DevBoxPro`)
- Mengemas kini `.env` dan `php\php.ini`
- Tekan **Enter** untuk melumpuhkan (mencipta `.munumail.bak`) atau taip **`no`** untuk mengekalkannya diaktifkan.

### Pemasangan Kendiri (Tanpa Laragon / XAMPP / DevBox Pro)

Muat turun binari sedia guna untuk OS anda dari [GitHub Releases](https://github.com/nuzlee/munumail/releases/latest):

- **Windows (PowerShell):**
  ```powershell
  mkdir "$env:LOCALAPPDATA\munumail" -Force | Out-Null
  Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile "$env:LOCALAPPDATA\munumail\munumail.exe"
  # Pilihan: tambah ke PATH Pengguna
  [Environment]::SetEnvironmentVariable('Path', ([Environment]::GetEnvironmentVariable('Path','User') + ";$env:LOCALAPPDATA\munumail"), 'User')
  # Jalankan dalam mana-mana folder projek
  & "$env:LOCALAPPDATA\munumail\munumail.exe"
  ```
- **Windows (CMD):**
  ```cmd
  mkdir "%LOCALAPPDATA%\munumail" 2>nul
  curl.exe -fL "https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe" -o "%LOCALAPPDATA%\munumail\munumail.exe" && "%LOCALAPPDATA%\munumail\munumail.exe"
  ```
- **Linux (amd64):**
  ```bash
  curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-linux-amd64 -o munumail
  chmod +x munumail
  sudo mv munumail /usr/local/bin/munumail
  # Jalankan dalam mana-mana folder projek
  munumail
  ```
- **macOS (Apple Silicon / arm64):**
  ```bash
  curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-darwin-arm64 -o munumail
  chmod +x munumail
  sudo mv munumail /usr/local/bin/munumail
  # Jalankan dalam mana-mana folder projek
  munumail
  ```
- **macOS (Intel / amd64):**
  ```bash
  curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-darwin-amd64 -o munumail
  chmod +x munumail
  sudo mv munumail /usr/local/bin/munumail
  # Jalankan dalam mana-mana folder projek
  munumail
  ```

### Kemas Kini Sendiri

```bash
munumail --update
```

### Bina dari Sumber

```bash
# Linux / macOS
go build -ldflags="-s -w" -o munumail .
./munumail

# Windows
go build -ldflags="-s -w" -o munumail.exe .
.\munumail.exe --install
```

### Docker

```bash
docker compose up -d
```

Atau bina secara manual:

```bash
docker build -t munumail .
docker run -d -p 2106:2106 -p 8687:8687 -p 1110:1110 --name munumail munumail
```

---

## 2. Konfigurasi Automatik

Menjalankan `munumail` di dalam direktori projek akan mengkonfigurasi SMTP secara automatik (`127.0.0.1:2106` secara lalai). Langkau dengan `--no-config` atau `MUNUMAIL_NO_CONFIG=1`.

### Rangka Kerja Yang Disokong (`.env`, `.env.local`, `application.properties`)

| Rangka Kerja | Kunci Yang Dikemas Kini |
|---|---|
| **Laravel / PHP** | `MAIL_MAILER`, `MAIL_HOST`, `MAIL_PORT`, `MAIL_USERNAME`, `MAIL_PASSWORD`, `MAIL_ENCRYPTION` |
| **Symfony / Mailer DSN** | `MAILER_DSN=smtp://127.0.0.1:2106` |
| **Node.js / Express / NestJS / Nodemailer** | `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_USERNAME`, `SMTP_PASS`, `SMTP_PASSWORD`, `SMTP_SECURE` |
| **NextAuth / Auth.js** | `EMAIL_SERVER`, `EMAIL_SERVER_HOST`, `EMAIL_SERVER_PORT` |
| **Django / Python** | `EMAIL_HOST`, `EMAIL_PORT`, `EMAIL_HOST_USER`, `EMAIL_HOST_PASSWORD`, `EMAIL_USE_TLS`, `EMAIL_USE_SSL` |
| **Spring Boot / Java** | `SPRING_MAIL_*` dalam `.env` dan `spring.mail.*` dalam `application.properties` / `src/main/resources/application.properties` |
| **Ruby on Rails** | `SMTP_ADDRESS`, `SMTP_PORT`, `SMTP_USER_NAME`, `SMTP_PASSWORD`, `SMTP_AUTHENTICATION`, `SMTP_ENABLE_STARTTLS_AUTO` |

### Persekitaran Tempatan Yang Disokong

- **Laragon** – pemasangan automatik, `PATH`, `usr\Procfile` (dengan gesaan pengesahan sebelum melumpuhkan geganti mel yang bercanggah)
- **XAMPP** – mengesan `XAMPP_ROOT` atau folder `C:\`–`F:\xampp`, mengemas kini `php\php.ini` dan `sendmail\sendmail.ini` (salinan sandaran `.munumail.bak` dicipta)
- **DevBox Pro** – mengesan `DEVBOX_ROOT` atau folder `devbox`/`DevBoxPro`, mengemas kini `.env` dan `php\php.ini` (salinan sandaran `.munumail.bak` dicipta)

### Integrasi Tambahan Projek

- Menambah `"mail": "munumail"` ke `package.json` jika ada
- Menambah `"munumail"` ke `composer dev` dalam Laravel 11+
- Menjana susun atur e-mel permulaan (`resources/views/emails/layout.blade.php` untuk Laravel, `emails/layout.html` untuk projek lain) tanpa menulis ganti fail sedia ada
- Menambah `127.0.0.1 munumail` ke fail hosts jika dibenarkan

---

## 3. Bendera CLI & Pemboleh Ubah Persekitaran

| Bendera CLI | Pemboleh Ubah Persekitaran | Lalai | Penerangan |
|---|---|---|---|
| `--smtp-port <n>` | `MUNUMAIL_SMTP_PORT` | `2106` | Port SMTP |
| `--http-port <n>` | `MUNUMAIL_HTTP_PORT` | `8687` | Port Antara Muka Web & REST API |
| `--pop3-port <n>` | `MUNUMAIL_POP3_PORT` | `0` (mati) | Dayakan pelayan POP3 pada port ini (cth. `1110`) |
| `--host <addr>` | `MUNUMAIL_HOST` | `127.0.0.1` | Alamat ikatan (`0.0.0.0` untuk Docker/LAN) |
| `--max <n>` | `MUNUMAIL_MAX` | `500` | Bilangan maksimum e-mel yang disimpan |
| `--db <path>` | `MUNUMAIL_DB` | `<config>/munumail/munumail.db` | Laluan pangkalan data SQLite (apabila suis Simpan ON) |
| `--webhook-url <url>` | `MUNUMAIL_WEBHOOK_URL` | – | HANTAR e-mel masuk sebagai JSON ke URL webhook ini |
| `--smtp-tls` | `MUNUMAIL_SMTP_TLS` | `false` | Dayakan SSL/TLS tersirat pada SMTP (`STARTTLS` sentiasa dibenarkan) |
| `--smtp-relay <host:port>` | `MUNUMAIL_SMTP_RELAY` | – | Majukan e-mel masuk ke pelayan SMTP hulu |
| `--rspamd-url <url>` | `MUNUMAIL_RSPAMD_URL` | – | URL HTTP Rspamd untuk semakan spam (jatuh balik ke penyemak terbina dalam) |
| `--ui-auth <user:pass>` | `MUNUMAIL_UI_AUTH` | – | Lindungi Antara Muka Web & REST API dengan HTTP Basic Auth |
| `--ui-tls` | `MUNUMAIL_UI_TLS` | `false` | Hidangkan Antara Muka Web & REST API melalui HTTPS (sijil bertandatangan sendiri) |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Langkau konfigurasi automatik |
| `--no-kill` | – | – | Langkau menghentikan proses yang bercanggah pada port sasaran |
| `--no-open` | – | – | Jangan buka pelayar secara automatik |
| `--background` | – | – | Jalankan secara senyap di latar belakang |
| `--watch-laragon` | – | – | Auto-henti apabila `laragon.exe` ditutup (Windows) |
| `--watch-xampp` | – | – | Auto-henti apabila `xampp-control.exe` ditutup (Windows) |
| `--watch-devbox` | – | – | Auto-henti apabila `devbox.exe` / `devboxpro.exe` ditutup (Windows) |
| `--update` | – | – | Muat turun dan pasang keluaran GitHub terkini |
| `--install` | – | – | Pasang ke Laragon & tambah ke `PATH` (Windows) |
| `--autostart` / `--remove-autostart` | – | – | Tambah / buang auto-jalan Laragon (Windows) |
| `--list-relays` | – | – | Kesan & senaraikan semua mail relay tempatan beserta status |
| `--disable-relays` | – | – | Matikan mail relay yang dikesan (`Procfile` Laragon + hentikan proses) |
| `--enable-relays` | – | – | Aktifkan semula mail relay yang pernah dimatikan dalam `Procfile` Laragon |

---

## 4. SMTP, TLS, Pengesahan & POP3

- **STARTTLS**: Sentiasa diiklankan pada `EHLO` (`250-STARTTLS`) menggunakan sijil bertandatangan sendiri yang dijana automatik dalam memori (tiada fail sijil diperlukan).
- **SSL/TLS Tersirat**: Gunakan `--smtp-tls` untuk membungkus keseluruhan pendengar SMTP dalam TLS.
- **Pengesahan**: Menyokong `AUTH PLAIN` dan `AUTH LOGIN` dalam mod **terima-semua** (memulangkan `235 Authentication successful`).
- **Geganti / Pemajuan SMTP**: Tetapkan `--smtp-relay smtp.example.com:587` untuk memajukan e-mel masuk secara automatik, atau cetuskan secara manual melalui `POST /api/messages/:id/relay`.
- **POP3**: Gunakan `--pop3-port 1110` untuk mendayakan pelayan POP3 yang menyokong `USER`, `PASS`, `STAT`, `LIST`, `RETR`, `DELE`, `NOOP`, `RSET`, `QUIT`.

---

## 5. REST API & Peristiwa Masa Nyata

| Kaedah | Titik Akhir | Penerangan |
|---|---|---|
| `GET` | `/api/messages` | Senarai ringkasan e-mel (termasuk `otp` dan `tags`) |
| `GET` | `/api/messages/:id` | Butiran penuh e-mel (HTML, teks, pengepala, lampiran, tag) |
| `DELETE` | `/api/messages` | Padam semua e-mel |
| `DELETE` | `/api/messages/:id` | Padam satu e-mel |
| `GET` | `/api/messages/:id/attachments/:index` | Muat turun lampiran |
| `GET` | `/api/messages/:id/html-check` | Skor keserasian HTML e-mel & amaran |
| `GET` | `/api/messages/:id/link-check` | Semak status HTTP URL dalam e-mel |
| `GET` | `/api/messages/:id/spam-check` | Semakan spam melalui Rspamd atau enjin heuristik terbina dalam |
| `POST` | `/api/messages/:id/tags` | Tambah tag (`{"tag": "important"}`) |
| `DELETE` | `/api/messages/:id/tags/:tag` | Buang tag |
| `POST` | `/api/messages/:id/relay` | Majukan mesej (`{"relay": "host:port"}` pilihan jika lalai ditetapkan) |
| `GET` | `/api/events` | Aliran SSE masa nyata (`new`, `delete`, `clear`, `tags`, `settings`) |
| `GET` / `POST` | `/api/settings` | Dapatkan / togol kekalan SQLite (`{"persist": true/false}`) |

---

## 6. Nota Keselamatan

- Direka untuk **pembangunan tempatan sahaja**, bukan penghantaran e-mel pengeluaran.
- Kekalkan `--host` pada `127.0.0.1` melainkan berjalan dalam Docker atau LAN yang dipercayai.
- Jika didedahkan melalui rangkaian, dayakan `--ui-auth user:pass` dan `--ui-tls`.


## Project Auth (Mod UAT)

MunuMail menyertakan butang **Project Auth** terus dalam Web UI untuk ujian UAT menggunakan alamat emel sebenar daripada projek anda.

- **Lalai (`Login Here`)**: Emel yang masuk masih diterima dan disimpan dalam memori, tetapi **tidak dipaparkan** sehingga **Login Here** diklik dan pengguna log masuk.
- **Aktif (`Project Auth: ON`)**: Memaparkan skrin **Project Login** (tanpa kata laluan dan tanpa pendaftaran, dengan butang **Back to Normal Mode**). Emel ditapis mengikut penerima yang log masuk (`Rcpt`, `To`, `CC`). Bar auth memaparkan emel penuh di baris atas, lencana hijau `Project Auth: ON` di baris bawah, dan hanya **Sign Out** boleh kembali ke mod biasa.
- **Auto-Detect Pengguna MariaDB**: Membaca `DB_CONNECTION` (`mysql`/`mariadb`), `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, dan `DB_PASSWORD` daripada `.env` projek semasa dan menyenaraikan `users.email` melalui `GET /api/project/users`.
- **Flag CLI / Env**: `--uat-auth` atau `MUNUMAIL_UAT_AUTH=1` untuk memulakan MunuMail dengan Project Auth aktif.

### Endpoint Auth & Projek

| Method | Endpoint | Keterangan |
|---|---|---|
| `GET` | `/api/auth/me` | Memulangkan `{ authEnabled, user, domain }` |
| `POST` | `/api/auth/toggle` | Hidup/matikan Project Auth secara langsung (`{ enabled }`) |
| `POST` | `/api/auth/project-login` | Log masuk menggunakan emel projek (`{ email }`) |
| `POST` | `/api/auth/logout` | Log keluar sesi semasa |
| `GET` | `/api/project/users` | Auto-detect `users.email` dari MariaDB/MySQL melalui `.env` |

## Pemasangan & Nyahpasang (`--install` / `--uninstall`)

> Di Windows, jalankan terminal sebagai **Administrator** supaya MunuMail boleh mengemas kini fail `hosts` sistem secara automatik.

- **`munumail --install`**:
  - Memaparkan pilihan bahasa (`English` / `Bahasa Melayu`).
  - Mengesan lokasi sebenar Laragon secara automatik (`C:`, `D:`, `E:`, atau `F:`).
  - Menyemak dan menambah `127.0.0.1 munumail` ke fail `hosts` sistem (perlukan Administrator di Windows atau `sudo` di Linux/macOS).
  - Mengimbas `<laragon>\www\*` untuk folder yang ada `.env`, menyenaraikannya, dan bertanya pengesahan untuk auto-config semua projek, pilihan projek (contoh: `1,3`), atau langkau.
  - Mengemas kini `MAIL_MAILER=smtp`, `MAIL_HOST=munumail` (jatuh balik ke `127.0.0.1` jika `hosts` gagal dikemas kini), dan `MAIL_PORT=2106`.
  - Menanya pengesahan untuk memasang templat layout e-mel moden ke projek pilihan dalam `<laragon>\www\*` (auto-kesan Laravel Blade atau HTML, tidak menimpa fail sedia ada).
- **`munumail --uninstall`**:
  - Memaparkan pilihan bahasa (`English` / `Bahasa Melayu`).
  - Membuang entri `127.0.0.1 munumail` daripada fail `hosts` sistem.
  - Pilihan untuk mengembalikan `MAIL_HOST` / `MAIL_PORT` pada `.env` projek dalam `<laragon>\www\*` (lalai: `mailpit:1025`).
  - Memadam `<laragon>\bin\munumail` jika dijalankan dari luar folder tersebut.
  - Membuang entri auto-run `Munumail` daripada Laragon `Procfile` dan mengaktifkan semula mail relay lain.
