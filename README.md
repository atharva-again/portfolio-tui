# portfolio-cli

Interactive terminal portfolio. Run it in your terminal.

## Install

### Binary (all platforms)

Download from [GitHub Releases](https://github.com/atharva-again/portfolio-cli/releases/latest)

```bash
# Linux/macOS
tar -xzf portfolio-cli-*-linux-amd64.tar.gz
./portfolio

# Windows
unzip portfolio-cli-*-windows-amd64.zip
portfolio.exe
```

### Go install

```bash
go install github.com/atharva-again/portfolio-cli@latest
```

## Develop

### Option 1 — go dev (live-reload, recommended)

Requires [inotify-tools](https://github.com/inotify-tools/inotify-tools/wiki) (Debian/Ubuntu: `sudo apt install inotify-tools`).

```bash
chmod +x go-dev && ./go-dev
```

Any `.go` or `.json` edit triggers a rebuild and relaunch.

### Option 2 — air (standard Go live-reload)

```bash
go install github.com/air-verse/air@latest
air
```

### Option 3 — manual

```bash
go mod tidy
go run ./cmd/portfolio
```

### Build

```bash
./build.sh
```

## Controls

| Key       | Action       |
|-----------|--------------|
| `↑` `↓`   | Navigate     |
| `←` `→`   | Back/Forward |
| `enter`   | Select       |
| `q`       | Quit         |

## Customize Content

Edit `internal/data/portfolio.json` to update projects, skills, bio, and social links. No Go knowledge required — just edit the JSON.

## Logging

Run with `-v` or `--verbose` for debug-level logging:

```bash
./portfolio -v
```
