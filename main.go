package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Options struct {
	SMTPPort         int
	HTTPPort         int
	POP3Port         int
	Host             string
	Max              int
	DBPath           string
	WebhookURL       string
	SMTPTLS          bool
	SMTPRelay        string
	RspamdURL        string
	UIAuth           string
	UITLS            bool
	UATAuth          bool
	AutoConfig       bool
	AutoKill         bool
	AutoOpen         bool
	Background       bool
	WatchLaragon     bool
	WatchXAMPP       bool
	WatchDevBox      bool
	Update           bool
	Install          bool
	Uninstall        bool
	InstallAutostart bool
	RemoveAutostart  bool
	ListRelays       bool
	DisableRelays    bool
	EnableRelays     bool
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseArgs() Options {
	o := Options{
		SMTPPort:   envInt("MUNUMAIL_SMTP_PORT", 2106),
		HTTPPort:   envInt("MUNUMAIL_HTTP_PORT", 8687),
		POP3Port:   envInt("MUNUMAIL_POP3_PORT", 0),
		Host:       envStr("MUNUMAIL_HOST", "127.0.0.1"),
		Max:        envInt("MUNUMAIL_MAX", 500),
		DBPath:     envStr("MUNUMAIL_DB", ""),
		WebhookURL: envStr("MUNUMAIL_WEBHOOK_URL", ""),
		SMTPTLS:    os.Getenv("MUNUMAIL_SMTP_TLS") == "1" || os.Getenv("MUNUMAIL_SMTP_TLS") == "true",
		SMTPRelay:  envStr("MUNUMAIL_SMTP_RELAY", ""),
		RspamdURL:  envStr("MUNUMAIL_RSPAMD_URL", ""),
		UIAuth:     envStr("MUNUMAIL_UI_AUTH", ""),
		UITLS:      os.Getenv("MUNUMAIL_UI_TLS") == "1" || os.Getenv("MUNUMAIL_UI_TLS") == "true",
		UATAuth:    os.Getenv("MUNUMAIL_UAT_AUTH") == "1" || os.Getenv("MUNUMAIL_UAT_AUTH") == "true",
		AutoConfig: os.Getenv("MUNUMAIL_NO_CONFIG") == "",
		AutoKill:   true,
		AutoOpen:   os.Getenv("CI") == "",
	}

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--smtp-port":
			if i+1 < len(args) {
				i++
				if n, err := strconv.Atoi(args[i]); err == nil {
					o.SMTPPort = n
				}
			}
		case "--http-port":
			if i+1 < len(args) {
				i++
				if n, err := strconv.Atoi(args[i]); err == nil {
					o.HTTPPort = n
				}
			}
		case "--host":
			if i+1 < len(args) {
				i++
				o.Host = args[i]
			}
		case "--max":
			if i+1 < len(args) {
				i++
				if n, err := strconv.Atoi(args[i]); err == nil {
					o.Max = n
				}
			}
		case "--db":
			if i+1 < len(args) {
				i++
				o.DBPath = args[i]
			}
		case "--webhook-url":
			if i+1 < len(args) {
				i++
				o.WebhookURL = args[i]
			}
		case "--smtp-tls":
			o.SMTPTLS = true
		case "--uat-auth":
			o.UATAuth = true
		case "--pop3-port":
			if i+1 < len(args) {
				i++
				if n, err := strconv.Atoi(args[i]); err == nil {
					o.POP3Port = n
				}
			}
		case "--smtp-relay":
			if i+1 < len(args) {
				i++
				o.SMTPRelay = args[i]
			}
		case "--rspamd-url":
			if i+1 < len(args) {
				i++
				o.RspamdURL = args[i]
			}
		case "--ui-auth":
			if i+1 < len(args) {
				i++
				o.UIAuth = args[i]
			}
		case "--ui-tls":
			o.UITLS = true
		case "--no-config":
			o.AutoConfig = false
		case "--no-kill":
			o.AutoKill = false
		case "--no-open":
			o.AutoOpen = false
		case "--background":
			o.Background = true
		case "--watch-laragon":
			o.WatchLaragon = true
		case "--watch-xampp":
			o.WatchXAMPP = true
		case "--watch-devbox":
			o.WatchDevBox = true
		case "--update":
			o.Update = true
		case "--install":
			o.Install = true
		case "--uninstall":
			o.Uninstall = true
		case "--autostart":
			o.InstallAutostart = true
		case "--remove-autostart":
			o.RemoveAutostart = true
		case "--list-relays":
			o.ListRelays = true
		case "--disable-relays":
			o.DisableRelays = true
		case "--enable-relays":
			o.EnableRelays = true
		case "-h", "--help":
			fmt.Println(`munumail [options]
  --smtp-port <n>     SMTP port (default 2106)
  --http-port <n>     Web UI port (default 8687)
  --host <address>    Bind address (default 127.0.0.1; use 0.0.0.0 for Docker/LAN)
  --max <n>           Maximum stored emails (default 500)
  --db <path>         SQLite database path (default user config dir)
  --webhook-url <url> POST incoming emails as JSON to this webhook URL
  --smtp-tls          Enable implicit SSL/TLS on the SMTP port (off by default, like Mailpit)
  --smtp-relay <addr> Forward incoming emails to an upstream SMTP server (host:port)
  --pop3-port <n>     Enable POP3 server on the given port (e.g. 1110)
  --rspamd-url <url>  Rspamd HTTP URL for spam checking (falls back to built-in checker)
  --ui-auth <u:p>     Protect Web UI & REST API with HTTP Basic Auth (user:pass)
  --ui-tls            Serve Web UI & REST API over HTTPS (self-signed cert)
  --no-config         Skip auto-configuring project package.json and .env
  --no-kill           Skip auto-killing conflicting mail relays on target ports
  --no-open           Do not automatically open the browser
  --background        Run silently in the background without a terminal window
  --update            Download and install the latest release from GitHub
  --install           Install munumail.exe to <laragon>\bin\munumail & add to PATH
  --autostart         Add Laragon auto-run entry (Windows)
  --remove-autostart  Remove Laragon auto-run entry (Windows)
  --list-relays       Auto-detect and list all local mail relays & status
  --disable-relays    Disable detected mail relays (Laragon Procfile + stop processes)
  --enable-relays     Re-enable previously disabled mail relays in Laragon Procfile`)
			os.Exit(0)
		}
	}
	return o
}

