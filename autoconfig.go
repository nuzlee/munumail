package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

var mailRelays = []string{
	"mailpit.exe",
	"mailhog.exe",
	"mailcatcher.exe",
	"smtp4dev.exe",
	"papercut.exe",
	"inbucket.exe",
	"fakemail.exe",
	"sendmail.exe",
}

var mailRelayNames = []string{
	"munumail",
	"mailpit",
	"mailhog",
	"mailcatcher",
	"smtp4dev",
	"papercut",
	"inbucket",
	"fakemail",
	"sendmail",
}

type DetectedRelay struct {
	Name    string
	Source  string // "procfile" or "process"
	Enabled bool
	Port    string
	Detail  string
}

func relayDefaultPort(name, detail string) string {
	if m := regexp.MustCompile(`:(\d{2,5})\b`).FindStringSubmatch(detail); len(m) > 1 {
		return m[1]
	}
	switch strings.ToLower(name) {
	case "munumail":
		return "2106/8687"
	case "mailpit", "mailhog":
		return "1025/8025"
	case "mailcatcher":
		return "1025/1080"
	case "smtp4dev":
		return "25/5000"
	case "papercut":
		return "25/37408"
	case "inbucket":
		return "2500/9000"
	default:
		return "-"
	}
}

func detectMailRelays() []DetectedRelay {
	var found []DetectedRelay

	// 1. Check Laragon Procfile entries (including munumail, both active and disabled)
	if procfile := laragonProcfilePath(); procfile != "" {
		if rawBytes, err := os.ReadFile(procfile); err == nil {
			reActive := regexp.MustCompile(`(?i)^\s*(munumail|mailpit|mailhog|mailcatcher|smtp4dev|papercut|inbucket|fakemail|sendmail)(\.exe|\s+admin)?\s*:`)
			reDisabled := regexp.MustCompile(`(?i)^\s*;\s*(munumail|mailpit|mailhog|mailcatcher|smtp4dev|papercut|inbucket|fakemail|sendmail)(\.exe|\s+admin)?\s*:.*;\s*disabled by munumail`)
			for _, line := range strings.Split(strings.ReplaceAll(string(rawBytes), "\r\n", "\n"), "\n") {
				trimmed := strings.TrimSpace(line)
				if m := reDisabled.FindStringSubmatch(line); len(m) > 1 {
					name := strings.ToLower(m[1])
					found = append(found, DetectedRelay{Name: name, Source: "procfile", Enabled: false, Port: relayDefaultPort(name, trimmed), Detail: trimmed})
				} else if m := reActive.FindStringSubmatch(line); len(m) > 1 {
					name := strings.ToLower(m[1])
					found = append(found, DetectedRelay{Name: name, Source: "procfile", Enabled: true, Port: relayDefaultPort(name, trimmed), Detail: trimmed})
				}
			}
		}
	}

	// 2. Check running processes
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output(); err == nil {
			lower := strings.ToLower(string(out))
			for _, name := range mailRelayNames {
				exe := name + ".exe"
				if strings.Contains(lower, `"`+strings.ToLower(exe)+`"`) {
					found = append(found, DetectedRelay{Name: name, Source: "process", Enabled: true, Port: relayDefaultPort(name, ""), Detail: exe + " (running)"})
				}
			}
		}
	} else {
		for _, name := range mailRelayNames {
			if exec.Command("pgrep", "-x", name).Run() == nil {
				found = append(found, DetectedRelay{Name: name, Source: "process", Enabled: true, Port: relayDefaultPort(name, ""), Detail: name + " (running)"})
			}
		}
	}
	return found
}

func setLaragonMailRelaysEnabled(enable bool) int {
	procfile := laragonProcfilePath()
	if procfile == "" {
		return 0
	}
	rawBytes, err := os.ReadFile(procfile)
	if err != nil {
		return 0
	}
	raw := string(rawBytes)
	eol := "\n"
	if strings.Contains(raw, "\r\n") {
		eol = "\r\n"
	}

	reActive := regexp.MustCompile(`(?i)^\s*(mailpit|mailhog|mailcatcher|smtp4dev|papercut|inbucket|fakemail|sendmail)(\.exe|\s+admin)?\s*:`)
	reDisabled := regexp.MustCompile(`(?i)^\s*;\s*(.*?)\s*;\s*disabled by munumail\s*$`)
	inLines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	outLines := make([]string, len(inLines))
	changed := 0

	for i, line := range inLines {
		if enable {
			if m := reDisabled.FindStringSubmatch(line); len(m) > 1 {
				outLines[i] = strings.TrimSpace(m[1])
				changed++
			} else {
				outLines[i] = line
			}
		} else {
			if reActive.MatchString(line) {
				outLines[i] = "; " + strings.TrimSpace(line) + "  ; disabled by munumail"
				changed++
			} else {
				outLines[i] = line
			}
		}
	}
	if changed > 0 {
		if !enable && !fileExists(procfile+".munumail.bak") {
			_ = os.WriteFile(procfile+".munumail.bak", rawBytes, 0644)
		}
		_ = os.WriteFile(procfile, []byte(strings.Join(outLines, eol)), 0644)
	}
	return changed
}

