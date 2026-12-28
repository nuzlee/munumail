package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const releaseBaseURL = "https://github.com/nuzlee/munumail/releases/latest/download"

func releaseAssetName() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if runtime.GOARCH == "amd64" {
			return "munumail-windows-amd64.exe", nil
		}
	case "linux":
		if runtime.GOARCH == "amd64" {
			return "munumail-linux-amd64", nil
		}
	case "darwin":
		if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
			return fmt.Sprintf("munumail-darwin-%s", runtime.GOARCH), nil
		}
	}
	return "", fmt.Errorf("unsupported platform: %s/%s", runtime.GOOS, runtime.GOARCH)
}

func cleanupOldBinary() {
	if exe, err := os.Executable(); err == nil {
		_ = os.Remove(exe + ".old")
	}
}

func handleUpdate() {
	asset, err := releaseAssetName()
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Update error: %v\n", err)
		os.Exit(1)
	}

	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Update error: %v\n", err)
		os.Exit(1)
	}
	if real, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = real
	}

	downloadURL := releaseBaseURL + "/" + asset
	fmt.Printf("  Downloading latest %s...\n", asset)

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(downloadURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Download failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "  Download failed: HTTP %d (%s)\n", resp.StatusCode, downloadURL)
		os.Exit(1)
	}

	tmpPath := exePath + ".new"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  Failed to write update file: %v\n", err)
		os.Exit(1)
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		fmt.Fprintf(os.Stderr, "  Failed to save update: %v\n", err)
		os.Exit(1)
	}
	_ = f.Close()

	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(os.Stderr, "  Failed to replace binary (close running munumail first): %v\n", err)
		os.Exit(1)
	}
	if err := os.Rename(tmpPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		fmt.Fprintf(os.Stderr, "  Failed to finalize update: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("  Updated successfully: %s\n", exePath)
	cmd := exec.Command(exePath, "--no-config")
	if err := cmd.Start(); err == nil {
		fmt.Println("  Started updated munumail.")
	}
	os.Exit(0)
}
