# 📬 MunuMail

**Pelayan SMTP tempatan ultra-ringan untuk pembangun (satu fail binary)**

Tangkap, pratonton, uji dan urus e-mel semasa pembangunan — tanpa pelayan mel sebenar atau kebergantungan runtime.

🌐 [English](README.md) · **Bahasa Melayu** · [Docs (EN)](https://nuzlee.github.io/munumail/#docs) · [Docs (MY)](https://nuzlee.github.io/munumail/#docs)

![MunuMail Web UI](docs/preview.webp?v=5)

## ✨ Kenapa MunuMail

- **Multi-projek & UAT Auth (`--uat-auth`)** — Pengasingan inbox mengikut pengguna/projek dengan skop padam-semua yang tidak menjejaskan projek lain.
- **Auto-config Projek** — Kesan dan kemas kini tetapan SMTP secara automatik dalam `.env`, `.env.local`, dan `application.properties`, serta urus mail relay Laragon yang bertindih (`--list-relays` / `--disable-relays` / `--enable-relays`).
- **Pratonton & Carian Lengkap** — Tab HTML, Plain Text, Headers, Raw, Attachments, pratonton Desktop/Tablet/Mobile, carian pantas (`/`), kemas kini masa nyata (SSE), dan **ekstrak kod OTP** satu klik.
- **Semakan QA Terbina Dalam** — **HTML Check** dengan donut chart (skor keserasian, lulus vs amaran, sokongan Outlook / Gmail / Apple Mail), **Link Check** dengan lencana CDN/Asset/Link & fallback `GET`, serta API semakan spam **Rspamd** (`--rspamd-url`).
- **Integrasi Pembangun & Pasukan** — SMTP dengan `STARTTLS`, SSL/TLS (`--smtp-tls`), accept-any `AUTH`, **POP3** (`--pop3-port`), **Webhook** (`--webhook-url`), **SMTP Relay** (`--smtp-relay`), **Tags API**, dan pruning automatik (`--max`, lalai `500`).

## 🚀 Pasang

### Windows (Laragon / XAMPP / DevBox Pro)

> Jalankan terminal sebagai **Administrator** supaya fail `hosts` (`127.0.0.1 munumail`) boleh dikemas kini secara automatik.

**PowerShell**

```powershell
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile "$env:TEMP\munumail.exe"; if ($?) { & "$env:TEMP\munumail.exe" --install; Remove-Item "$env:TEMP\munumail.exe" -Force -ErrorAction SilentlyContinue }
```

**CMD Windows / Cmder (Laragon)**

```cmd
curl.exe -fL "https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe" -o "%TEMP%\munumail.exe" && "%TEMP%\munumail.exe" --install && del "%TEMP%\munumail.exe"
```

### Standalone (Windows / Linux / macOS)

**Windows (PowerShell)**

```powershell
mkdir "$env:LOCALAPPDATA\munumail" -Force | Out-Null
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile "$env:LOCALAPPDATA\munumail\munumail.exe"
# Pilihan: tambah ke User PATH
[Environment]::SetEnvironmentVariable('Path', ([Environment]::GetEnvironmentVariable('Path','User') + ";$env:LOCALAPPDATA\munumail"), 'User')
# Jalankan
& "$env:LOCALAPPDATA\munumail\munumail.exe"
```

**Windows (CMD)**

```cmd
mkdir "%LOCALAPPDATA%\munumail" 2>nul
curl.exe -fL "https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe" -o "%LOCALAPPDATA%\munumail\munumail.exe" && "%LOCALAPPDATA%\munumail\munumail.exe"
```

**Linux (amd64)**

```bash
curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-linux-amd64 -o munumail
chmod +x munumail
sudo mv munumail /usr/local/bin/munumail
```

**macOS (Apple Silicon / arm64)**

```bash
curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-darwin-arm64 -o munumail
chmod +x munumail
sudo mv munumail /usr/local/bin/munumail
```

**macOS (Intel / amd64)**

```bash
curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-darwin-amd64 -o munumail
chmod +x munumail
sudo mv munumail /usr/local/bin/munumail
```

### Docker

```bash
docker compose up -d
```

## ⚡ Panduan Ringkas

```bash
# Jalankan dalam mana-mana projek (auto-config SMTP dalam .env / .env.local / application.properties)
munumail

# Kemas kini kendiri (auto-restart munumail; tutup dahulu jika fail terkunci)
munumail --update

# Nyahpasang
munumail --uninstall

# Urus mail relay tempatan yang bertindih (mengubah usr/Procfile Laragon dengan sandaran .munumail.bak)
munumail --list-relays
munumail --disable-relays
munumail --enable-relays
```

- **Web UI:** `http://127.0.0.1:8687`
- **SMTP:** `127.0.0.1:2106` (`STARTTLS` diaktifkan secara lalai; terima mana-mana `AUTH`)
- **Langkau auto-config:** `munumail --no-config`

## 📖 Dokumentasi Penuh

Lihat **[Docs (EN)](https://nuzlee.github.io/munumail/#docs)** (English) atau **[Docs (MY)](https://nuzlee.github.io/munumail/#docs)** (Bahasa Melayu) untuk semua flag CLI, pemboleh ubah env, endpoint REST API, tetapan SMTP/POP3/TLS/Webhook, dan alat ujian.

---

**Developer:** nuzlee.dev
