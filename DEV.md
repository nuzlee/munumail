# MunuMail — Developer Notes

## Build & Restart Locally

After modifying Go source files or `public/index.html` (embedded into the binary):

```powershell
go build -o munumail.exe .
```

Then stop the running `munumail.exe` process and start the newly built binary (or copy it to `<laragon>\bin\munumail\munumail.exe`). Hard-refresh the browser with `Ctrl+F5`.

## Update GitHub Release (`latest` tag)

```powershell
git tag -f latest
git push origin latest --force
```
