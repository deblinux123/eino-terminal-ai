package tui

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/deblinux123/eino-terminal-ai/configs"
	"github.com/deblinux123/eino-terminal-ai/internal/chat"
	"github.com/deblinux123/eino-terminal-ai/internal/llm"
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
	chatScreen
)

type chatReadyMsg struct {
	service *chat.Service
	err     error
}

type chatResponseMsg struct {
	response string
	err      error
}

type connectedMsg struct {
	models []ollama.Model
	err    error
}

type chatMessage struct {
	Role    string
	Content string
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

	chatInput    textinput.Model
	chatService  *chat.Service
	chatMessages []chatMessage
	thinking     bool

	width  int
	height int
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

	chatInput := textinput.New()
	chatInput.Placeholder = "Type your message..."
	chatInput.SetWidth(70)

	return App{
		screen:    connectionScreen,
		input:     input,
		chatInput: chatInput,
		width:     100,
		height:    30,
	}
}

func (a App) Init() tea.Cmd {
	return textinput.Blink
}

func (a App) initializeChat() tea.Cmd {
	baseURL := strings.TrimSpace(a.input.Value())
	modelName := a.selected

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Minute,
		)
		defer cancel()

		cfg := configs.DefaultConfig()
		cfg.BaseURL = baseURL
		cfg.Model = modelName

		chatModel, err := llm.NewOllama(ctx, cfg)
		if err != nil {
			return chatReadyMsg{err: err}
		}

		service := chat.NewService(chatModel)

		return chatReadyMsg{
			service: service,
		}
	}
}

func (a App) connect() tea.Cmd {
	baseURL := strings.TrimSpace(a.input.Value())

	return func() tea.Msg {
		parsed, err := url.ParseRequestURI(baseURL)
		if err != nil ||
			parsed.Host == "" ||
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

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}

		if a.loading {
			return a, nil
		}

		switch a.screen {
		case connectionScreen:
			return a.updateConnection(msg)

		case modelScreen:
			switch msg.String() {
			case "q":
				return a, tea.Quit
			}
			return a.updateModels(msg)

		case chatScreen:
			return a.updateChat(msg)

		case readyScreen:
			switch msg.String() {
			case "esc":
				a.screen = modelScreen
			case "enter":
				a.screen = chatScreen
				return a, nil
			}
		}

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

	case chatReadyMsg:
		a.loading = false
		a.err = msg.err

		if msg.err != nil {
			a.screen = modelScreen
			return a, nil
		}

		a.chatService = msg.service
		a.screen = chatScreen

		return a, a.chatInput.Focus()

	case chatResponseMsg:
		a.thinking = false

		if msg.err != nil {
			a.chatMessages = append(a.chatMessages, chatMessage{
				Role:    "Error",
				Content: msg.err.Error(),
			})
		} else {
			a.chatMessages = append(a.chatMessages, chatMessage{
				Role:    "Assistant",
				Content: msg.response,
			})
		}

		return a, nil

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height

		return a, nil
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
			a.loading = true
			a.err = nil

			return a, a.initializeChat()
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

	case chatScreen:
		content = a.chatView()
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

	if a.loading {
		return titleStyle.Render("Initializing Eino...") +
			"\nLoading selected model: " + a.selected
	}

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
	b.WriteString(mutedStyle.Render(
		"↑/↓: Navigate • Enter: Select • Esc: Back • q: Quit",
	))

	return b.String()
}

func (a App) readyView() string {
	return titleStyle.Render("Eino Terminal AI") +
		"\n\nOllama connected successfully!\n\n" +
		"Server: " + a.input.Value() + "\n" +
		"Selected model: " + selectedStyle.Render(a.selected) +
		"\n\n" +
		mutedStyle.Render("Enter: Start chat • Esc: Back • Ctrl+C: Quit")
}
