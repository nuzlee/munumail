package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var uiLang = "en"

func isMS() bool {
	return uiLang == "ms"
}

func promptLanguage() {
	fmt.Println("\n  Select language / Pilih bahasa:")
	fmt.Println("    [1] English")
	fmt.Println("    [2] Bahasa Melayu")
	fmt.Print("\n  Choice / Pilihan [1]: ")
	reader := bufio.NewReader(os.Stdin)
	ans, _ := reader.ReadString('\n')
	ans = strings.TrimSpace(strings.ToLower(ans))
	if ans == "2" || ans == "ms" || ans == "my" || ans == "bm" || ans == "malay" || ans == "melayu" {
		uiLang = "ms"
	} else {
		uiLang = "en"
	}
}

func ensureHostsEntry(hostname string) bool {
	hp := hostsFilePath()
	raw, err := os.ReadFile(hp)
	if err != nil {
		fmt.Printf("  Hosts: tidak dapat membaca %s (%v)\n", hp, err)
		return false
	}
	content := string(raw)
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		for _, f := range fields[1:] {
			if strings.EqualFold(f, hostname) {
				fmt.Printf("  Hosts: 127.0.0.1 %s sudah wujud dalam %s\n", hostname, hp)
				return true
			}
		}
	}
	entry := fmt.Sprintf("\r\n127.0.0.1 %s\r\n", hostname)
	if runtime.GOOS != "windows" {
		entry = fmt.Sprintf("\n127.0.0.1 %s\n", hostname)
	}
	f, err := os.OpenFile(hp, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("  Hosts: gagal tambah 127.0.0.1 %s ke %s (jalankan sebagai Administrator/sudo): %v\n", hostname, hp, err)
		return false
	}
	defer f.Close()
	if _, err := f.WriteString(entry); err != nil {
		fmt.Printf("  Hosts: gagal tulis ke %s: %v\n", hp, err)
		return false
	}
	fmt.Printf("  Hosts: ditambah 127.0.0.1 %s ke %s\n", hostname, hp)
	return true
}

func removeHostsEntry(hostname string) {
	hp := hostsFilePath()
	raw, err := os.ReadFile(hp)
	if err != nil {
		fmt.Printf("  Hosts: tidak dapat membaca %s (%v)\n", hp, err)
		return
	}
	newline := "\n"
	if strings.Contains(string(raw), "\r\n") {
		newline = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	var kept []string
	removed := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			fields := strings.Fields(trimmed)
			isMatch := false
			for _, f := range fields[1:] {
				if strings.EqualFold(f, hostname) {
					isMatch = true
					break
				}
			}
			if isMatch {
				removed = true
				continue
			}
		}
		kept = append(kept, line)
	}
	if !removed {
		fmt.Printf("  Hosts: tiada entri %s dalam %s\n", hostname, hp)
		return
	}
	if err := os.WriteFile(hp, []byte(strings.Join(kept, newline)), 0644); err != nil {
		fmt.Printf("  Hosts: gagal buang %s dari %s (jalankan sebagai Administrator/sudo): %v\n", hostname, hp, err)
		return
	}
	fmt.Printf("  Hosts: dibuang entri %s dari %s\n", hostname, hp)
}

