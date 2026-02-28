package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/johanidler/tui-framework/keys"
	"github.com/johanidler/tui-framework/styles"
)

const (
	PanelSidebar = iota
	PanelDetail
)

// Model is the top-level Bubble Tea model
type Model struct {
	keys        keys.KeyMap
	items       []Item
	cursor      int
	activePanel int
	showHelp    bool
	width       int
	height      int
	ready       bool
}

// New creates a new Model with demo data
func New() Model {
	return Model{
		keys:  keys.DefaultKeyMap(),
		items: SampleItems(),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		// Help overlay captures escape
		if m.showHelp {
			if key.Matches(msg, m.keys.Help) || key.Matches(msg, m.keys.Escape) {
				m.showHelp = false
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.showHelp = true
		case key.Matches(msg, m.keys.Tab):
			m.activePanel = (m.activePanel + 1) % 2
		case key.Matches(msg, m.keys.ShiftTab):
			m.activePanel = (m.activePanel + 1) % 2
		case key.Matches(msg, m.keys.Up):
			if m.activePanel == PanelSidebar && m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, m.keys.Down):
			if m.activePanel == PanelSidebar && m.cursor < len(m.items)-1 {
				m.cursor++
			}
		}
	case tea.MouseMsg:
		// Basic mouse support for future extension
	}

	return m, nil
}

func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Layout calculations
	statusH := 1
	availH := m.height - statusH - 2 // borders
	sidebarW := m.width * 30 / 100
	if sidebarW < 28 {
		sidebarW = 28
	}
	if sidebarW > 50 {
		sidebarW = 50
	}
	detailW := m.width - sidebarW - 5 // borders + gap

	// Build sidebar
	sidebar := m.renderSidebar(sidebarW, availH)

	// Build detail
	detail := m.renderDetail(detailW, availH)

	// Join panels
	content := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, " ", detail)

	// Status bar
	status := m.renderStatusBar()

	// Help overlay
	if m.showHelp {
		return m.renderHelp()
	}

	return lipgloss.JoinVertical(lipgloss.Left, content, status)
}

func (m Model) renderSidebar(w, h int) string {
	var b strings.Builder

	title := " Services "
	if m.activePanel == PanelSidebar {
		title = styles.PanelTitleActive.Render(title)
	} else {
		title = styles.PanelTitle.Render(title)
	}
	b.WriteString(title + "\n\n")

	for i, item := range m.items {
		cursor := "  "
		style := styles.ListItemNormal
		if i == m.cursor {
			cursor = "▸ "
			style = styles.ListItemSelected
		}

		statusColor := styles.TextDim
		switch {
		case strings.Contains(item.Status, "active"):
			statusColor = styles.Green
		case strings.Contains(item.Status, "syncing"):
			statusColor = styles.Yellow
		case strings.Contains(item.Status, "done"):
			statusColor = styles.Cyan
		}

		name := style.Render(cursor + item.Name)
		desc := styles.ListItemDim.Render("   " + item.Description)
		stat := lipgloss.NewStyle().Foreground(statusColor).Render("   " + item.Status)
		b.WriteString(name + "\n" + desc + "\n" + stat + "\n\n")
	}

	panel := styles.PanelBlurred
	if m.activePanel == PanelSidebar {
		panel = styles.PanelFocused
	}

	return panel.Width(w).Height(h).Render(b.String())
}

func (m Model) renderDetail(w, h int) string {
	if m.cursor >= len(m.items) {
		return ""
	}
	item := m.items[m.cursor]

	var b strings.Builder

	title := " Details "
	if m.activePanel == PanelDetail {
		title = styles.PanelTitleActive.Render(title)
	} else {
		title = styles.PanelTitle.Render(title)
	}
	b.WriteString(title + "\n\n")

	// Name
	b.WriteString(styles.DetailTitle.Render(item.Name) + "\n")

	// Status
	b.WriteString(styles.DetailLabel.Render("Status: ") + styles.DetailValue.Render(item.Status) + "\n\n")

	// Tags
	if len(item.Tags) > 0 {
		tags := make([]string, len(item.Tags))
		for i, t := range item.Tags {
			if i%2 == 0 {
				tags[i] = styles.Tag.Render(t)
			} else {
				tags[i] = styles.TagAlt.Render(t)
			}
		}
		b.WriteString(strings.Join(tags, " ") + "\n\n")
	}

	// Detail body
	b.WriteString(styles.DetailBody.Render(item.Detail))

	panel := styles.PanelBlurred
	if m.activePanel == PanelDetail {
		panel = styles.PanelFocused
	}

	return panel.Width(w).Height(h).Render(b.String())
}

func (m Model) renderStatusBar() string {
	left := styles.StatusBarKey.Render(" TUI Framework ") +
		styles.StatusBarVal.Render(fmt.Sprintf(" %d items ", len(m.items)))

	panelName := "sidebar"
	if m.activePanel == PanelDetail {
		panelName = "detail"
	}

	right := styles.StatusBarVal.Render(fmt.Sprintf(" %d/%d ", m.cursor+1, len(m.items))) +
		styles.StatusBarKey.Render(fmt.Sprintf(" %s ", panelName)) +
		styles.StatusBarVal.Render(" ? help ")

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}
	mid := styles.StatusBar.Render(strings.Repeat(" ", gap))

	return left + mid + right
}

func (m Model) renderHelp() string {
	var b strings.Builder
	b.WriteString(styles.HelpTitle.Render("⌨  Keyboard Shortcuts") + "\n\n")

	bindings := keys.HelpBindings()
	for _, binding := range bindings {
		k := styles.HelpKey.Render(binding.Help().Key)
		d := styles.HelpDesc.Render(binding.Help().Desc)
		b.WriteString(k + d + "\n")
	}

	b.WriteString("\n" + styles.HelpDesc.Render("Press ? or Esc to close"))

	overlay := styles.HelpOverlay.Render(b.String())

	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		overlay)
}
