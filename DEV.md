# MunuMail — Developer Notes

## Build & Restart Locally

After modifying Go source files or `public/index.html` (embedded into the binary):

```powershell
Stop-Process -Name 'munumail' -Force -ErrorAction SilentlyContinue; go build -o munumail.exe . ; if ($?) { Start-Process '.\munumail.exe' }
```

Hard-refresh the browser with `Ctrl+F5`. If using the Laragon install, copy the newly built binary to `<laragon>\bin\munumail\munumail.exe`.

## Update GitHub Release (`latest` tag)

```powershell
git tag -f latest
git push origin latest --force
```