func toggleProcfileLine(targetLine string, enable bool) bool {
	procfile := laragonProcfilePath()
	if procfile == "" {
		return false
	}
	rawBytes, err := os.ReadFile(procfile)
	if err != nil {
		return false
	}
	raw := string(rawBytes)
	eol := "\n"
	if strings.Contains(raw, "\r\n") {
		eol = "\r\n"
	}
	reDisabled := regexp.MustCompile(`(?i)^\s*;\s*(.*?)\s*;\s*disabled by munumail\s*$`)
	inLines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	outLines := make([]string, len(inLines))
	changed := false

	for i, line := range inLines {
		if strings.TrimSpace(line) == strings.TrimSpace(targetLine) {
			if enable {
				if m := reDisabled.FindStringSubmatch(line); len(m) > 1 {
					outLines[i] = strings.TrimSpace(m[1])
					changed = true
					continue
				}
			} else {
				if !strings.HasPrefix(strings.TrimSpace(line), ";") {
					outLines[i] = "; " + strings.TrimSpace(line) + "  ; disabled by munumail"
					changed = true
					continue
				}
			}
		}
		outLines[i] = line
	}
	if changed {
		if !enable && !fileExists(procfile+".munumail.bak") {
			_ = os.WriteFile(procfile+".munumail.bak", rawBytes, 0644)
		}
		_ = os.WriteFile(procfile, []byte(strings.Join(outLines, eol)), 0644)
	}
	return changed
}

func uniqueRelayNames(relays []DetectedRelay) []string {
	seen := map[string]struct{}{}
	var names []string
	for _, r := range relays {
		if _, ok := seen[r.Name]; !ok {
			seen[r.Name] = struct{}{}
			names = append(names, r.Name)
		}
	}
	return names
}

func setRelayEnabledByName(targetName string, enable bool) int {
	changed := 0
	if procfile := laragonProcfilePath(); procfile != "" {
		if rawBytes, err := os.ReadFile(procfile); err == nil {
			raw := string(rawBytes)
			eol := "\n"
			if strings.Contains(raw, "\r\n") {
				eol = "\r\n"
			}
			reActive := regexp.MustCompile(`(?i)^\s*` + regexp.QuoteMeta(targetName) + `(\.exe|\s+admin)?\s*:`)
			reDisabled := regexp.MustCompile(`(?i)^\s*;\s*(` + regexp.QuoteMeta(targetName) + `(?:\.exe|\s+admin)?\s*:.*?)\s*;\s*disabled by munumail\s*$`)
			inLines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
			outLines := make([]string, len(inLines))

			for i, line := range inLines {
				if enable {
					if m := reDisabled.FindStringSubmatch(line); len(m) > 1 {
						outLines[i] = strings.TrimSpace(m[1])
						changed++
						continue
					}
				} else {
					if reActive.MatchString(line) {
						outLines[i] = "; " + strings.TrimSpace(line) + "  ; disabled by munumail"
						changed++
						continue
					}
				}
				outLines[i] = line
			}
			if changed > 0 {
				if !enable && !fileExists(procfile+".munumail.bak") {
					_ = os.WriteFile(procfile+".munumail.bak", rawBytes, 0644)
				}
				_ = os.WriteFile(procfile, []byte(strings.Join(outLines, eol)), 0644)
			}
		}
	}

	if !enable {
		if runtime.GOOS == "windows" {
			exe := targetName + ".exe"
			if exec.Command("taskkill", "/IM", exe, "/F").Run() == nil {
				fmt.Printf("  ✔ Stopped running process: %s\n", exe)
				changed++
			}
		} else {
			if exec.Command("pkill", "-x", targetName).Run() == nil {
				fmt.Printf("  ✔ Stopped running process: %s\n", targetName)
				changed++
			}
		}
	}
	return changed
}

