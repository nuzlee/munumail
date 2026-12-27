# 📬 MunuMail

**Ultra-lightweight local SMTP server for developers (Go single binary)**

Capture, preview, test, and manage emails during development — no real mail server or runtime dependencies needed.

🌐 **English** · [Bahasa Melayu](readme-my.md) · [Docs (EN)](docs/docs-eng.md) · [Docs (MY)](docs/docs-my.md)

![MunuMail Web UI](docs/preview.gif?v=3)

## ✨ Highlights

- **Single Go Binary** (~12 MB) with embedded Web UI, offline assets & optional SQLite persistence
- **Multi-Framework Auto-Config** – Laravel, Symfony, Node.js/Next.js, Django, Spring Boot, Rails
- **Local Env Support** – Laragon (prompts before disabling conflicting relays), XAMPP, DevBox Pro
- **Full SMTP Stack** – `STARTTLS` (auto self-signed), implicit SSL/TLS (`--smtp-tls`), accept-any `AUTH`, SMTP relay/forwarding & POP3
- **Testing & Inspection** – HTML compatibility check, link checker, spam check (Rspamd / built-in), tagging, OTP extraction, responsive preview
- **Automation** – REST API, SSE real-time events, incoming webhooks, Web UI Basic Auth & HTTPS, Docker ready

## 🚀 Quick Start

```powershell
# Windows (Laragon — no Go required)
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile munumail.exe; .\munumail.exe --install
```

```bash
# Run in any project
munumail
```

Open **http://127.0.0.1:8687** (SMTP: `127.0.0.1:2106`).

```bash
# Docker
docker compose up -d
```

## 📖 Documentation

See **[docs/docs-eng.md](docs/docs-eng.md)** (English) or **[docs/docs-my.md](docs/docs-my.md)** (Bahasa Melayu) for full CLI flags, environment variables, REST API endpoints, SMTP/POP3/TLS setup, auto-config details, and Docker usage.

---

**Developer:** nuzlee.dev · **GitHub:** https://github.com/nuzlee/munumail