func promptRestoreWWWProjects() {
	root := detectLaragonDir()
	if root == "" {
		return
	}
	wwwDir := filepath.Join(root, "www")
	entries, err := os.ReadDir(wwwDir)
	if err != nil {
		return
	}
	var projects []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(wwwDir, e.Name(), ".env")); err == nil {
			projects = append(projects, e.Name())
		}
	}
	if len(projects) == 0 {
		return
	}
	if isMS() {
		fmt.Printf("\n  Projek dengan .env ditemui dalam %s:\n", wwwDir)
		for i, p := range projects {
			fmt.Printf("    [%d] %s\n", i+1, p)
		}
		fmt.Println("\n  Kembalikan MAIL_HOST & MAIL_PORT ke mail relay lain (contoh: mailpit:1025)?")
		fmt.Println("    [a]     Semua projek")
		fmt.Println("    [1,3]   Pilih projek mengikut nombor")
		fmt.Println("    [Enter] Langkau")
		fmt.Print("\n  Pilihan anda: ")
	} else {
		fmt.Printf("\n  Projects with .env found in %s:\n", wwwDir)
		for i, p := range projects {
			fmt.Printf("    [%d] %s\n", i+1, p)
		}
		fmt.Println("\n  Restore MAIL_HOST & MAIL_PORT to another mail relay (e.g. mailpit:1025)?")
		fmt.Println("    [a]     All projects")
		fmt.Println("    [1,3]   Select projects by number")
		fmt.Println("    [Enter] Skip")
		fmt.Print("\n  Your choice: ")
	}
	reader := bufio.NewReader(os.Stdin)
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(strings.ToLower(choice))
	if choice == "" || choice == "n" || choice == "no" {
		return
	}
	var selected []string
	if choice == "a" || choice == "all" || choice == "y" || choice == "yes" {
		selected = projects
	} else {
		seen := map[int]bool{}
		for _, part := range strings.Split(choice, ",") {
			idx, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || idx < 1 || idx > len(projects) || seen[idx] {
				continue
			}
			seen[idx] = true
			selected = append(selected, projects[idx-1])
		}
	}
	if len(selected) == 0 {
		return
	}
	if isMS() {
		fmt.Print("  MAIL_HOST baharu [mailpit]: ")
	} else {
		fmt.Print("  New MAIL_HOST [mailpit]: ")
	}
	host, _ := reader.ReadString('\n')
	host = strings.TrimSpace(host)
	if host == "" {
		host = "mailpit"
	}
	if isMS() {
		fmt.Print("  MAIL_PORT baharu [1025]: ")
	} else {
		fmt.Print("  New MAIL_PORT [1025]: ")
	}
	portStr, _ := reader.ReadString('\n')
	portStr = strings.TrimSpace(portStr)
	port := 1025
	if portStr != "" {
		if n, err := strconv.Atoi(portStr); err == nil && n > 0 {
			port = n
		}
	}
	for _, p := range selected {
		envPath := filepath.Join(wwwDir, p, ".env")
		if err := updateEnvMail(envPath, host, port); err != nil {
			fmt.Printf("  Error updating %s: %v\n", envPath, err)
		} else {
			fmt.Printf("  Restored: %s (MAIL_HOST=%s, MAIL_PORT=%d)\n", p, host, port)
		}
	}
}

func handleUninstall(o Options) {
	promptLanguage()
	fmt.Println("Uninstalling MunuMail...")
	removeHostsEntry("munumail")
	promptRestoreWWWProjects()
	if root := detectLaragonDir(); root != "" {
		targetDir := filepath.Join(root, "bin", "munumail")
		if exePath, err := os.Executable(); err == nil {
			exeDir := filepath.Dir(exePath)
			if !strings.EqualFold(filepath.Clean(exeDir), filepath.Clean(targetDir)) {
				if err := os.RemoveAll(targetDir); err == nil {
					fmt.Printf("  Uninstall: dipadam %s\n", targetDir)
				}
			} else if runtime.GOOS == "windows" {
				// Schedule folder deletion right after this executable exits
				cmd := exec.Command("cmd", "/c", fmt.Sprintf(`ping -n 2 127.0.0.1 >nul & rmdir /s /q "%s"`, targetDir))
				if err := cmd.Start(); err == nil {
					fmt.Printf("  Uninstall: dijadualkan pemadaman %s selepas keluar\n", targetDir)
				} else {
					fmt.Printf("  Uninstall: sila padam folder %s secara manual selepas keluar.\n", targetDir)
				}
			} else {
				fmt.Printf("  Uninstall: sila padam folder %s secara manual selepas keluar.\n", targetDir)
			}
		}
	}
	removeLaragonMunuMailProcfile()
	relaysOpt := o
	relaysOpt.ListRelays = false
	relaysOpt.DisableRelays = false
	relaysOpt.EnableRelays = true
	handleRelays(relaysOpt)
	fmt.Println("Uninstall selesai.")
	os.Exit(0)
}