func handleRelays(o Options) {
	if o.ListRelays {
		relays := detectMailRelays()
		enabledCount := 0
		for _, r := range relays {
			if r.Enabled {
				enabledCount++
			}
		}
		disabledCount := len(relays) - enabledCount

		fmt.Println()
		fmt.Println("  ╭──────────────────────────────────────────────────────────────────────────────╮")
		fmt.Printf("  │  LOCAL MAIL RELAYS                                  %d active · %d disabled   │\n", enabledCount, disabledCount)
		fmt.Println("  ╰──────────────────────────────────────────────────────────────────────────────╯")
		if len(relays) == 0 {
			fmt.Println("\n    No mail relays detected.")
			fmt.Println()
			os.Exit(0)
		}
		fmt.Println()
		fmt.Printf("    %-3s  %-7s  %-11s  %-10s  %-9s  %s\n", "#", "STATUS", "RELAY", "PORT", "SOURCE", "DETAIL")
		fmt.Println("    " + strings.Repeat("─", 76))
		for i, r := range relays {
			status := "● ON "
			if !r.Enabled {
				status = "○ OFF"
			}
			port := r.Port
			if port == "" {
				port = "-"
			}
			detail := strings.TrimSpace(r.Detail)
			detail = strings.TrimPrefix(detail, "; ")
			if idx := strings.Index(strings.ToLower(detail), "; disabled by munumail"); idx != -1 {
				detail = strings.TrimSpace(detail[:idx])
			}
			if len(detail) > 36 {
				detail = detail[:33] + "..."
			}
			fmt.Printf("    %-3d  %-7s  %-11s  %-10s  %-9s  %s\n", i+1, status, r.Name, port, r.Source, detail)
		}
		fmt.Println()
		fmt.Println("    " + strings.Repeat("─", 76))
		fmt.Print("    [d] Disable relay    [e] Enable relay    [Enter] Exit\n    › ")
		reader := bufio.NewReader(os.Stdin)
		ans, _ := reader.ReadString('\n')
		action := strings.ToLower(strings.TrimSpace(ans))

		if action == "d" || action == "disable" || action == "e" || action == "enable" {
			enable := action == "e" || action == "enable"
			names := uniqueRelayNames(relays)
			label := "disable"
			if enable {
				label = "enable"
			}
			fmt.Printf("\n    Select relay to %s:\n", label)
			for i, name := range names {
				fmt.Printf("      %d. %s\n", i+1, name)
			}
			fmt.Print("    › ")
			pick, _ := reader.ReadString('\n')
			idx, err := strconv.Atoi(strings.TrimSpace(pick))
			if err != nil || idx < 1 || idx > len(names) {
				fmt.Println("\n  No changes made.")
			} else {
				target := names[idx-1]
				n := setRelayEnabledByName(target, enable)
				verb := "Disabled"
				if enable {
					verb = "Re-enabled"
				}
				fmt.Printf("\n  ✔ %s %s (%d item(s) updated).\n", verb, target, n)
			}
		} else {
			fmt.Println("\n  No changes made.")
		}
		fmt.Println()
		os.Exit(0)
	}

	if o.DisableRelays {
		n := setLaragonMailRelaysEnabled(false)
		fmt.Printf("  Disabled %d mail relay entry(ies) in Laragon Procfile.\n", n)
		if runtime.GOOS == "windows" {
			for _, exe := range mailRelays {
				if exec.Command("taskkill", "/IM", exe, "/F").Run() == nil {
					fmt.Printf("  Stopped running process: %s\n", exe)
				}
			}
		}
		os.Exit(0)
	}

	if o.EnableRelays {
		n := setLaragonMailRelaysEnabled(true)
		fmt.Printf("  Re-enabled %d mail relay entry(ies) in Laragon Procfile.\n", n)
		os.Exit(0)
	}
}

