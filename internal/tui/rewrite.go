package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/netr/telephone-game/internal/runner"
	"github.com/netr/telephone-game/pkg/models"
)

// Screen types for navigation
type screen int

const (
	modeSelectionScreen screen = iota
	textInputScreen
	resultsScreen
)

// rewriteModel represents the state of the rewrite TUI
type rewriteModel struct {
	currentScreen screen
	modes         []models.Mode
	selectedMode  int
	runner        models.Runner

	// Text input state
	textarea      textarea.Model
	processing    bool
	processingDot int // For animation

	// Results state
	result     *models.RewriteResponse
	showCopied bool

	// UI state
	quitting bool
	err      error

	// Viewport dimensions
	windowWidth  int
	windowHeight int
}

// Messages for async operations
type processingCompleteMsg struct {
	result *models.RewriteResponse
	err    error
}

type copyCompleteMsg struct{}

type clipboardErrorMsg struct {
	err error
}

// Initialize the model
func (m rewriteModel) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.tickProcessing(),
	)
}

// Tick for processing animation
func (m rewriteModel) tickProcessing() tea.Cmd {
	return tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Update handles messages and state changes
func (m rewriteModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		// Update textarea dimensions to use most of the available space
		m.textarea.SetWidth(m.getContentWidth() - 4) // Leave some padding
		m.textarea.SetHeight(m.getTextareaHeight())
		return m, nil

	case tea.KeyMsg:
		switch m.currentScreen {
		case modeSelectionScreen:
			return m.updateModeSelection(msg)
		case textInputScreen:
			return m.updateTextInput(msg)
		case resultsScreen:
			return m.updateResults(msg)
		}

	case processingCompleteMsg:
		m.processing = false
		m.result = msg.result
		m.err = msg.err
		if m.err == nil {
			m.currentScreen = resultsScreen
		}
		return m, nil

	case copyCompleteMsg:
		m.showCopied = true
		return m, tea.Tick(time.Second*2, func(_ time.Time) tea.Msg {
			return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{}}
		})

	case clipboardErrorMsg:
		m.err = msg.err
		return m, nil

	case tickMsg:
		// Update processing animation
		if m.processing {
			m.processingDot = (m.processingDot + 1) % 4
		}
		return m, m.tickProcessing()
	}

	return m, nil
}

// Update mode selection screen
func (m rewriteModel) updateModeSelection(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		m.quitting = true
		return m, tea.Quit
	case "up", "k":
		if m.selectedMode > 0 {
			m.selectedMode--
		}
	case "down", "j":
		if m.selectedMode < len(m.modes)-1 {
			m.selectedMode++
		}
	case "enter", " ":
		m.currentScreen = textInputScreen
		m.textarea.Reset()
		m.textarea.Focus()
		return m, nil
	}
	return m, nil
}

// Update text input screen
func (m rewriteModel) updateTextInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.processing {
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil
	}

	var cmd tea.Cmd

	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.currentScreen = modeSelectionScreen
		m.textarea.Blur()
		return m, nil
	case "f1", "tab":
		// Process the text when F1 or Tab is pressed
		if strings.TrimSpace(m.textarea.Value()) != "" {
			m.processing = true
			m.textarea.Blur()
			return m, m.processText()
		}
		return m, nil
	default:
		// Let the textarea handle all other input
		m.textarea, cmd = m.textarea.Update(msg)
	}

	return m, cmd
}

// Update results screen
func (m rewriteModel) updateResults(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.currentScreen = modeSelectionScreen
		m.result = nil
		m.err = nil
		return m, nil
	case "c":
		if m.result != nil {
			return m, m.copyToClipboard(m.result.Rewritten)
		}
	case "n":
		m.currentScreen = textInputScreen
		m.textarea.Reset()
		m.textarea.Focus()
		m.result = nil
		m.err = nil
		return m, nil
	}
	return m, nil
}