func removeLaragonMunuMailProcfile() {
	root := detectLaragonDir()
	if root == "" {
		return
	}
	procfile := filepath.Join(root, "usr", "Procfile")
	raw, err := os.ReadFile(procfile)
	if err != nil {
		return
	}
	newline := "\n"
	if strings.Contains(string(raw), "\r\n") {
		newline = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	var kept []string
	removed := false
	for _, line := range lines {
		t := strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(t, "munumail") && strings.Contains(t, ":") {
			removed = true
			continue
		}
		kept = append(kept, line)
	}
	if removed {
		if err := os.WriteFile(procfile, []byte(strings.Join(kept, newline)), 0644); err == nil {
			fmt.Printf("  Auto-config: removed Munumail from Laragon Procfile (%s)\n", procfile)
		}
	}
}

func updateEnvMail(envPath, smtpHost string, smtpPort int) error {
	raw, err := os.ReadFile(envPath)
	if err != nil {
		return err
	}
	newline := "\n"
	if strings.Contains(string(raw), "\r\n") {
		newline = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	want := map[string]string{
		"MAIL_MAILER": "smtp",
		"MAIL_HOST":   smtpHost,
		"MAIL_PORT":   strconv.Itoa(smtpPort),
	}
	found := map[string]bool{}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		k, _, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if val, exists := want[k]; exists {
			lines[i] = fmt.Sprintf("%s=%s", k, val)
			found[k] = true
		}
	}
	for _, k := range []string{"MAIL_MAILER", "MAIL_HOST", "MAIL_PORT"} {
		if !found[k] {
			lines = append(lines, fmt.Sprintf("%s=%s", k, want[k]))
		}
	}
	return os.WriteFile(envPath, []byte(strings.Join(lines, newline)), 0644)
}

func promptAndConfigWWWProjects(smtpHost string, smtpPort int) {
	root := detectLaragonDir()
	if root == "" {
		return
	}
	wwwDir := filepath.Join(root, "www")
	entries, err := os.ReadDir(wwwDir)
	if err != nil {
		return
	}
	var projects []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		envPath := filepath.Join(wwwDir, e.Name(), ".env")
		if _, err := os.Stat(envPath); err == nil {
			projects = append(projects, e.Name())
		}
	}
	if len(projects) == 0 {
		return
	}

	if isMS() {
		fmt.Printf("\n  Projek dengan .env ditemui dalam %s:\n", wwwDir)
		for i, p := range projects {
			fmt.Printf("    [%d] %s\n", i+1, p)
		}
		fmt.Printf("\n  Auto-config MAIL_HOST=%s & MAIL_PORT=%d pada .env projek:\n", smtpHost, smtpPort)
		fmt.Println("    [a]     Semua projek")
		fmt.Println("    [1,3]   Pilih projek mengikut nombor")
		fmt.Println("    [Enter] Langkau")
		fmt.Print("\n  Pilihan anda: ")
	} else {
		fmt.Printf("\n  Projects with .env found in %s:\n", wwwDir)
		for i, p := range projects {
			fmt.Printf("    [%d] %s\n", i+1, p)
		}
		fmt.Printf("\n  Auto-config MAIL_HOST=%s & MAIL_PORT=%d in project .env:\n", smtpHost, smtpPort)
		fmt.Println("    [a]     All projects")
		fmt.Println("    [1,3]   Select projects by number")
		fmt.Println("    [Enter] Skip")
		fmt.Print("\n  Your choice: ")
	}
	reader := bufio.NewReader(os.Stdin)
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(strings.ToLower(choice))
	if choice == "" || choice == "n" || choice == "no" {
		fmt.Println("  Dilangkau.")
		return
	}

	var selected []string
	if choice == "a" || choice == "all" || choice == "y" || choice == "yes" {
		selected = projects
	} else {
		seen := map[int]bool{}
		for _, part := range strings.Split(choice, ",") {
			idx, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || idx < 1 || idx > len(projects) || seen[idx] {
				continue
			}
			seen[idx] = true
			selected = append(selected, projects[idx-1])
		}
	}
	if len(selected) == 0 {
		fmt.Println("  Tiada projek dipilih.")
		return
	}
	for _, p := range selected {
		envPath := filepath.Join(wwwDir, p, ".env")
		if err := updateEnvMail(envPath, smtpHost, smtpPort); err != nil {
			fmt.Printf("  Gagal kemas kini %s: %v\n", envPath, err)
		} else {
			fmt.Printf("  Auto-config: %s (.env dikemas kini)\n", p)
		}
	}
}