func detectLaragonDir() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	if envRoot := os.Getenv("LARAGON_ROOT"); envRoot != "" && fileExists(envRoot) {
		return envRoot
	}
	for _, drive := range []string{`D:\`, `C:\`, `E:\`, `F:\`} {
		p := filepath.Join(drive, "laragon")
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func laragonProcfilePath() string {
	root := detectLaragonDir()
	if root == "" {
		return ""
	}
	p := filepath.Join(root, "usr", "Procfile")
	if fileExists(p) {
		return p
	}
	return ""
}

func addToUserPath(dir string) {
	if runtime.GOOS != "windows" || dir == "" {
		return
	}
	ps := fmt.Sprintf(`$d='%s'; $p=[Environment]::GetEnvironmentVariable('Path','User'); if(-not $p){$p=''}; $parts=$p -split ';' | Where-Object {$_}; if($parts -notcontains $d){ [Environment]::SetEnvironmentVariable('Path', (($parts + $d) -join ';'), 'User'); Write-Output 'ADDED' }`, strings.ReplaceAll(dir, "'", "''"))
	out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
	if err == nil && strings.Contains(string(out), "ADDED") {
		fmt.Printf("  Auto-install: added %s to User PATH\n", dir)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func installToLaragon() (string, error) {
	root := detectLaragonDir()
	if root == "" {
		return "", fmt.Errorf("Laragon not detected on C:, D:, E:, or F:")
	}
	targetDir := filepath.Join(root, "bin", "munumail")
	targetExe := filepath.Join(targetDir, "munumail.exe")

	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	exeReal, _ := filepath.EvalSymlinks(exePath)
	if exeReal == "" {
		exeReal = exePath
	}

	if !strings.EqualFold(filepath.Clean(exeReal), filepath.Clean(targetExe)) {
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return "", err
		}
		if err := copyFile(exeReal, targetExe); err != nil {
			return "", err
		}
		fmt.Printf("  Auto-install: copied munumail.exe to %s\n", targetExe)
	}
	targetReadme := filepath.Join(targetDir, "README.md")
	if err := os.WriteFile(targetReadme, readmeMD, 0644); err == nil {
		fmt.Printf("  Auto-install: copied README.md to %s\n", targetReadme)
	}
	targetLicense := filepath.Join(targetDir, "LICENSE")
	if err := os.WriteFile(targetLicense, licenseBytes, 0644); err == nil {
		fmt.Printf("  Auto-install: copied LICENSE to %s\n", targetLicense)
	}
	if err := fs.WalkDir(docsFS, "docs", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := docsFS.ReadFile(p)
		if err != nil {
			return err
		}
		dst := filepath.Join(targetDir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0644)
	}); err == nil {
		fmt.Printf("  Auto-install: copied docs/ to %s\n", filepath.Join(targetDir, "docs"))
	}
	addToUserPath(targetDir)
	return targetExe, nil
}

func setLaragonProcfileEntry(enable bool) {
	procfile := laragonProcfilePath()
	if procfile == "" {
		return
	}
	rawBytes, err := os.ReadFile(procfile)
	if err != nil {
		return
	}
	raw := string(rawBytes)
	eol := "\n"
	if strings.Contains(raw, "\r\n") {
		eol = "\r\n"
	}

	reMunu := regexp.MustCompile(`(?i)^\s*munumail(\s+admin)?\s*:`)
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if !reMunu.MatchString(l) {
			lines = append(lines, l)
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	if enable {
		exePath := ""
		if root := detectLaragonDir(); root != "" {
			candidate := filepath.Join(root, "bin", "munumail", "munumail.exe")
			if fileExists(candidate) {
				exePath = candidate
			}
		}
		if exePath == "" {
			var err error
			exePath, err = os.Executable()
			if err != nil {
				return
			}
		}
		exeDir := filepath.Dir(exePath)
		exeName := filepath.Base(exePath)
		lines = append(lines, fmt.Sprintf("Munumail : autorun %s --no-config --background --watch-laragon & exit PWD=%s", exeName, exeDir))
	}

	next := strings.Join(lines, eol) + eol
	if next != raw {
		if err := os.WriteFile(procfile, []byte(next), 0644); err == nil {
			action := "removed"
			if enable {
				action = "added"
			}
			fmt.Printf("  Auto-config: %s Munumail in Laragon Procfile (%s)\n", action, procfile)
		}
	}
}

func disableLaragonMailRelays() {
	procfile := laragonProcfilePath()
	if procfile == "" {
		return
	}
	rawBytes, err := os.ReadFile(procfile)
	if err != nil {
		return
	}
	raw := string(rawBytes)
	eol := "\n"
	if strings.Contains(raw, "\r\n") {
		eol = "\r\n"
	}

	reRelay := regexp.MustCompile(`(?i)^\s*(mailpit|mailhog|mailcatcher)(\.exe|\s+admin)?\s*:`)
	var matchedLines []string
	inLines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for _, line := range inLines {
		if reRelay.MatchString(line) {
			matchedLines = append(matchedLines, strings.TrimSpace(line))
		}
	}
	if len(matchedLines) == 0 {
		return
	}

	if isMS() {
		fmt.Printf("\n  Mail relay bertindih ditemui dalam Laragon (%s):\n", procfile)
		for i, ml := range matchedLines {
			fmt.Printf("    [%d] %s\n", i+1, ml)
		}
		fmt.Println("\n  Matikan mail relay ini supaya tidak bertindih dengan MunuMail?")
		fmt.Println("    [Enter] Ya, matikan")
		fmt.Println("    [no]    Langkau")
		fmt.Print("\n  Pilihan anda: ")
	} else {
		fmt.Printf("\n  Conflicting mail relay(s) found in Laragon (%s):\n", procfile)
		for i, ml := range matchedLines {
			fmt.Printf("    [%d] %s\n", i+1, ml)
		}
		fmt.Println("\n  Disable these mail relays so they do not conflict with MunuMail?")
		fmt.Println("    [Enter] Yes, disable")
		fmt.Println("    [no]    Skip")
		fmt.Print("\n  Your choice: ")
	}
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer == "no" || answer == "n" {
		fmt.Println("  Auto-config: skipped disabling conflicting mail relays.")
		return
	}

	outLines := make([]string, len(inLines))
	for i, line := range inLines {
		if reRelay.MatchString(line) {
			outLines[i] = "; " + strings.TrimSpace(line) + "  ; disabled by munumail"
		} else {
			outLines[i] = line
		}
	}
	_ = os.WriteFile(procfile+".munumail.bak", rawBytes, 0644)
	_ = os.WriteFile(procfile, []byte(strings.Join(outLines, eol)), 0644)
	fmt.Printf("  Auto-config: disabled conflicting mail relays in Laragon (%s)\n", procfile)
}

func hostsFilePath() string {
	if runtime.GOOS == "windows" {
		sysRoot := os.Getenv("SystemRoot")
		if sysRoot == "" {
			sysRoot = `C:\Windows`
		}
		return filepath.Join(sysRoot, "System32", "drivers", "etc", "hosts")
	}
	return "/etc/hosts"
}

func hostsEntryName() string {
	b, err := os.ReadFile(hostsFilePath())
	if err != nil {
		return ""
	}
	if regexp.MustCompile(`(?m)^\s*127\.0\.0\.1\s+munumail(?:\s|$|#)`).Match(b) {
		return "munumail"
	}
	re := regexp.MustCompile(`(?m)^\s*127\.0\.0\.1\s+(munumail(?:\.[a-zA-Z0-9-]+)*)\b`)
	if m := re.FindSubmatch(b); len(m) > 1 {
		return string(m[1])
	}
	return ""
}

