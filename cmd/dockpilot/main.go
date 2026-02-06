package main

import (
    "flag"
    "fmt"
    "os"
    "dockpilot/internal/docker"
    "dockpilot/internal/tui"
    
    tea "github.com/charmbracelet/bubbletea"
)

func main() {
    // Parse flags
    demoMode := flag.Bool("demo", false, "Run in demo mode with mock data")
    flag.Parse()

    var client docker.DockerClient
    var err error

    if *demoMode {
        fmt.Println("Starting in DEMO MODE...")
        client = docker.NewMockClient()
    } else {
        client, err = docker.NewClient()
    }
    
    // Enable alternate screen buffer for full-screen TUI
    // We pass both client and error. If client is nil due to error, 
    // the model will handle displaying the error.
    p := tea.NewProgram(tui.NewModel(client, err), tea.WithAltScreen())
    
    if _, err := p.Run(); err != nil {
        fmt.Printf("Error starting DockPilot: %v\n", err)
        os.Exit(1)
    }
}