func promptAndInstallEmailLayout() {
	root := detectLaragonDir()
	if root == "" {
		return
	}
	wwwDir := filepath.Join(root, "www")
	entries, err := os.ReadDir(wwwDir)
	if err != nil {
		return
	}
	var projects []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		projects = append(projects, e.Name())
	}
	if len(projects) == 0 {
		return
	}

	reader := bufio.NewReader(os.Stdin)
	if isMS() {
		fmt.Println("\n  Pasang templat layout e-mel moden MunuMail?")
		fmt.Println("    [y]     Ya, pilih projek")
		fmt.Println("    [Enter] Tidak, langkau")
		fmt.Print("\n  Pilihan anda: ")
	} else {
		fmt.Println("\n  Install MunuMail modern email layout template?")
		fmt.Println("    [y]     Yes, select project(s)")
		fmt.Println("    [Enter] No, skip")
		fmt.Print("\n  Your choice: ")
	}
	ans, _ := reader.ReadString('\n')
	ans = strings.TrimSpace(strings.ToLower(ans))
	if ans != "y" && ans != "yes" && ans != "ya" {
		return
	}

	if isMS() {
		fmt.Printf("\n  Projek ditemui dalam %s:\n", wwwDir)
		for i, p := range projects {
			fmt.Printf("    [%d] %s\n", i+1, p)
		}
		fmt.Println("\n  Pilih projek untuk pasang layout e-mel:")
		fmt.Println("    [a]     Semua projek")
		fmt.Println("    [1,3]   Pilih projek mengikut nombor")
		fmt.Println("    [Enter] Langkau")
		fmt.Print("\n  Pilihan anda: ")
	} else {
		fmt.Printf("\n  Projects found in %s:\n", wwwDir)
		for i, p := range projects {
			fmt.Printf("    [%d] %s\n", i+1, p)
		}
		fmt.Println("\n  Select project(s) to install email layout:")
		fmt.Println("    [a]     All projects")
		fmt.Println("    [1,3]   Select projects by number")
		fmt.Println("    [Enter] Skip")
		fmt.Print("\n  Your choice: ")
	}
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(strings.ToLower(choice))
	if choice == "" || choice == "n" || choice == "no" {
		return
	}
	var selected []string
	if choice == "a" || choice == "all" || choice == "y" || choice == "yes" {
		selected = projects
	} else {
		seen := map[int]bool{}
		for _, part := range strings.Split(choice, ",") {
			idx, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || idx < 1 || idx > len(projects) || seen[idx] {
				continue
			}
			seen[idx] = true
			selected = append(selected, projects[idx-1])
		}
	}
	for _, p := range selected {
		projDir := filepath.Join(wwwDir, p)
		_, err := os.Stat(filepath.Join(projDir, "artisan"))
		isBlade := err == nil
		var dst string
		if isBlade {
			dst = filepath.Join(projDir, "resources", "views", "emails", "layout.blade.php")
		} else {
			dst = filepath.Join(projDir, "emails", "layout.html")
		}
		if _, err := os.Stat(dst); err == nil {
			fmt.Printf("  Email layout: %s already exists (skipped)\n", dst)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			fmt.Printf("  Email layout error (%s): %v\n", p, err)
			continue
		}
		if err := os.WriteFile(dst, []byte(renderEmailLayout(isBlade)), 0644); err != nil {
			fmt.Printf("  Email layout error (%s): %v\n", p, err)
			continue
		}
		fmt.Printf("  Email layout installed: %s\n", dst)
	}
}