func hasHostsEntry() bool {
	return hostsEntryName() != ""
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func updateEnvSMTP(envPath, smtpHost string, smtpPort int) bool {
	b, err := os.ReadFile(envPath)
	if err != nil {
		return false
	}
	raw := string(b)
	portStr := strconv.Itoa(smtpPort)
	dsn := fmt.Sprintf("smtp://%s:%s", smtpHost, portStr)

	updates := [][2]string{
		// Laravel / PHP
		{"MAIL_MAILER", "smtp"},
		{"MAIL_HOST", smtpHost},
		{"MAIL_PORT", portStr},
		{"MAIL_USERNAME", "null"},
		{"MAIL_PASSWORD", "null"},
		{"MAIL_ENCRYPTION", "null"},
		// Symfony / Mailer DSN
		{"MAILER_DSN", dsn},
		// Node.js / Express / NestJS / Nodemailer / Generic
		{"SMTP_HOST", smtpHost},
		{"SMTP_PORT", portStr},
		{"SMTP_USER", ""},
		{"SMTP_USERNAME", ""},
		{"SMTP_PASS", ""},
		{"SMTP_PASSWORD", ""},
		{"SMTP_SECURE", "false"},
		{"SMTP_ADDRESS", smtpHost},
		{"SMTP_USER_NAME", ""},
		{"SMTP_AUTHENTICATION", ""},
		{"SMTP_ENABLE_STARTTLS_AUTO", "false"},
		// NextAuth / Auth.js
		{"EMAIL_SERVER", dsn},
		{"EMAIL_SERVER_HOST", smtpHost},
		{"EMAIL_SERVER_PORT", portStr},
		// Django / Python
		{"EMAIL_HOST", smtpHost},
		{"EMAIL_PORT", portStr},
		{"EMAIL_HOST_USER", ""},
		{"EMAIL_HOST_PASSWORD", ""},
		{"EMAIL_USE_TLS", "False"},
		{"EMAIL_USE_SSL", "False"},
		// Spring Boot / Java
		{"SPRING_MAIL_HOST", smtpHost},
		{"SPRING_MAIL_PORT", portStr},
		{"SPRING_MAIL_USERNAME", ""},
		{"SPRING_MAIL_PASSWORD", ""},
		{"SPRING_MAIL_PROPERTIES_MAIL_SMTP_AUTH", "false"},
		{"SPRING_MAIL_PROPERTIES_MAIL_SMTP_STARTTLS_ENABLE", "false"},
	}

	next := raw
	matched := false
	for _, kv := range updates {
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(kv[0]) + `=.*$`)
		if re.MatchString(next) {
			matched = true
			next = re.ReplaceAllString(next, kv[0]+"="+kv[1])
		}
	}
	if matched && next != raw {
		if os.WriteFile(envPath, []byte(next), 0644) == nil {
			fmt.Printf("  Auto-config: updated SMTP settings in %s (%s:%d)\n", filepath.Base(envPath), smtpHost, smtpPort)
			return true
		}
	}
	return false
}