// Process text using the selected mode with concurrent API calls
func (m rewriteModel) processText() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		mode := m.modes[m.selectedMode]
		inputText := m.textarea.Value()

		response := &models.RewriteResponse{
			Original: inputText,
			Mode:     mode,
		}

		// Check if we can run feedback concurrently
		if openaiRunner, ok := m.runner.(*runner.OpenAIRunner); ok {
			// Run both API calls concurrently
			cleanChan := make(chan string, 1)
			cleanErrChan := make(chan error, 1)
			feedbackChan := make(chan *models.SpeechFeedback, 1)
			feedbackErrChan := make(chan error, 1)

			// Goroutine 1: Clean up the text
			go func() {
				result, err := m.runner.Run(ctx, mode, inputText)
				if err != nil {
					cleanErrChan <- err
					return
				}
				cleanChan <- result
			}()

			// Goroutine 2: Get speech feedback
			go func() {
				feedback, err := openaiRunner.GenerateFeedback(ctx, inputText)
				if err != nil {
					feedbackErrChan <- err
					return
				}
				feedbackChan <- feedback
			}()

			// Wait for both to complete
			cleanDone := false
			feedbackDone := false

			for !cleanDone || !feedbackDone {
				select {
				case result := <-cleanChan:
					response.Rewritten = result
					cleanDone = true
				case err := <-cleanErrChan:
					return processingCompleteMsg{nil, err}
				case feedback := <-feedbackChan:
					response.Feedback = feedback
					feedbackDone = true
				case <-feedbackErrChan:
					// Feedback failed, but continue with cleaned text
					feedbackDone = true
				}
			}
		} else {
			// Non-OpenAI runner (like mock), run synchronously
			result, err := m.runner.Run(ctx, mode, inputText)
			if err != nil {
				return processingCompleteMsg{nil, err}
			}
			response.Rewritten = result
		}

		return processingCompleteMsg{response, nil}
	}
}

// getContentWidth returns the available width for content boxes
func (m rewriteModel) getContentWidth() int {
	if m.windowWidth == 0 {
		return 80 // Default fallback width
	}
	// Use most of the available width, leaving some margin
	return m.windowWidth - 4
}

// getContentHeight returns the available height for content boxes
func (m rewriteModel) getContentHeight() int {
	if m.windowHeight == 0 {
		return 20 // Default fallback height
	}
	// Reserve space for title, subtitle, help text, and margins
	reservedLines := 6 // Approximate space for UI chrome
	availableHeight := m.windowHeight - reservedLines
	if availableHeight < 8 {
		return 8 // Minimum usable height
	}
	return availableHeight
}

// getTextareaHeight returns the height for the textarea component
func (m rewriteModel) getTextareaHeight() int {
	contentHeight := m.getContentHeight()
	// Use most of the available height for textarea, leaving some for box padding
	textareaHeight := contentHeight - 4 // Account for box borders and padding
	if textareaHeight < 6 {
		return 6 // Minimum textarea height
	}
	return textareaHeight
}

// getResultBoxHeight returns the height for result boxes, distributed based on number of boxes
func (m rewriteModel) getResultBoxHeight(hasFeeback bool) int {
	contentHeight := m.getContentHeight()

	// Determine number of boxes (original + rewritten + optional feedback)
	numBoxes := 2
	if hasFeeback {
		numBoxes = 3
	}

	// Distribute height evenly among boxes, with minimum height
	boxHeight := contentHeight / numBoxes
	if boxHeight < 8 {
		return 8 // Minimum box height
	}
	return boxHeight
}

// Copy text to clipboard using the system clipboard
func (m rewriteModel) copyToClipboard(text string) tea.Cmd {
	return func() tea.Msg {
		err := clipboard.WriteAll(text)
		if err != nil {
			// Return an error message if clipboard operation fails
			return clipboardErrorMsg{fmt.Errorf("failed to copy to clipboard: %w", err)}
		}
		return copyCompleteMsg{}
	}
}

// View renders the current screen
func (m rewriteModel) View() string {
	if m.quitting {
		return "\n" + titleStyle.Render("Thanks for using Telephone Game Rewrite!") + "\n\n"
	}

	switch m.currentScreen {
	case modeSelectionScreen:
		return m.renderModeSelection()
	case textInputScreen:
		return m.renderTextInput()
	case resultsScreen:
		return m.renderResults()
	default:
		return "Unknown screen"
	}
}

// Render mode selection screen
func (m rewriteModel) renderModeSelection() string {
	title := titleStyle.Render("🔄 Text Rewrite Tool")
	subtitle := subtitleStyle.Render("Select a rewrite mode:")

	var modeButtons []string
	for i, mode := range m.modes {
		style := boxStyle
		if i == m.selectedMode {
			style = boxStyle.BorderForeground(lipgloss.Color("#FF6B6B"))
		}

		content := fmt.Sprintf("%s\n%s",
			highlightStyle.Render(mode.Name),
			mode.Description)
		modeButtons = append(modeButtons, style.Render(content))
	}

	help := helpStyle.Render("↑/↓ or j/k to navigate • Enter to select • q to quit")

	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		subtitle,
		strings.Join(modeButtons, "\n"),
		help,
	)
}

