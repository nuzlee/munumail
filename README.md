# 📬 MunuMail

**Ultra-lightweight local SMTP server for developers (single binary)**

Capture, preview, test, and manage emails during development — no real mail server or runtime dependencies needed.

🌐 **English** · [Bahasa Melayu](readme-my.md) · [Docs (EN)](docs/docs-eng.md) · [Docs (MY)](docs/docs-my.md)

![MunuMail Web UI](docs/preview.gif?v=3)

## 🚀 Install

### Windows (Laragon / XAMPP / DevBox Pro)

**PowerShell**

```powershell
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile munumail.exe; if ($?) { .\munumail.exe --install }
```

**CMD Windows / Cmder (Laragon)**

```cmd
curl.exe -fL "https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe" -o munumail.exe && munumail.exe --install
```

### Standalone (Linux / macOS)

```bash
curl -L https://github.com/nuzlee/munumail/releases/latest/download/munumail-linux-amd64 -o munumail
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

# Self-update
munumail --update

# Manage conflicting local mail relays
munumail --list-relays
munumail --disable-relays
munumail --enable-relays
```

- **Web UI:** `http://127.0.0.1:8687`
- **SMTP:** `127.0.0.1:2106` (`STARTTLS` enabled by default; accept-any `AUTH`)
- **Skip auto-config:** `munumail --no-config`

## 📖 Full Documentation

See **[docs/docs-eng.md](docs/docs-eng.md)** (English) or **[docs/docs-my.md](docs/docs-my.md)** (Bahasa Melayu) for all CLI flags, environment variables, REST API endpoints, SMTP/POP3/TLS/Webhook setup, and testing tools.

---

**Developer:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail

## Install & Uninstall Extras

- `munumail --install` — installs to Laragon, adds `127.0.0.1 munumail` to the system `hosts` file (run as Administrator/`sudo`), and scans `<laragon>\www\*` for `.env` projects to optionally configure `MAIL_HOST=munumail` (falls back to `127.0.0.1` if `hosts` was not updated) and `MAIL_PORT=2106`.
- `munumail --uninstall` — removes the `munumail` entry from `hosts`, removes the Laragon `Procfile` auto-run entry, and deletes `<laragon>\bin\munumail` when run outside that folder.