func updateSpringProperties(propPath, smtpHost string, smtpPort int) bool {
	b, err := os.ReadFile(propPath)
	if err != nil {
		return false
	}
	raw := string(b)
	portStr := strconv.Itoa(smtpPort)
	updates := [][2]string{
		{"spring.mail.host", smtpHost},
		{"spring.mail.port", portStr},
		{"spring.mail.username", ""},
		{"spring.mail.password", ""},
		{"spring.mail.properties.mail.smtp.auth", "false"},
		{"spring.mail.properties.mail.smtp.starttls.enable", "false"},
	}
	next := raw
	matched := false
	for _, kv := range updates {
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(kv[0]) + `\s*=.*$`)
		if re.MatchString(next) {
			matched = true
			next = re.ReplaceAllString(next, kv[0]+"="+kv[1])
		}
	}
	if matched && next != raw {
		if os.WriteFile(propPath, []byte(next), 0644) == nil {
			fmt.Printf("  Auto-config: updated Spring Boot mail settings in %s (%s:%d)\n", filepath.Base(propPath), smtpHost, smtpPort)
			return true
		}
	}
	return false
}

func updateINIKey(path, label string, updates [][2]string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	raw := string(b)
	next := raw
	matched := false
	for _, kv := range updates {
		re := regexp.MustCompile(`(?m)^(\s*;?\s*)` + regexp.QuoteMeta(kv[0]) + `\s*=.*$`)
		if re.MatchString(next) {
			matched = true
			next = re.ReplaceAllString(next, kv[0]+"="+kv[1])
		}
	}
	if matched && next != raw {
		if !fileExists(path + ".munumail.bak") {
			_ = os.WriteFile(path+".munumail.bak", b, 0644)
		}
		if os.WriteFile(path, []byte(next), 0644) == nil {
			fmt.Printf("  Auto-config: updated %s (%s)\n", label, path)
			return true
		}
	}
	return false
}

