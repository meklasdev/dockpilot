package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.err != nil {
		errorTitle := lipgloss.NewStyle().
			Foreground(ColorRed).
			Bold(true).
			Render("DOCKER CONNECTION ERROR")

		errorDesc := lipgloss.NewStyle().
			Foreground(ColorWhite).
			Render(fmt.Sprintf("%v", m.err))
			
		helpText := lipgloss.NewStyle().
			Foreground(ColorGray).
			Italic(true).
			Render("Is Docker Desktop running? Retrying connection...")

		return AppStyle.Render(
			lipgloss.JoinVertical(lipgloss.Center,
				errorTitle,
				"",
				errorDesc,
				"",
				helpText,
				"",
				"Press q to quit",
			),
		)
	}

	if m.isLoading && len(m.containers) == 0 {
		return AppStyle.Render("Loading Docker Containers...")
	}
    
    var content string
    if m.currentView == ViewDetails {
        content = m.renderDetails()
    } else {
        content = m.renderList()
    }

	return AppStyle.Render(
        lipgloss.JoinVertical(lipgloss.Left,
            TitleStyle.Render("DOCKPILOT v0.1"),
            content,
            HelpStyle.Render("↑/↓: Navigate • Enter: Inspect • q: Quit"),
        ),
	)
}

func (m Model) renderList() string {
    if len(m.containers) == 0 {
        return "No containers found."
    }

    // Define column widths
    const (
        idWidth     = 14
        nameWidth   = 30
        statusWidth = 15
        imageWidth  = 25
    )

    // Header
    header := lipgloss.JoinHorizontal(lipgloss.Left,
        TableHeaderStyle.Width(idWidth).Render("ID"),
        TableHeaderStyle.Width(nameWidth).Render("NAME"),
        TableHeaderStyle.Width(statusWidth).Render("STATUS"),
        TableHeaderStyle.Width(imageWidth).Render("IMAGE"),
    )
    
    var rows []string
    rows = append(rows, header)

    // Render limits to fit screen height approximately (simple pagination)
    start, end := 0, len(m.containers)
    maxRows := m.height - 8 // Rough estimate of reserved space
    if maxRows > 0 && len(m.containers) > maxRows {
        // Center window around cursor
        if m.cursor < maxRows/2 {
            end = maxRows
        } else if m.cursor >= len(m.containers)-maxRows/2 {
            start = len(m.containers) - maxRows
        } else {
            start = m.cursor - maxRows/2
            end = m.cursor + maxRows/2
        }
    }
    
    // Ensure bounds
    if start < 0 { start = 0 }
    if end > len(m.containers) { end = len(m.containers) }

    for i := start; i < end; i++ {
        c := m.containers[i]
        
        // Determine Status Color
        statusStyle := StatusOtherStyle
        statusText := c.Status
        if strings.Contains(strings.ToLower(c.Status), "running") {
            statusStyle = StatusRunningStyle
        } else if strings.Contains(strings.ToLower(c.Status), "exited") {
            statusStyle = StatusStoppedStyle
        }
        
        // Render Columns
        idBlock := lipgloss.NewStyle().Width(idWidth).Render(c.ID)
        nameBlock := lipgloss.NewStyle().Width(nameWidth).Render(truncate(c.Name, nameWidth-2))
        statusBlock := statusStyle.Width(statusWidth).Render(truncate(statusText, statusWidth-2))
        imageBlock := lipgloss.NewStyle().Width(imageWidth).Render(truncate(c.Image, imageWidth-2))
        
        line := lipgloss.JoinHorizontal(lipgloss.Left, idBlock, nameBlock, statusBlock, imageBlock)
        
        // Apply Selection Style to the whole line
        if i == m.cursor {
            rows = append(rows, SelectedListItemStyle.Render(line))
        } else {
            rows = append(rows, ListItemStyle.Render(line))
        }
    }
    
    return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func (m Model) renderDetails() string {
    if m.cursor >= len(m.containers) {
        return "No selection"
    }
    c := m.containers[m.cursor]
    
    label := func(s string) string {
        return lipgloss.NewStyle().Bold(true).Foreground(ColorCyan).Render(s)
    }
    
    return lipgloss.NewStyle().Padding(1, 2).Render(
        lipgloss.JoinVertical(lipgloss.Left,
            lipgloss.NewStyle().Foreground(ColorNeonGreen).Bold(true).Render("CONTAINER DETAILS"),
            "",
            fmt.Sprintf("%s %s", label("Name: "), c.Name),
            fmt.Sprintf("%s %s", label("ID:   "), c.ID),
            fmt.Sprintf("%s %s", label("Image:"), c.Image),
            fmt.Sprintf("%s %s", label("Status:"), c.Status),
            fmt.Sprintf("%s %s", label("State:"), c.State),
            fmt.Sprintf("%s %s", label("Ports:"), c.Ports),
            "",
            lipgloss.NewStyle().Foreground(ColorGray).Render("Press ESC to return"),
        ),
    )
}

func truncate(s string, maxLen int) string {
    if len(s) > maxLen && maxLen > 3 {
        return s[:maxLen-3] + "..."
    }
    return s
}
