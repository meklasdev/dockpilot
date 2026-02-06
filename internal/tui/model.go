package tui

import (
	"dockpilot/internal/docker"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// View State
const (
	ViewList = iota
	ViewDetails
)

// Model definition
type Model struct {
	dockerClient docker.DockerClient
	containers   []docker.ContainerInfo
	cursor       int
	err          error
	isLoading    bool
	width        int
	height       int
	currentView  int
}

// Msg types
type tickMsg time.Time

type containersMsg []docker.ContainerInfo

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

// NewModel initializes the model
func NewModel(client docker.DockerClient, err error) Model {
	m := Model{
		dockerClient: client,
		err:          err,
		isLoading:    true,
		currentView:  ViewList,
	}
	// Initial fetch
	return m
}

// Init is the first function that runs
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		fetchContainers(m.dockerClient),
		waitForTick(),
	)
}

// Commands
func waitForTick() tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func fetchContainers(client docker.DockerClient) tea.Cmd {
	return func() tea.Msg {
		if client == nil {
			return nil
		}
		c, err := client.ListContainers()
		if err != nil {
			return errMsg{err}
		}
		return containersMsg(c)
	}
}
