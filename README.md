# RemoteShell

RemoteShell adalah web-based terminal untuk server Linux headless. Dibuat khusus untuk pemula yang tidak terbiasa dengan SSH.

## Fitur v0.01
- Terminal web dengan xterm.js
- Fullscreen mode
- Stop terminal dengan konfirmasi
- Single user authentication
- Settings panel untuk ganti password, hapus user, toggle fitur opsional
- Cloudflare Tunnel token (restart service)

## Instalasi
```bash
curl -fsSL https://raw.githubusercontent.com/remoteshell/remoteshell/main/install.sh | bash