func detectXAMPPDir() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	if envRoot := os.Getenv("XAMPP_ROOT"); envRoot != "" && fileExists(envRoot) {
		return envRoot
	}
	for _, drive := range []string{`C:\`, `D:\`, `E:\`, `F:\`} {
		p := filepath.Join(drive, "xampp")
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func autoConfigXAMPP(smtpHost string, smtpPort int) {
	root := detectXAMPPDir()
	if root == "" {
		return
	}
	portStr := strconv.Itoa(smtpPort)
	updateINIKey(filepath.Join(root, "php", "php.ini"), "XAMPP php.ini", [][2]string{
		{"SMTP", smtpHost},
		{"smtp_port", portStr},
	})
	updateINIKey(filepath.Join(root, "sendmail", "sendmail.ini"), "XAMPP sendmail.ini", [][2]string{
		{"smtp_server", smtpHost},
		{"smtp_port", portStr},
		{"auth_username", ""},
		{"auth_password", ""},
	})
}

func detectDevBoxProDir() string {
	if envRoot := os.Getenv("DEVBOX_ROOT"); envRoot != "" && fileExists(envRoot) {
		return envRoot
	}
	var candidates []string
	if runtime.GOOS == "windows" {
		for _, drive := range []string{`C:\`, `D:\`, `E:\`, `F:\`} {
			candidates = append(candidates, filepath.Join(drive, "devbox"), filepath.Join(drive, "DevBoxPro"))
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "devbox"), filepath.Join(home, "DevBoxPro"))
	}
	for _, p := range candidates {
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func autoConfigDevBoxPro(smtpHost string, smtpPort int) {
	root := detectDevBoxProDir()
	if root == "" {
		return
	}
	updateEnvSMTP(filepath.Join(root, ".env"), smtpHost, smtpPort)
	updateINIKey(filepath.Join(root, "php", "php.ini"), "DevBox Pro php.ini", [][2]string{
		{"SMTP", smtpHost},
		{"smtp_port", strconv.Itoa(smtpPort)},
	})
}

func autoConfig(o Options) {
	cwd, err := os.Getwd()
	if err != nil {
		return
	}
	smtpHost := o.Host
	if smtpHost == "0.0.0.0" {
		smtpHost = "127.0.0.1"
	}

	isSelf := false
	pkgPath := filepath.Join(cwd, "package.json")
	if b, err := os.ReadFile(pkgPath); err == nil {
		var pkg map[string]any
		if json.Unmarshal(b, &pkg) == nil {
			if name, ok := pkg["name"].(string); ok && name == "munumail" {
				isSelf = true
			}
			if !isSelf {
				scripts, ok := pkg["scripts"].(map[string]any)
				if !ok || scripts == nil {
					scripts = map[string]any{}
					pkg["scripts"] = scripts
				}
				if _, exists := scripts["mail"]; !exists {
					scripts["mail"] = "munumail"
					if out, err := json.MarshalIndent(pkg, "", "  "); err == nil {
						if os.WriteFile(pkgPath, append(out, '\n'), 0644) == nil {
							fmt.Println(`  Auto-config: added "mail": "munumail" script to package.json`)
						}
					}
				}
			}
		}
	}

	for _, envName := range []string{".env", ".env.local"} {
		updateEnvSMTP(filepath.Join(cwd, envName), smtpHost, o.SMTPPort)
	}

	for _, propRel := range []string{
		"application.properties",
		filepath.Join("src", "main", "resources", "application.properties"),
	} {
		updateSpringProperties(filepath.Join(cwd, propRel), smtpHost, o.SMTPPort)
	}

	if !isSelf {
		isLaravel := fileExists(filepath.Join(cwd, "artisan")) || fileExists(filepath.Join(cwd, "resources", "views"))
		layoutPath := filepath.Join(cwd, "emails", "layout.html")
		if isLaravel {
			layoutPath = filepath.Join(cwd, "resources", "views", "emails", "layout.blade.php")
		}
		if !fileExists(layoutPath) {
			if os.MkdirAll(filepath.Dir(layoutPath), 0755) == nil {
				if os.WriteFile(layoutPath, []byte(renderEmailLayout(isLaravel)), 0644) == nil {
					rel, _ := filepath.Rel(cwd, layoutPath)
					fmt.Printf("  Auto-config: created modern email layout at %s\n", rel)
				}
			}
		}

		composerPath := filepath.Join(cwd, "composer.json")
		if isLaravel && fileExists(composerPath) {
			if b, err := os.ReadFile(composerPath); err == nil {
				var composer map[string]any
				if json.Unmarshal(b, &composer) == nil {
					if scripts, ok := composer["scripts"].(map[string]any); ok {
						if dev, ok := scripts["dev"].([]any); ok {
							for i, item := range dev {
								cmd, ok := item.(string)
								if !ok || !strings.Contains(cmd, "concurrently") || strings.Contains(cmd, "munumail") {
									continue
								}
								if strings.Contains(cmd, "--names=") {
									reNames := regexp.MustCompile(`--names=([^\s]+)`)
									cmd = reNames.ReplaceAllString(cmd, "--names=$1,mail")
									cmd = strings.Replace(cmd, " --names=", ` "munumail" --names=`, 1)
								} else {
									cmd += ` "munumail"`
								}
								dev[i] = cmd
								if out, err := json.MarshalIndent(composer, "", "    "); err == nil {
									if os.WriteFile(composerPath, append(out, '\n'), 0644) == nil {
										fmt.Println(`  Auto-config: added auto-run "munumail" to composer.json (composer dev)`)
									}
								}
								break
							}
						}
					}
				}
			}
		}
	}

	hp := hostsFilePath()
	if b, err := os.ReadFile(hp); err == nil {
		hosts := string(b)
		if !regexp.MustCompile(`(?m)^\s*127\.0\.0\.1\s+munumail(?:\s|$|#)`).MatchString(hosts) {
			eol := "\n"
			if runtime.GOOS == "windows" {
				eol = "\r\n"
			}
			prefix := eol
			if strings.HasSuffix(hosts, "\n") {
				prefix = ""
			}
			f, err := os.OpenFile(hp, os.O_APPEND|os.O_WRONLY, 0644)
			if err == nil {
				_, _ = f.WriteString(prefix + "127.0.0.1 munumail" + eol)
				_ = f.Close()
				fmt.Println(`  Auto-config: added "127.0.0.1 munumail" to hosts`)
			} else if os.IsPermission(err) {
				fmt.Println(`  Note: run once as Administrator to auto-add "127.0.0.1 munumail" to hosts`)
			}
		}
	}

	_, _ = installToLaragon()
	disableLaragonMailRelays()
	setLaragonProcfileEntry(true)
	autoConfigXAMPP(smtpHost, o.SMTPPort)
	autoConfigDevBoxPro(smtpHost, o.SMTPPort)
}

