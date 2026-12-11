// Package tui implements the interactive profile picker.
package tui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	defaultWidth  = 40
	defaultHeight = 30
)

var appStyle = lipgloss.NewStyle().Padding(1, 2)

// Item is one profile in the picker.
type Item struct {
	name        string
	description string
	active      bool
}

// NewItem builds a picker entry. active marks the profile of the current shell.
func NewItem(name, description string, active bool) Item {
	return Item{name: name, description: description, active: active}
}

func (i Item) Title() string { return i.name }

func (i Item) Description() string {
	switch {
	case i.active && i.description != "":
		return i.description + " · active"
	case i.active:
		return "active"
	}
	return i.description
}

func (i Item) FilterValue() string { return i.name }

// Model is the bubbletea model of the picker. Choice holds the selected
// profile name once the program exits (empty when cancelled).
type Model struct {
	list   list.Model
	keys   KeyMap
	Choice string
}

// NewModel creates a picker for items.
func NewModel(items []list.Item) *Model {
	l := list.New(items, newListDelegate(Keys), defaultWidth, defaultHeight)
	l.Title = "🤖 Select Claude profile:"
	l.Styles.Title = lipgloss.NewStyle().Foreground(Accent).Padding(0, 1).Bold(true)
	l.SetFilteringEnabled(true)
	return &Model{list: l, keys: Keys}
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := appStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

	case tea.KeyMsg:
		// while typing a filter, every key belongs to the filter input
		if m.list.FilterState() == list.Filtering {
			break
		}
		last := len(m.list.VisibleItems()) - 1
		switch {
		case key.Matches(msg, m.keys.SelectItem):
			if i, ok := m.list.SelectedItem().(Item); ok {
				m.Choice = i.name
			}
			return m, tea.Quit
		case key.Matches(msg, m.keys.NextItem):
			if m.list.Index() >= last {
				m.list.Select(0)
			} else {
				m.list.CursorDown()
			}
			return m, nil
		case key.Matches(msg, m.keys.PreviousItem):
			if m.list.Index() == 0 {
				m.list.Select(last)
			} else {
				m.list.CursorUp()
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View implements tea.Model.
func (m *Model) View() string {
	return appStyle.Render(m.list.View())
}
