# 📬 MunuMail

**Ultra-lightweight local SMTP server for developers (single binary)**

Capture, preview, test, and manage emails during development — no real mail server or runtime dependencies needed.

🌐 **English** · [Bahasa Melayu](readme-my.md) · [Docs (EN)](https://nuzlee.github.io/munumail/#docs) · [Docs (MY)](https://nuzlee.github.io/munumail/#docs)

![MunuMail Web UI](docs/preview.webp?v=4)

## ✨ Why MunuMail

- **Multi-project & UAT Auth (`--uat-auth`)** — Per-user / per-project inbox isolation with scoped delete-all so Project A never affects Project B.
- **Zero-effort Project Auto-config** — Automatically detects and updates SMTP settings in `.env`, `.env.local`, and `application.properties`, plus manages conflicting Laragon mail relays (`--list-relays` / `--disable-relays` / `--enable-relays`).
- **Full Email Preview & Search** — HTML, Plain Text, Headers, Raw source, Attachments, Desktop/Tablet/Mobile viewport preview, instant search (`/`), real-time SSE updates, and one-click **OTP code extraction**.
- **Built-in QA Checks** — **HTML Check** with donut charts (compatibility score, passed vs warnings, Outlook / Gmail / Apple Mail support), **Link Check** with CDN/Asset/Link badges & ranged `GET` fallback, plus **Rspamd** spam check API (`--rspamd-url`).
- **Developer & Team Integrations** — SMTP with `STARTTLS`, implicit SSL/TLS (`--smtp-tls`), accept-any `AUTH`, **POP3** (`--pop3-port`), **Webhook** (`--webhook-url`), **SMTP Relay** (`--smtp-relay`), **Tags API**, and automatic pruning (`--max`, default `500`).

## 🚀 Install

### Windows (Laragon / XAMPP / DevBox Pro)

> Run your terminal as **Administrator** so `hosts` (`127.0.0.1 munumail`) can be updated automatically.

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
# Optional: add to User PATH
[Environment]::SetEnvironmentVariable('Path', ([Environment]::GetEnvironmentVariable('Path','User') + ";$env:LOCALAPPDATA\munumail"), 'User')
# Run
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

## ⚡ Essential Guide

```bash
# Run in any project (auto-configures SMTP in .env / .env.local / application.properties)
munumail

# Self-update (auto-restarts munumail; close it first if locked)
munumail --update

# Uninstall
munumail --uninstall

# Manage conflicting local mail relays (modifies Laragon usr/Procfile with .munumail.bak backup)
munumail --list-relays
munumail --disable-relays
munumail --enable-relays
```

- **Web UI:** `http://127.0.0.1:8687`
- **SMTP:** `127.0.0.1:2106` (`STARTTLS` enabled by default; accept-any `AUTH`)
- **Skip auto-config:** `munumail --no-config`

## 📖 Full Documentation

See **[Docs (EN)](https://nuzlee.github.io/munumail/#docs)** (English) or **[Docs (MY)](https://nuzlee.github.io/munumail/#docs)** (Bahasa Melayu) for all CLI flags, environment variables, REST API endpoints, SMTP/POP3/TLS/Webhook setup, and testing tools.

---

**Developer:** nuzlee.dev