func getPortPIDs(port int) []int {
	myPID := os.Getpid()
	seen := map[int]struct{}{}
	var pids []int
	suffix := fmt.Sprintf(":%d", port)

	if runtime.GOOS == "windows" {
		out, err := exec.Command("netstat", "-ano", "-p", "tcp").Output()
		if err != nil {
			return nil
		}
		for _, line := range strings.Split(string(out), "\n") {
			cols := strings.Fields(line)
			if len(cols) >= 5 && cols[3] == "LISTENING" && strings.HasSuffix(cols[1], suffix) {
				if pid, err := strconv.Atoi(cols[4]); err == nil && pid > 0 && pid != myPID {
					if _, ok := seen[pid]; !ok {
						seen[pid] = struct{}{}
						pids = append(pids, pid)
					}
				}
			}
		}
	} else {
		out, err := exec.Command("lsof", "-ti", fmt.Sprintf("tcp:%d", port), "-sTCP:LISTEN").Output()
		if err != nil {
			return nil
		}
		for _, line := range strings.Split(string(out), "\n") {
			if pid, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && pid > 0 && pid != myPID {
				if _, ok := seen[pid]; !ok {
					seen[pid] = struct{}{}
					pids = append(pids, pid)
				}
			}
		}
	}
	return pids
}

func autoKillPorts(ports []int) int {
	killed := 0
	if runtime.GOOS == "windows" {
		for _, exe := range mailRelays {
			if exec.Command("taskkill", "/IM", exe, "/F").Run() == nil {
				fmt.Printf("  Auto-kill: stopped %s\n", exe)
				killed++
			}
		}
	}
	seenPort := map[int]struct{}{}
	for _, port := range ports {
		if _, ok := seenPort[port]; ok {
			continue
		}
		seenPort[port] = struct{}{}
		for _, pid := range getPortPIDs(port) {
			var err error
			if runtime.GOOS == "windows" {
				err = exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/F").Run()
			} else {
				if proc, perr := os.FindProcess(pid); perr == nil {
					err = proc.Kill()
				}
			}
			if err == nil {
				fmt.Printf("  Auto-kill: stopped mail relay on port %d (PID %d)\n", port, pid)
				killed++
			}
		}
	}
	return killed
}

func openBrowser(rawURL string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", rawURL)
	case "darwin":
		cmd = exec.Command("open", rawURL)
	default:
		cmd = exec.Command("xdg-open", rawURL)
	}
	_ = cmd.Start()
}

func handleAutostart(o Options) {
	if runtime.GOOS != "windows" {
		fmt.Fprintln(os.Stderr, "  --autostart is only supported on Windows (Laragon).")
		os.Exit(1)
	}
	vbsPath := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "munumail-autostart.vbs")
	_ = os.Remove(vbsPath)

	if o.RemoveAutostart {
		fmt.Println("  Laragon auto-start removed.")
		setLaragonProcfileEntry(false)
		os.Exit(0)
	}
	if _, err := installToLaragon(); err != nil {
		fmt.Fprintf(os.Stderr, "  Auto-install warning: %v\n", err)
	}
	disableLaragonMailRelays()
	setLaragonProcfileEntry(true)
	fmt.Println("  Auto-start installed in Laragon Procfile")
	os.Exit(0)
}

func handleInstall(o Options) {
	if runtime.GOOS != "windows" {
		fmt.Fprintln(os.Stderr, "  --install is only supported on Windows.")
		os.Exit(1)
	}
	smtpHost := o.Host
	if smtpHost == "0.0.0.0" {
		smtpHost = "127.0.0.1"
	}
	installedAny := false

	if target, err := installToLaragon(); err == nil {
		disableLaragonMailRelays()
		setLaragonProcfileEntry(true)
		fmt.Printf("  Installation complete (Laragon): %s\n", target)
		installedAny = true
	} else {
		fmt.Fprintf(os.Stderr, "  Laragon: %v\n", err)
	}

	if detectXAMPPDir() != "" {
		autoConfigXAMPP(smtpHost, o.SMTPPort)
		installedAny = true
	}
	if detectDevBoxProDir() != "" {
		autoConfigDevBoxPro(smtpHost, o.SMTPPort)
		installedAny = true
	}

	if !installedAny {
		fmt.Fprintln(os.Stderr, "  No Laragon, XAMPP, or DevBox Pro installation detected.")
		os.Exit(1)
	}
	os.Exit(0)
}
