package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	chatHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))

	userLabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42"))

	assistantLabelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("205"))

	errorLabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196"))

	userBubbleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Background(lipgloss.Color("236")).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("42"))

	assistantBubbleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				Background(lipgloss.Color("235")).
				Padding(1, 2).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("205"))

	errorBubbleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")).
				Background(lipgloss.Color("235")).
				Padding(1, 2).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("196"))

	chatFooterStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	thinkingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true)
)

func (a App) updateChat(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {

	case "ctrl+l":
		if a.chatService != nil {
			a.chatService.Clear()
		}

		a.chatMessages = nil
		a.thinking = false

		return a, nil

	case "esc":
		a.screen = modelScreen
		return a, nil

	case "enter":
		if a.thinking {
			return a, nil
		}

		userInput := strings.TrimSpace(a.chatInput.Value())

		if userInput == "" {
			return a, nil
		}

		if a.chatService == nil {
			return a, nil
		}

		a.chatMessages = append(a.chatMessages, chatMessage{
			Role:    "User",
			Content: userInput,
		})

		a.chatInput.SetValue("")
		a.thinking = true

		service := a.chatService

		return a, func() tea.Msg {
			ctx, cancel := context.WithTimeout(
				context.Background(),
				5*time.Minute,
			)
			defer cancel()

			response, err := service.Send(ctx, userInput)

			if err != nil {
				return chatResponseMsg{
					err: err,
				}
			}

			return chatResponseMsg{
				response: response.Content,
			}
		}
	}

	var cmd tea.Cmd

	a.chatInput, cmd = a.chatInput.Update(msg)

	return a, cmd
}

func (a App) chatView() string {
	var b strings.Builder

	width := a.width

	if width <= 0 {
		width = 100
	}

	// Reserve some space for borders and padding.
	bubbleWidth := width - 8

	if bubbleWidth > 90 {
		bubbleWidth = 90
	}

	if bubbleWidth < 20 {
		bubbleWidth = 20
	}

	b.WriteString(chatHeaderStyle.Render("Eino Terminal AI"))
	b.WriteString("\n")

	b.WriteString(chatFooterStyle.Render(
		"Model: " + a.selected,
	))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n\n")

	if len(a.chatMessages) == 0 {
		welcome := assistantBubbleStyle.
			Width(bubbleWidth).
			Render(
				"Hello! I am your AI assistant.\n\n" +
					"سلام! من دستیار هوش مصنوعی شما هستم.\n" +
					"پیام خود را بنویسید تا گفتگو را شروع کنیم.",
			)

		b.WriteString(welcome)
		b.WriteString("\n\n")
	}

	for _, message := range a.chatMessages {
		b.WriteString(renderChatMessage(message, bubbleWidth))
		b.WriteString("\n\n")
	}

	if a.thinking {
		b.WriteString(thinkingStyle.Render("Thinking..."))
		b.WriteString("\n\n")
	}

	b.WriteString(strings.Repeat("─", width))
	b.WriteString("\n")

	b.WriteString(userLabelStyle.Render("> "))
	b.WriteString(a.chatInput.View())
	b.WriteString("\n\n")

	b.WriteString(chatFooterStyle.Render(
		"Enter: Send • Ctrl+L: Clear history • Esc: Models • Ctrl+C: Quit",
	))

	return b.String()
}

func renderChatMessage(message chatMessage, width int) string {
	switch strings.ToLower(message.Role) {

	case "user":
		label := userLabelStyle.Render("You")

		bubble := userBubbleStyle.
			Width(width).
			Render(formatMessage(message.Content, width-6))

		return lipgloss.NewStyle().
			Width(width + 2).
			Align(lipgloss.Right).
			Render(label + "\n" + bubble)

	case "assistant":
		label := assistantLabelStyle.Render("Assistant")

		bubble := assistantBubbleStyle.
			Width(width).
			Render(formatMessage(message.Content, width-6))

		return label + "\n" + bubble

	case "error":
		label := errorLabelStyle.Render("Error")

		bubble := errorBubbleStyle.
			Width(width).
			Render(formatMessage(message.Content, width-6))

		return label + "\n" + bubble

	default:
		return message.Content
	}
}

func formatMessage(content string, width int) string {
	if width < 10 {
		width = 10
	}

	var result strings.Builder

	paragraphs := strings.Split(content, "\n")

	for paragraphIndex, paragraph := range paragraphs {
		if paragraphIndex > 0 {
			result.WriteString("\n")
		}

		paragraph = strings.TrimSpace(paragraph)

		if paragraph == "" {
			continue
		}

		words := strings.Fields(paragraph)

		if len(words) == 0 {
			continue
		}

		currentLine := ""

		for _, word := range words {
			if currentLine == "" {
				currentLine = word
				continue
			}

			candidate := currentLine + " " + word

			if lipgloss.Width(candidate) > width {
				result.WriteString(currentLine)
				result.WriteString("\n")
				currentLine = word
			} else {
				currentLine = candidate
			}
		}

		if currentLine != "" {
			result.WriteString(currentLine)
		}
	}

	return result.String()
}
