package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"gdug/internal/fsys"
)

const (
	sizeWidth    = 10
	headerHeight = 2
)

var (
	black = lipgloss.Color("0")
	green = lipgloss.Color("2")
	blue  = lipgloss.Color("4")

	headerStyle    = lipgloss.NewStyle().Foreground(black).Background(blue)
	selectedStyle  = lipgloss.NewStyle().Foreground(black).Background(green)
	directoryStyle = lipgloss.NewStyle().Foreground(blue)
)

type Model struct {
	current  *fsys.Node
	cursor   int
	offset   int
	width    int
	height   int
	pendingG bool
}

func New(root *fsys.Node) Model {
	return Model{current: root}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m.scroll(), nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.pendingG && key == "g" {
		key = "gg"
	}
	m.pendingG = key == "g"

	command, ok := bindings[key]
	if !ok {
		return m, nil
	}
	m, cmd := command.Execute(m)
	return m.scroll(), cmd
}

func (m Model) lastIndex() int {
	return max(len(m.current.Children)-1, 0)
}

func (m Model) visibleRows() int {
	return max(m.height-headerHeight, 1)
}

func (m Model) scroll() Model {
	rows := m.visibleRows()
	lastOffset := max(len(m.current.Children)-rows, 0)
	m.offset = min(m.offset, m.cursor, lastOffset)
	m.offset = max(m.offset, m.cursor-rows+1)
	return m
}

func (m Model) enter() Model {
	children := m.current.Children
	if len(children) == 0 || !children[m.cursor].IsDir {
		return m
	}
	m.current = children[m.cursor]
	m.cursor = 0
	return m
}

func (m Model) back() Model {
	if m.current.Parent == nil {
		return m
	}
	previous := m.current
	m.current = previous.Parent
	m.cursor = 0
	for i, child := range m.current.Children {
		if child == previous {
			m.cursor = i
			break
		}
	}
	return m
}

func (m Model) View() string {
	var b strings.Builder
	header := runewidth.FillRight(" "+m.current.Path(), m.width)
	fmt.Fprintf(&b, "%s\n", headerStyle.Render(header))
	end := min(m.offset+m.visibleRows(), len(m.current.Children))
	for i := m.offset; i < end; i++ {
		child := m.current.Children[i]
		name := child.Name
		if child.IsDir {
			name += "/"
		}
		padding := max(m.width-runewidth.StringWidth(name)-sizeWidth-2, 1)
		if child.IsDir && i != m.cursor {
			name = directoryStyle.Render(name)
		}
		row := fmt.Sprintf(" %s%s%*s", name, strings.Repeat(" ", padding), sizeWidth, formatSize(child.Size))
		if i == m.cursor {
			row = selectedStyle.Render(runewidth.FillRight(row, m.width))
		}
		fmt.Fprintf(&b, "\n%s", row)
	}
	return b.String()
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
