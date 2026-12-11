package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel() *Model {
	return NewModel([]list.Item{
		NewItem("dev", "Go development", false),
		NewItem("research", "Papers and notes", true),
	})
}

func TestTitleHasRobot(t *testing.T) {
	m := newTestModel()
	if !strings.Contains(m.list.Title, "🤖") {
		t.Fatalf("title = %q", m.list.Title)
	}
}

func TestEnterSelectsHighlightedItem(t *testing.T) {
	m := newTestModel()
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.Choice != "research" {
		t.Fatalf("choice = %q", m.Choice)
	}
	if cmd == nil {
		t.Fatal("enter must quit")
	}
}

func TestTabWrapsAround(t *testing.T) {
	m := newTestModel()
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.Choice != "dev" {
		t.Fatalf("tab should wrap to first item, choice = %q", m.Choice)
	}
	m = newTestModel()
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.Choice != "research" {
		t.Fatalf("shift+tab should wrap to last item, choice = %q", m.Choice)
	}
}

func TestQuitWithoutChoice(t *testing.T) {
	m := newTestModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.Choice != "" {
		t.Fatalf("choice = %q", m.Choice)
	}
	if cmd == nil {
		t.Fatal("esc must quit")
	}
}

func TestActiveItemIsMarked(t *testing.T) {
	active := NewItem("research", "Papers", true)
	if !strings.Contains(active.Title(), "research") || !strings.Contains(active.Description(), "active") {
		t.Fatalf("active item: %q / %q", active.Title(), active.Description())
	}
	inactive := NewItem("dev", "", false)
	if strings.Contains(inactive.Description(), "active") {
		t.Fatalf("inactive item marked: %q", inactive.Description())
	}
	if inactive.FilterValue() != "dev" {
		t.Fatalf("filter value = %q", inactive.FilterValue())
	}
}
