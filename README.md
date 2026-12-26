# 📬 MunuMail

**Local SMTP server for developers**

Capture, preview and manage emails during development, with no real mail server needed.

🌐 **English** · [Bahasa Melayu](readme-my.md)

![MunuMail Web UI](docs/preview.gif)

## ✨ Features

- **Modern Web UI** – responsive inbox, light/dark theme
- **Real-Time** – live status, unread counter, SSE updates
- **Responsive Preview** – Desktop / Tablet / Mobile
- **Quick Copy & Shortcuts** – copy subject, text, headers; `/` search, `Esc` clear
- **Auto-Config** – sets SMTP in `.env`, auto-runs with `composer dev` (Laravel 11+)
- **Lightweight & Offline** – in-memory, no database, bundled assets
- **Privacy First** – no analytics or tracking

---

## 🚀 Getting Started

**Requires:** Node.js 18+ · Windows, Linux, macOS

### Step 1: Install

Run **one** command in your project folder. Everything is configured automatically.

```bash
npm install -D github:nuzlee/munumail && npx munumail
```

MunuMail automatically:

- Sets SMTP in `.env` to `127.0.0.1:1025`
- Adds auto-run to `composer dev`
- Installs a modern email layout (`resources/views/emails/layout.blade.php` for Laravel, `emails/layout.html` for other projects)
- Adds `127.0.0.1 munumail` to hosts (Windows: run once as Administrator; Linux/macOS: `sudo`)

### Step 2: Open the inbox

🌐 http://127.0.0.1:8025 or http://munumail:8025

### Step 3: Send an email

Send mail from your app as usual. It appears in the inbox instantly.

### Step 4: Use the email layout (optional)

- **Laravel:** `@extends('emails.layout')` with `@section('heading')`, `@section('content')`, and optional `@section('cta_url')` / `@section('cta_text')`.
- **Other projects:** edit the generated `emails/layout.html`.
- Existing layout files are never overwritten.

Skip auto-config: `npx munumail --no-config`

---

## 🖥️ Global Install

Install once, use for every project.

| Platform | One-line command |
|---|---|
| **Windows** (Laragon / XAMPP / DevBox Pro) | `npm install -g https://github.com/nuzlee/munumail/tarball/main && munumail --autostart` |
| **Linux / macOS** | `npm install -g github:nuzlee/munumail && munumail` |

**Windows:**
- Starts automatically with your stack, frees ports 1025 & 8025 and opens the Web UI.
- Laragon: MunuMail is added to `usr\Procfile` and any mail relay using ports 1025 & 8025 is commented out (backup: `Procfile.munumail.bak`). Restart Laragon afterwards.
- Use the tarball URL; `github:` installs may leave an empty folder.
- Remove: `munumail --remove-autostart`

**Per-project setup:** global install does not modify project files automatically. Run this once inside each project (no reinstall needed) to auto-configure `.env`, `composer dev` and install the email layout:

```bash
cd path/to/your-project && munumail
```

> `--autostart` is Windows-only.

---

## 🛠️ Troubleshooting (Windows)

**EBUSY / EPERM on update:** open PowerShell, then run this single command (stops MunuMail, reinstalls, re-enables auto-run).

```powershell
Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'munumail') -or ($_.Name -eq 'cmd.exe' -and $_.CommandLine -match 'Procfile\.bat.*munumail') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; npm install -g https://github.com/nuzlee/munumail/tarball/main; if ($?) { munumail --autostart }
```

---

## ⚙️ Configuration

| CLI | Env Variable | Default | Description |
|---|---|---|---|
| `--smtp-port` | `MUNUMAIL_SMTP_PORT` | `1025` | SMTP port |
| `--http-port` | `MUNUMAIL_HTTP_PORT` | `8025` | Web UI port |
| `--host` | `MUNUMAIL_HOST` | `127.0.0.1` | Bind address |
| `--max` | `MUNUMAIL_MAX` | `500` | Max stored emails |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Skip auto-config |
| `--no-kill` | – | – | Keep other mail relays |
| `--no-open` | – | – | Don't open browser |
| `--autostart` / `--remove-autostart` | – | – | Add / remove auto-run (Windows) |

## 🔌 REST API

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/messages` | List emails |
| `GET` | `/api/messages/:id` | Email details |
| `DELETE` | `/api/messages` | Delete all |
| `DELETE` | `/api/messages/:id` | Delete one |
| `GET` | `/api/events` | Real-time SSE |

## 🔐 Security

- **In-memory:** emails are erased when MunuMail stops.
- **Development only:** not for production.
- **Network:** keep `--host` at `127.0.0.1`; `0.0.0.0` exposes emails to your network.

---

Works with Laravel, PHP, Node.js, Laragon, XAMPP, DevBox Pro and any SMTP-capable app.

**Developer:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail

**Capture Emails. Preview Instantly. Develop Faster.**
