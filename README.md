# 📬 MunuMail

**Ultra-lightweight local SMTP server for developers (Go single binary)**

Capture, preview and manage emails during development, with no real mail server or runtime dependencies needed.

🌐 **English** · [Bahasa Melayu](readme-my.md)

![MunuMail Web UI](docs/preview.gif?v=3)

## ✨ Features

- **Ultra-Lightweight Go Binary** – single standalone executable (~12 MB with embedded SQLite & UI), ~10 MB RAM, instant startup
- **Modern Web UI** – responsive inbox, light/dark theme, Tippy.js tooltips, bundled offline assets
- **Optional Email Persistence (SQLite)** – toggle **Save** in the UI to keep emails across restarts (off by default, pure in-memory when disabled)
- **Self-Update** – run `munumail --update` anytime to grab the latest GitHub Release binary
- **Real-Time** – live status, unread counter, SSE updates, automatic OTP code extraction
- **Responsive Preview** – Desktop / Tablet / Mobile
- **Quick Copy & Shortcuts** – copy subject, text, headers; `/` search, `Esc` clear
- **Auto-Config & Auto-Install** – sets SMTP in `.env`, `.env.local`, and Spring Boot `application.properties` across Laravel, Symfony, Node.js/Next.js, Django, Spring Boot, and Rails; supports Laragon (prompts before disabling conflicting mail relays), XAMPP, and DevBox Pro
- **SMTP STARTTLS / SSL/TLS & Webhook** – auto-generated in-memory TLS cert (`STARTTLS` always enabled, implicit TLS via `--smtp-tls`), accept-any `AUTH PLAIN`/`LOGIN`, and incoming email webhooks (`--webhook-url`)
- **Privacy First** – in-memory, no database, no analytics or tracking

---

## 🚀 Getting Started

**Requires:** Nothing (standalone binary) · Windows, Linux, macOS
*(Building from source requires Go 1.22+)*

### Step 1: Install (Windows / Laragon — no Go required)

```powershell
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile munumail.exe; .\munumail.exe --install
```

*(Or build from source with Go 1.26+: `go build -ldflags="-s -w" -o munumail.exe . && .\munumail.exe --install`)*

To update anytime later:

```powershell
munumail --update
```

MunuMail automatically:

- Detects your Laragon directory (`LARAGON_ROOT`, `D:\laragon`, `C:\laragon`, `E:\laragon`, `F:\laragon`)
- Installs `munumail.exe` to `<laragon>\bin\munumail\munumail.exe`
- Adds `<laragon>\bin\munumail` to your User `PATH`
- Adds MunuMail to Laragon `usr\Procfile` and disables conflicting mail relays (backup: `Procfile.munumail.bak`)

### Step 2: Run in any project

Open a new terminal in any project folder and run:

```bash
munumail
```

MunuMail automatically:

- Sets SMTP in `.env` to `127.0.0.1:2106`
- Adds auto-run `"munumail"` to `composer dev` (Laravel 11+) and `"mail": "munumail"` to `package.json`
- Installs a modern email layout (`resources/views/emails/layout.blade.php` for Laravel, `emails/layout.html` for other projects)
- Adds `127.0.0.1 munumail` to hosts (Windows: run once as Administrator; Linux/macOS: `sudo`)

### Step 3: Open the inbox

🌐 http://127.0.0.1:8687 or http://munumail:8687

### Step 4: Send an email

Send mail from your app as usual (`127.0.0.1:2106`). It appears in the inbox instantly.

### Step 5: Use the email layout (optional)

- **Laravel:** `@extends('emails.layout')` with `@section('heading')`, `@section('content')`, and optional `@section('cta_url')` / `@section('cta_text')`.
- **Other projects:** edit the generated `emails/layout.html`.
- Existing layout files are never overwritten.

Skip auto-config: `munumail --no-config`

---

## 🖥️ Build from Source (Linux / macOS / Windows)

```bash
# Linux / macOS
go build -ldflags="-s -w" -o munumail .
./munumail

# Windows
go build -ldflags="-s -w" -o munumail.exe .
.\munumail.exe --install
```

**Windows (Laragon):**
- Starts automatically with Laragon via `usr\Procfile`, frees ports `2106` & `8687`, and opens the Web UI.
- Restart Laragon after `--install` or `--autostart`.
- Remove autostart: `munumail --remove-autostart`

> `--install` and `--autostart` are Windows (Laragon) only.

---

## ⚙️ Configuration

| CLI | Env Variable | Default | Description |
|---|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | `2106` | SMTP port |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | `8687` | Web UI port |
| `--host` | `MUNUMAIL_HOST` | `127.0.0.1` | Bind address |
| `--max` | `MUNUMAIL_MAX` | `500` | Max stored emails |
| `--db` | `MUNUMAIL_DB` | `<config>/munumail/munumail.db` | SQLite database path (used when Save toggle is ON) |
| `--webhook-url` | `MUNUMAIL_WEBHOOK_URL` | – | POST incoming emails as JSON to this webhook URL |
| `--smtp-tls` | `MUNUMAIL_SMTP_TLS` | `false` | Enable implicit SSL/TLS on the SMTP port (`STARTTLS` is always enabled) |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Skip auto-config |
| `--no-kill` | – | – | Keep other mail relays |
| `--no-open` | – | – | Don't open browser |
| `--background` | – | – | Run silently in the background without keeping a terminal window open |
| `--update` | – | – | Download and install the latest release from GitHub |
| `--install` | – | – | Install `munumail.exe` to `<laragon>\bin\munumail`, add to `PATH` & Laragon `Procfile` (Windows) |
| `--autostart` / `--remove-autostart` | – | – | Add / remove Laragon auto-run (Windows) |

## 🔌 REST API

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/messages` | List emails |
| `GET` | `/api/messages/:id` | Email details |
| `GET` | `/api/messages/:id/attachments/:index` | Download attachment |
| `DELETE` | `/api/messages` | Delete all |
| `DELETE` | `/api/messages/:id` | Delete one |
| `GET` | `/api/events` | Real-time SSE |
| `GET` / `POST` | `/api/settings` | Get / toggle email persistence (`{"persist": true/false}`) |

## 🔐 Security

- **In-memory:** emails are erased when MunuMail stops.
- **Development only:** not for production.
- **Network:** keep `--host` at `127.0.0.1`; `0.0.0.0` exposes emails to your network.

---

Works with Laravel, Symfony, Node.js, Next.js, Django, Spring Boot, Ruby on Rails, PHP, Go, Laragon, XAMPP, DevBox Pro and any SMTP-capable app.

**Developer:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail

**Capture Emails. Preview Instantly. Develop Faster.**
