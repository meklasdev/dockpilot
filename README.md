# DockPilot

A modern, high-performance Docker Container Manager TUI (Terminal User Interface) built with Go.

![DockPilot](https://dummyimage.com/600x400/000/0f0&text=DockPilot+TUI)

## Tech Stack
- **Language:** Go
- **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Styling:** [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Docker SDK:** [Docker Client](https://github.com/docker/docker/client)

## Prerequisites
- Go 1.21+
- Docker Engine running locally

## Installation

1. Clone the repository (if not already).
2. Install dependencies:
   ```bash
   go mod tidy
   ```
   *Note: If you encounter `undefined: reference.SplitHostname` errors, ensure `github.com/distribution/reference` is pinned to `v0.5.0`.*

## Running the App

Run directly with Go:
```bash
go run cmd/dockpilot/main.go
```

Or build and run:
```bash
go build -o dockpilot.exe ./cmd/dockpilot
.\dockpilot.exe
```

## Features
- 🟢 **Real-time Monitoring**: Live updates of container status.
- 💅 **Cyberpunk Aesthetic**: Styled with neon borders and colors.
- ⌨️ **Keyboard Navigation**:
  - `↑` / `↓` : Navigate list
  - `Enter` : Inspect container details
  - `Esc` : Back to list
  - `q` : Quit

## Troubleshooting
- **Error: "failed to create docker client"**: Ensure Docker Desktop or the Docker Daemon is running.
