<div align="center">

# 🐳 DockPilot

<img src="https://readme-typing-svg.demolab.com?font=Fira+Code&size=22&pause=1000&color=7AA2F7&center=true&vCenter=true&width=600&lines=Docker+Container+Manager;Cyberpunk+TUI+in+Go;Real-time+Monitoring;Built+with+Bubble+Tea+%F0%9F%AB%A7" alt="Typing SVG" />

**A modern, high-performance Docker Container Manager with a cyberpunk aesthetic**

[![License](https://img.shields.io/badge/license-MIT-7AA2F7?style=for-the-badge&labelColor=1a1b26)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8?style=for-the-badge&logo=go&labelColor=1a1b26)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-Required-2496ED?style=for-the-badge&logo=docker&labelColor=1a1b26)](https://www.docker.com/)

</div>

---

## ✨ Features

<table>
<tr>
<td width="50%">

### 🟢 **Real-time Monitoring**
Live updates of container status, resource usage, and health checks.

### 💅 **Cyberpunk Aesthetic**
Neon borders, vibrant colors, and a futuristic terminal experience.

</td>
<td width="50%">

### ⌨️ **Keyboard Driven**
Navigate, inspect, and manage containers without touching your mouse.

### ⚡ **Lightning Fast**
Written in Go. Instant startup, minimal resource usage.

</td>
</tr>
</table>

---

## 🚀 Quick Start

```bash
# Clone the repo
git clone https://github.com/meklasdev/dockpilot.git
cd dockpilot

# Install dependencies
go mod tidy

# Run the app
go run cmd/dockpilot/main.go
```

**Or build a binary:**

```bash
go build -o dockpilot ./cmd/dockpilot
./dockpilot
```

---

## 🎮 Keyboard Controls

<div align="center">

| Key | Action |
|-----|--------|
| `↑` / `↓` | Navigate container list |
| `Enter` | Inspect container details |
| `Esc` | Back to list view |
| `q` | Quit application |

</div>

---

## 🛠 Tech Stack

Built with the best Go libraries:

- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** - TUI framework
- **[Lipgloss](https://github.com/charmbracelet/lipgloss)** - Terminal styling
- **[Docker SDK](https://github.com/docker/docker/client)** - Docker API client

---

## 📋 Prerequisites

- **Go 1.21+**
- **Docker Engine** running locally

---

## 🐛 Troubleshooting

**Error: "failed to create docker client"**
- Ensure Docker Desktop or Docker Daemon is running
- Check Docker socket permissions

**Build errors with `reference.SplitHostname`**
- Pin `github.com/distribution/reference` to `v0.5.0` in `go.mod`

---

## 🤝 Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

1. Fork the repo
2. Create your feature branch (`git checkout -b feature/amazing`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push and open a PR

---

## 📜 License

MIT © [meklasdev](https://github.com/meklasdev)

---

<div align="center">

**[⭐ Star this repo](https://github.com/meklasdev/dockpilot)** if you find it useful!

Made by **[meklasdev](https://github.com/meklasdev)** with Go ⚡

</div>
