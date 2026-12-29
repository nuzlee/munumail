# 📬 MunuMail — Full Documentation

[← Back to Main Page](https://nuzlee.github.io/munumail/) · [Bahasa Melayu](docs-my)

MunuMail is an ultra-lightweight local SMTP server (single binary) for capturing, previewing, testing, and managing emails during development.

---

## 1. Installation & Updates

### Windows

**PowerShell**

```powershell
Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile "$env:TEMP\munumail.exe"; if ($?) { & "$env:TEMP\munumail.exe" --install; Remove-Item "$env:TEMP\munumail.exe" -Force -ErrorAction SilentlyContinue }
```

**CMD Windows / Cmder (Laragon)**

```cmd
curl.exe -fL "https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe" -o "%TEMP%\munumail.exe" && "%TEMP%\munumail.exe" --install && del "%TEMP%\munumail.exe"
```

`--install` detects and configures the following environments automatically:

#### Laragon
- Detects Laragon (`LARAGON_ROOT`, `D:\laragon`, `C:\laragon`, `E:\laragon`, `F:\laragon`)
- Installs `munumail.exe`, `README.md`, `docs/*.md`, and `LICENSE` to `<laragon>\bin\munumail\`
- Adds `<laragon>\bin\munumail` to User `PATH`
- Adds MunuMail to Laragon `usr\Procfile`
- **Prompts before disabling** conflicting mail relays (`mailpit`, `mailhog`, `mailcatcher`) — press **Enter** to disable (creates `.munumail.bak`) or type **`no`** to keep them enabled.

#### XAMPP
- Detects XAMPP (`XAMPP_ROOT`, `C:\xampp`, `D:\xampp`, `E:\xampp`, `F:\xampp`)
- Updates `php\php.ini` (`SMTP`, `smtp_port`) and `sendmail\sendmail.ini` (`smtp_server`, `smtp_port`, `auth_username`, `auth_password`)
- Press **Enter** to disable/override conflicting settings (creates `.munumail.bak`) or type **`no`** to keep them enabled.

#### DevBox Pro
- Detects DevBox Pro (`DEVBOX_ROOT`, `devbox`, `DevBoxPro`)
- Updates `.env` and `php\php.ini`
- Press **Enter** to disable/override conflicting settings (creates `.munumail.bak`) or type **`no`** to keep them enabled.

### Standalone (Without Laragon / XAMPP / DevBox Pro)

Download the prebuilt binary for your OS from [GitHub Releases](https://github.com/nuzlee/munumail/releases/latest):

- **Windows (PowerShell):**
  ```powershell
  mkdir "$env:LOCALAPPDATA\munumail" -Force | Out-Null
  Invoke-WebRequest https://github.com/nuzlee/munumail/releases/latest/download/munumail-windows-amd64.exe -OutFile "$env:LOCALAPPDATA\munumail\munumail.exe"
  # Optional: add to User PATH
  [Environment]::SetEnvironmentVariable('Path', ([Environment]::GetEnvironmentVariable('Path','User') + ";$env:LOCALAPPDATA\munumail"), 'User')
  # Run inside any project folder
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
  # Run inside any project folder
  munumail
  ```
- **macOS (Apple Silicon / arm64):**
  ```bash
  curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-darwin-arm64 -o munumail
  chmod +x munumail
  sudo mv munumail /usr/local/bin/munumail
  # Run inside any project folder
  munumail
  ```
- **macOS (Intel / amd64):**
  ```bash
  curl -fL https://github.com/nuzlee/munumail/releases/latest/download/munumail-darwin-amd64 -o munumail
  chmod +x munumail
  sudo mv munumail /usr/local/bin/munumail
  # Run inside any project folder
  munumail
  ```

### Self-Update

```bash
munumail --update
```

### Build from Source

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

Or build manually:

```bash
docker build -t munumail .
docker run -d -p 2106:2106 -p 8687:8687 -p 1110:1110 --name munumail munumail
```

---

## 2. Auto-Configuration

Running `munumail` inside a project directory automatically configures SMTP (`127.0.0.1:2106` by default). Skip with `--no-config` or `MUNUMAIL_NO_CONFIG=1`.

### Supported Frameworks (`.env`, `.env.local`, `application.properties`)

| Framework | Keys Updated |
|---|---|
| **Laravel / PHP** | `MAIL_MAILER`, `MAIL_HOST`, `MAIL_PORT`, `MAIL_USERNAME`, `MAIL_PASSWORD`, `MAIL_ENCRYPTION` |
| **Symfony / Mailer DSN** | `MAILER_DSN=smtp://127.0.0.1:2106` |
| **Node.js / Express / NestJS / Nodemailer** | `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_USERNAME`, `SMTP_PASS`, `SMTP_PASSWORD`, `SMTP_SECURE` |
| **NextAuth / Auth.js** | `EMAIL_SERVER`, `EMAIL_SERVER_HOST`, `EMAIL_SERVER_PORT` |
| **Django / Python** | `EMAIL_HOST`, `EMAIL_PORT`, `EMAIL_HOST_USER`, `EMAIL_HOST_PASSWORD`, `EMAIL_USE_TLS`, `EMAIL_USE_SSL` |
| **Spring Boot / Java** | `SPRING_MAIL_*` in `.env` and `spring.mail.*` in `application.properties` / `src/main/resources/application.properties` |
| **Ruby on Rails** | `SMTP_ADDRESS`, `SMTP_PORT`, `SMTP_USER_NAME`, `SMTP_PASSWORD`, `SMTP_AUTHENTICATION`, `SMTP_ENABLE_STARTTLS_AUTO` |

### Supported Local Environments

- **Laragon** – auto-install, `PATH`, `usr\Procfile` (with confirmation prompt before disabling conflicting mail relays)
- **XAMPP** – detects `XAMPP_ROOT` or `C:\`–`F:\xampp`, updates `php\php.ini` and `sendmail\sendmail.ini` (`.munumail.bak` backup created)
- **DevBox Pro** – detects `DEVBOX_ROOT` or `devbox`/`DevBoxPro` folders, updates `.env` and `php\php.ini` (`.munumail.bak` backup created)

### Extra Project Integration

- Adds `"mail": "munumail"` to `package.json` if present
- Adds `"munumail"` to `composer dev` in Laravel 11+
- Generates a starter email layout (`resources/views/emails/layout.blade.php` for Laravel, `emails/layout.html` for other projects) without overwriting existing files
- Adds `127.0.0.1 munumail` to hosts file if permitted

---

## 3. CLI Flags & Environment Variables

| CLI Flag | Env Variable | Default | Description |
|---|---|---|---|
| `--smtp-port <n>` | `MUNUMAIL_SMTP_PORT` | `2106` | SMTP port |
| `--http-port <n>` | `MUNUMAIL_HTTP_PORT` | `8687` | Web UI & REST API port |
| `--pop3-port <n>` | `MUNUMAIL_POP3_PORT` | `0` (off) | Enable POP3 server on this port (e.g. `1110`) |
| `--host <addr>` | `MUNUMAIL_HOST` | `127.0.0.1` | Bind address (`0.0.0.0` for Docker/LAN) |
| `--max <n>` | `MUNUMAIL_MAX` | `500` | Maximum stored emails |
| `--db <path>` | `MUNUMAIL_DB` | `<config>/munumail/munumail.db` | SQLite database path (when Save toggle is ON) |
| `--webhook-url <url>` | `MUNUMAIL_WEBHOOK_URL` | – | POST incoming emails as JSON to this webhook URL |
| `--smtp-tls` | `MUNUMAIL_SMTP_TLS` | `false` | Enable implicit SSL/TLS on SMTP (`STARTTLS` is always enabled) |
| `--smtp-relay <host:port>` | `MUNUMAIL_SMTP_RELAY` | – | Forward incoming emails to an upstream SMTP server |
| `--rspamd-url <url>` | `MUNUMAIL_RSPAMD_URL` | – | Rspamd HTTP URL for spam checking (falls back to built-in checker) |
| `--ui-auth <user:pass>` | `MUNUMAIL_UI_AUTH` | – | Protect Web UI & REST API with HTTP Basic Auth |
| `--ui-tls` | `MUNUMAIL_UI_TLS` | `false` | Serve Web UI & REST API over HTTPS (self-signed cert) |
| `--no-config` | `MUNUMAIL_NO_CONFIG` | – | Skip auto-configuration |
| `--no-kill` | – | – | Skip stopping conflicting processes on target ports |
| `--no-open` | – | – | Do not open browser automatically |
| `--background` | – | – | Run silently in background |
| `--watch-laragon` | – | – | Auto-stop when `laragon.exe` exits (Windows) |
| `--watch-xampp` | – | – | Auto-stop when `xampp-control.exe` exits (Windows) |
| `--watch-devbox` | – | – | Auto-stop when `devbox.exe` / `devboxpro.exe` exits (Windows) |
| `--update` | – | – | Download and install latest GitHub release |
| `--install` | – | – | Install to Laragon & add to `PATH` (Windows) |
| `--autostart` / `--remove-autostart` | – | – | Add / remove Laragon auto-run (Windows) |
| `--list-relays` | – | – | Auto-detect and list all local mail relays & status |
| `--disable-relays` | – | – | Disable detected mail relays (Laragon `Procfile` + stop processes) |
| `--enable-relays` | – | – | Re-enable previously disabled mail relays in Laragon `Procfile` |

---

## 4. SMTP, TLS, Auth & POP3

- **STARTTLS**: Always advertised on `EHLO` (`250-STARTTLS`) using an auto-generated in-memory self-signed certificate (no cert files required).
- **Implicit SSL/TLS**: Pass `--smtp-tls` to wrap the entire SMTP listener in TLS.
- **Authentication**: Supports `AUTH PLAIN` and `AUTH LOGIN` in **accept-any** mode (returns `235 Authentication successful`).
- **SMTP Relay / Forwarding**: Set `--smtp-relay smtp.example.com:587` to auto-forward incoming emails, or trigger manually via `POST /api/messages/:id/relay`.
- **POP3**: Pass `--pop3-port 1110` to enable a POP3 server supporting `USER`, `PASS`, `STAT`, `LIST`, `RETR`, `DELE`, `NOOP`, `RSET`, `QUIT`.

---

## 5. REST API & Real-Time Events

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/messages` | List email summaries (includes `otp` and `tags`) |
| `GET` | `/api/messages/:id` | Full email details (HTML, text, headers, attachments, tags) |
| `DELETE` | `/api/messages` | Delete all emails |
| `DELETE` | `/api/messages/:id` | Delete a single email |
| `GET` | `/api/messages/:id/attachments/:index` | Download attachment |
| `GET` | `/api/messages/:id/html-check` | HTML email compatibility score & warnings |
| `GET` | `/api/messages/:id/link-check` | Check HTTP status of URLs in the email |
| `GET` | `/api/messages/:id/spam-check` | Spam check via Rspamd or built-in heuristic engine |
| `POST` | `/api/messages/:id/tags` | Add tag (`{"tag": "important"}`) |
| `DELETE` | `/api/messages/:id/tags/:tag` | Remove tag |
| `POST` | `/api/messages/:id/relay` | Forward message (`{"relay": "host:port"}` optional if default set) |
| `GET` | `/api/events` | Real-time SSE stream (`new`, `delete`, `clear`, `tags`, `settings`) |
| `GET` / `POST` | `/api/settings` | Get / toggle SQLite persistence (`{"persist": true/false}`) |

---

## 6. Security Notes

- Designed for **local development only**, not production mail delivery.
- Keep `--host` at `127.0.0.1` unless running inside Docker or a trusted LAN.
- If exposing over a network, enable `--ui-auth user:pass` and `--ui-tls`.


## Project Auth (UAT Mode)

MunuMail includes an optional **Project Auth** toggle directly in the Web UI for UAT testing with real project email addresses.

- **Default (`Login Here`)**: Incoming emails are still captured and stored in memory, but hidden from the inbox list until **Login Here** is clicked and a user signs in.
- **Active (`Project Auth: ON`)**: Prompts for a project email login (no password or registration required, with a **Back to Normal Mode** button). Emails are strictly filtered per logged-in recipient (`Rcpt`, `To`, `CC`). The auth bar displays the full email on top, a green `Project Auth: ON` status badge below, and only **Sign Out** returns to normal mode.
- **Auto-Detect MariaDB Users**: Reads `DB_CONNECTION` (`mysql`/`mariadb`), `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, and `DB_PASSWORD` from the current project's `.env` and lists `users.email` via `GET /api/project/users`.
- **CLI Flag / Env**: `--uat-auth` or `MUNUMAIL_UAT_AUTH=1` starts MunuMail with Project Auth enabled.

### Auth & Project Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/auth/me` | Returns `{ authEnabled, user, domain }` |
| `POST` | `/api/auth/toggle` | Enables or disables Project Auth live (`{ enabled }`) |
| `POST` | `/api/auth/project-login` | Logs in with a project email (`{ email }`) |
| `POST` | `/api/auth/logout` | Clears the active session |
| `GET` | `/api/project/users` | Auto-detects `users.email` from `.env` MariaDB/MySQL |

## Install & Uninstall

> On Windows, run your terminal as **Administrator** so MunuMail can update the system `hosts` file automatically.

- **`munumail --install`**:
  - Prompts for language (`English` / `Bahasa Melayu`).
  - Detects the actual Laragon directory automatically (`C:`, `D:`, `E:`, or `F:`).
  - Checks and adds `127.0.0.1 munumail` to the system `hosts` file (requires Administrator on Windows or `sudo` on Linux/macOS).
  - Scans `<laragon>\www\*` for folders with `.env`, lists them, and asks whether to auto-configure all projects, selected projects (e.g. `1,3`), or skip.
  - Writes `MAIL_MAILER=smtp`, `MAIL_HOST=munumail` (or `127.0.0.1` if `hosts` could not be updated), and `MAIL_PORT=2106`.
  - Prompts to optionally install the modern email layout template into selected `<laragon>\www\*` projects (auto-detects Laravel Blade vs HTML, never overwrites existing files).
- **`munumail --uninstall`**:
  - Prompts for language (`English` / `Bahasa Melayu`).
  - Removes `127.0.0.1 munumail` from the system `hosts` file.
  - Optionally restores `MAIL_HOST` / `MAIL_PORT` in selected `<laragon>\www\*` `.env` projects (defaults to `mailpit:1025`).
  - Deletes `<laragon>\bin\munumail` when run from outside that directory.
  - Removes the `Munumail` auto-run entry from Laragon `Procfile` and re-enables disabled mail relays.
