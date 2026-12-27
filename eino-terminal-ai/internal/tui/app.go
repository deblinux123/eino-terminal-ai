package tui

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/deblinux123/eino-terminal-ai/internal/ollama"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type screen int

const (
	connectionScreen screen = iota
	modelScreen
	readyScreen
)

type connectedMsg struct {
	models []ollama.Model
	err    error
}

type App struct {
	screen   screen
	input    textinput.Model
	client   *ollama.Client
	models   []ollama.Model
	cursor   int
	selected string
	loading  bool
	err      error
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))
)

func New() App {
	input := textinput.New()
	input.Placeholder = "http://127.0.0.1:11434"
	input.SetValue("http://127.0.0.1:11434")
	input.SetWidth(50)
	input.Focus()

	return App{
		screen: connectionScreen,
		input:  input,
	}
}

func (a App) Init() tea.Cmd {
	return textinput.Blink
}

func (a App) connect() tea.Cmd {
	baseURL := strings.TrimSpace(a.input.Value())

	return func() tea.Msg {
		parsed, err := url.ParseRequestURI(baseURL)
		if err != nil || parsed.Host == "" ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") {
			return connectedMsg{
				err: fmt.Errorf("enter a valid HTTP or HTTPS URL"),
			}
		}

		client := ollama.Newclient(baseURL)

		if err := client.CheckConnection(); err != nil {
			return connectedMsg{err: err}
		}

		models, err := client.ListModels()
		if err != nil {
			return connectedMsg{err: err}
		}

		if len(models) == 0 {
			return connectedMsg{
				err: fmt.Errorf("no models found on Ollama server"),
			}
		}

		return connectedMsg{models: models}
	}
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case connectedMsg:
		a.loading = false
		a.err = msg.err

		if msg.err == nil {
			a.models = msg.models
			a.client = ollama.Newclient(a.input.Value())
			a.cursor = 0
			a.screen = modelScreen
		}

		return a, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		}

		if a.loading {
			return a, nil
		}

		switch a.screen {
		case connectionScreen:
			return a.updateConnection(msg)

		case modelScreen:
			return a.updateModels(msg)

		case readyScreen:
			switch msg.String() {
			case "esc":
				a.screen = modelScreen
			case "enter":
				a.screen = modelScreen
			}
		}
	}

	var cmd tea.Cmd

	if a.screen == connectionScreen {
		a.input, cmd = a.input.Update(msg)
	}

	return a, cmd
}

func (a App) updateConnection(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if strings.TrimSpace(a.input.Value()) == "" {
			a.err = fmt.Errorf("server URL cannot be empty")
			return a, nil
		}

		a.loading = true
		a.err = nil
		return a, a.connect()
	}

	var cmd tea.Cmd
	a.input, cmd = a.input.Update(msg)
	return a, cmd
}

func (a App) updateModels(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if a.cursor > 0 {
			a.cursor--
		}

	case "down", "j":
		if a.cursor < len(a.models)-1 {
			a.cursor++
		}

	case "enter":
		if len(a.models) > 0 {
			a.selected = a.models[a.cursor].Name
			a.screen = readyScreen
		}

	case "esc":
		a.screen = connectionScreen
		a.input.Focus()
	}

	return a, nil
}

func (a App) View() tea.View {
	var content string

	switch a.screen {
	case connectionScreen:
		content = a.connectionView()
	case modelScreen:
		content = a.modelView()
	case readyScreen:
		content = a.readyView()
	}

	view := tea.NewView(content)
	view.AltScreen = true

	return view
}

func (a App) connectionView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Eino Terminal AI"))
	b.WriteString("\nConnect to your Ollama server\n\n")

	b.WriteString("Ollama Server URL:\n")
	b.WriteString(a.input.View())
	b.WriteString("\n\n")

	if a.loading {
		b.WriteString("Checking connection and loading models...\n")
	}

	if a.err != nil {
		b.WriteString(errorStyle.Render("Error: " + a.err.Error()))
		b.WriteString("\n\n")
	}

	b.WriteString(mutedStyle.Render("Enter: Connect • Ctrl+C: Quit"))

	return b.String()
}

func (a App) modelView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Select an Ollama Model"))
	b.WriteString("\nAvailable models:\n\n")

	for i, model := range a.models {
		cursor := "  "
		name := model.Name

		if i == a.cursor {
			cursor = "> "
			name = selectedStyle.Render(name)
		}

		fmt.Fprintf(&b, "%s%s", cursor, name)

		if model.Details.ParameterSize != "" {
			fmt.Fprintf(&b, " (%s)", model.Details.ParameterSize)
		}

		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("↑/↓: Navigate • Enter: Select • Esc: Back"))

	return b.String()
}

func (a App) readyView() string {
	return titleStyle.Render("Eino Terminal AI") +
		"\n\nOllama connected successfully!\n\n" +
		"Server: " + a.input.Value() + "\n" +
		"Selected model: " + selectedStyle.Render(a.selected) +
		"\n\n" +
		mutedStyle.Render("Model selection complete. Chat interface comes next.") +
		"\n\n" +
		mutedStyle.Render("Esc: Back to models • Ctrl+C: Quit")
}