func main() {
	cleanupOldBinary()
	o := parseArgs()

	if o.Update {
		handleUpdate()
	}

	if o.Background {
		if err := spawnBackground(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to start in background mode: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if o.Uninstall {
		handleUninstall(o)
	}

	if o.Install {
		promptLanguage()
		smtpHost := o.Host
		if ensureHostsEntry("munumail") {
			smtpHost = "munumail"
		}
		promptAndConfigWWWProjects(smtpHost, o.SMTPPort)
		promptAndInstallEmailLayout()
		o.AutoConfig = false
		handleInstall(o)
	}

	if o.InstallAutostart || o.RemoveAutostart {
		handleAutostart(o)
	}

	if o.ListRelays || o.DisableRelays || o.EnableRelays {
		handleRelays(o)
	}

	if o.AutoConfig {
		autoConfig(o)
	}

	if o.AutoKill {
		if killed := autoKillPorts([]int{o.SMTPPort, o.HTTPPort}); killed > 0 {
			time.Sleep(300 * time.Millisecond)
		}
	}

	app, err := startServers(o)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start munumail: %v\n", err)
		os.Exit(1)
	}

	hostDisplay := o.Host
	if hostDisplay == "0.0.0.0" {
		hostDisplay = "localhost"
	}
	hostsName := hostsEntryName()
	uiURL := fmt.Sprintf("http://%s:%d", hostDisplay, o.HTTPPort)
	if hostsName != "" {
		uiURL = fmt.Sprintf("http://%s:%d", hostsName, o.HTTPPort)
	}

	fmt.Printf("\n  munumail ready\n  SMTP  %s:%d\n  UI    http://%s:%d", o.Host, o.SMTPPort, hostDisplay, o.HTTPPort)
	if hostsName != "" {
		fmt.Printf("\n        http://%s:%d", hostsName, o.HTTPPort)
	}
	fmt.Print("\n\n")

	if o.AutoOpen {
		openBrowser(uiURL)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	if runtime.GOOS == "windows" {
		var watchProcs []string
		if o.WatchLaragon {
			watchProcs = append(watchProcs, "laragon.exe")
		}
		if o.WatchXAMPP {
			watchProcs = append(watchProcs, "xampp-control.exe")
		}
		if o.WatchDevBox {
			watchProcs = append(watchProcs, "devbox.exe", "devboxpro.exe")
		}
		if len(watchProcs) > 0 {
			go func() {
				ticker := time.NewTicker(3 * time.Second)
				defer ticker.Stop()
				for range ticker.C {
					out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
					if err != nil {
						continue
					}
					lower := strings.ToLower(string(out))
					alive := false
					for _, p := range watchProcs {
						if strings.Contains(lower, p) {
							alive = true
							break
						}
					}
					if !alive {
						sigCh <- os.Interrupt
						return
					}
				}
			}()
		}
	}

	<-sigCh

	_ = app.smtp.Close()
	if app.pop3 != nil {
		_ = app.pop3.Close()
	}
	_ = app.http.Close()
	_ = app.store.Close()
}