// Render text input screen
func (m rewriteModel) renderTextInput() string {
	mode := m.modes[m.selectedMode]
	title := titleStyle.Render("✏️  " + mode.Name)
	subtitle := subtitleStyle.Render(mode.Description)

	if m.processing {
		processingStyle := boxStyle.
			BorderForeground(lipgloss.Color("#FF6B6B")).
			Width(m.getContentWidth()).
			Height(m.getContentHeight())

		// Animated dots
		dots := strings.Repeat(".", m.processingDot) + strings.Repeat(" ", 3-m.processingDot)

		content := processingStyle.Render(
			"🔄 Processing your text" + dots + "\n\n" +
				"Please wait while we rewrite your text using AI.\n" +
				"This may take a few seconds.\n\n" +
				"✨ Working on it" + dots + " ✨")

		help := helpStyle.Render("Processing... • Ctrl+C to cancel")

		return lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			subtitle,
			content,
			help,
		)
	}

	// Show error if any
	var errorMsg string
	if m.err != nil {
		errorMsg = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Render("Error: " + m.err.Error())
	}

	// Text input area using textarea component
	textareaView := m.textarea.View()

	inputBox := boxStyle.
		Width(m.getContentWidth()).
		Height(m.getContentHeight()).
		Render("Enter your text to rewrite:\n\n" + textareaView)

	help := helpStyle.Render("F1 or Tab to process • Enter for new line • Paste supported • Esc to go back • Ctrl+C to quit")

	parts := []string{title, subtitle, inputBox, help}
	if errorMsg != "" {
		parts = []string{title, subtitle, errorMsg, inputBox, help}
	}

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// Render results screen
func (m rewriteModel) renderResults() string {
	if m.result == nil {
		return "No results to display"
	}

	title := titleStyle.Render("✨ Rewrite Complete")
	subtitle := subtitleStyle.Render("Mode: " + m.result.Mode.Name)

	// Determine if we have feedback to calculate box heights
	hasFeedback := m.result.Feedback != nil
	boxHeight := m.getResultBoxHeight(hasFeedback)

	// Original text
	originalBox := boxStyle.
		BorderForeground(lipgloss.Color("#626262")).
		Width(m.getContentWidth()).
		Height(boxHeight).
		Render("Original:\n\n" + m.result.Original)

	// Rewritten text
	rewrittenBox := boxStyle.
		BorderForeground(lipgloss.Color("#04B575")).
		Width(m.getContentWidth()).
		Height(boxHeight).
		Render("Rewritten:\n\n" + m.result.Rewritten)

	// Speech feedback (if available)
	var feedbackBox string
	if m.result.Feedback != nil {
		fb := m.result.Feedback
		scoreEmoji := "🎯"
		if fb.Score <= 3 {
			scoreEmoji = "😬"
		} else if fb.Score <= 6 {
			scoreEmoji = "😐"
		} else if fb.Score >= 8 {
			scoreEmoji = "🔥"
		}

		feedbackContent := fmt.Sprintf("%s Score: %d/10 • Fillers: %d\n\n%s",
			scoreEmoji, fb.Score, fb.FillerCount, fb.Summary)

		feedbackBox = boxStyle.
			BorderForeground(lipgloss.Color("#FF6B6B")).
			Width(m.getContentWidth()).
			Height(boxHeight).
			Render("Speech Coach Feedback:\n\n" + feedbackContent)
	}

	var copyStatus string
	if m.showCopied {
		copyStatus = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Render("✓ Copied to clipboard!")
	}

	help := helpStyle.Render("c to copy • n for new text • Esc to go back • q to quit")

	parts := []string{title, subtitle, originalBox, rewrittenBox}
	if feedbackBox != "" {
		parts = append(parts, feedbackBox)
	}
	parts = append(parts, help)

	if copyStatus != "" {
		parts = append(parts[:len(parts)-1], copyStatus, parts[len(parts)-1])
	}

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// RunRewrite starts the rewrite TUI
func RunRewrite(runner models.Runner) error {
	modes := models.GetAllModes()

	// Initialize textarea
	ta := textarea.New()
	ta.Placeholder = "Paste or type your text here..."
	ta.CharLimit = 5000
	ta.SetWidth(76) // Will be updated on first WindowSizeMsg
	ta.SetHeight(8) // Will be updated on first WindowSizeMsg
	ta.ShowLineNumbers = false

	m := rewriteModel{
		currentScreen: modeSelectionScreen,
		modes:         modes,
		selectedMode:  0,
		runner:        runner,
		textarea:      ta,
		processing:    false,
		quitting:      false,
		windowWidth:   80, // Default fallback
		windowHeight:  24, // Default fallback
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
