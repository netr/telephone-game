package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true).
			MarginBottom(1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 2).
			MarginBottom(1)

	highlightStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF6B6B")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			MarginTop(1)
)

type model struct {
	spring    harmonica.Spring
	position  float64
	velocity  float64
	targetPos float64
	quitting  bool
	counter   int
}

type tickMsg time.Time

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tick(),
		tea.EnterAltScreen,
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			return m, tea.Quit
		case " ", "enter":
			// Animate the spring when space or enter is pressed
			m.targetPos = 100.0
			m.counter++
		}

	case tickMsg:
		// Update spring animation
		m.position, m.velocity = m.spring.Update(m.position, m.velocity, m.targetPos)

		// Reset target position after reaching it
		if m.position > 90.0 {
			m.targetPos = 0.0
		}

		return m, tick()

	case tea.WindowSizeMsg:
		// Handle window resize if needed
		return m, nil
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return "\n" + titleStyle.Render("Thanks for trying Telephone Game!") + "\n\n"
	}

	// Calculate animation values
	animationValue := m.position / 100.0 // Normalize position to 0-1 range
	scale := 1.0 + (animationValue * 0.3)
	bounce := int(animationValue * 10)

	// Title with animation
	title := titleStyle.Render("🎭 Telephone Game Demo")

	// Subtitle
	subtitle := subtitleStyle.Render("A beautiful TUI powered by BubbleTea, Lipgloss & Harmonica")

	// Main content box
	content := []string{
		"Welcome to the Telephone Game demonstration!",
		"",
		fmt.Sprintf("Press %s to trigger spring animation", highlightStyle.Render("SPACE or ENTER")),
		fmt.Sprintf("Animation triggered %s times", highlightStyle.Render(fmt.Sprintf("%d", m.counter))),
		"",
		fmt.Sprintf("Spring position: %s", highlightStyle.Render(fmt.Sprintf("%.2f", m.position))),
		fmt.Sprintf("Spring velocity: %s", highlightStyle.Render(fmt.Sprintf("%.2f", m.velocity))),
		fmt.Sprintf("Scale factor: %s", highlightStyle.Render(fmt.Sprintf("%.2f", scale))),
	}

	// Add some bounce effect to content
	if bounce > 0 {
		content = append(content, "")
		content = append(content, strings.Repeat("🌟", bounce)+" ANIMATED! "+strings.Repeat("🌟", bounce))
	}

	contentBox := boxStyle.Render(strings.Join(content, "\n"))

	// Features showcase
	features := []string{
		"✨ Cobra CLI framework integration",
		"⚙️  Viper configuration management",
		"🎨 Lipgloss styling and theming",
		"🌊 Harmonica spring animations",
		"🫧 BubbleTea reactive TUI",
		"🤖 OpenAI API ready for integration",
	}

	featuresBox := boxStyle.
		BorderForeground(lipgloss.Color("#04B575")).
		Render("Features:\n\n" + strings.Join(features, "\n"))

	// Help text
	help := helpStyle.Render("Press 'q', 'esc', or 'ctrl+c' to quit")

	// Combine all elements
	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		subtitle,
		contentBox,
		featuresBox,
		help,
	)
}

func tick() tea.Cmd {
	return tea.Tick(time.Millisecond*16, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// RunDemo starts the TUI demo
func RunDemo() error {
	// Create spring with nice bouncy settings
	spring := harmonica.NewSpring(harmonica.FPS(60), 10.0, 0.8)

	m := model{
		spring:    spring,
		position:  0.0,
		velocity:  0.0,
		targetPos: 0.0,
		quitting:  false,
		counter:   0,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
