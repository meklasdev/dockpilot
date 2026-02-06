package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		
		case "up", "k":
			if m.currentView == ViewList && m.cursor > 0 {
				m.cursor--
			}
		
		case "down", "j":
			if m.currentView == ViewList && m.cursor < len(m.containers)-1 {
				m.cursor++
			}
            
        case "enter":
            if m.currentView == ViewList && len(m.containers) > 0 {
                m.currentView = ViewDetails
            } else if m.currentView == ViewDetails {
                m.currentView = ViewList
            }
            
        case "esc":
            if m.currentView == ViewDetails {
                m.currentView = ViewList
            }
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
	    if m.err != nil {
	        // If there's an error (e.g. docker not running), we might want to retry init or just quit?
            // For now, let's keep ticking to see if it fixes itself? 
            // Actually, if client init failed, tick fetches will panic if m.dockerClient is nil.
            if m.dockerClient == nil {
               return m, waitForTick() // Just wait, maybe add retry logic later
            }
	    }
	    // Fetch new data
	    return m, tea.Batch(
	        fetchContainers(m.dockerClient),
	        waitForTick(),
	    )
	    
	case containersMsg:
	    m.err = nil
	    m.containers = msg
	    m.isLoading = false
	    
	    // Maintain cursor validity
	    if m.cursor >= len(m.containers) {
	        m.cursor = max(0, len(m.containers)-1)
	    }
	    
	case errMsg:
	    m.err = msg.err
        m.isLoading = false
	}

	return m, nil
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}
