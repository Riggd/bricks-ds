package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/riggd/bricks-ds/pkg/components/inputselect"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func update(t *testing.T, m model, msg tea.Msg) (model, tea.Cmd) {
	t.Helper()
	updated, cmd := m.Update(msg)
	return updated.(model), cmd
}

func assertQuit(t *testing.T, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected tea.Quit, got no command")
	}
	if msg := cmd(); msg != (tea.QuitMsg{}) {
		t.Fatalf("expected tea.QuitMsg, got %#v", msg)
	}
}

func TestSelectThenDeploy(t *testing.T) {
	m := newModel(tokens.MonochromeTheme())

	m, _ = update(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, cmd := update(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected a command from the selector")
	}
	m, _ = update(t, m, cmd())
	if m.step != stepDeploy || m.env != "production" {
		t.Fatalf("got step %d, env %q", m.step, m.env)
	}

	m, cmd = update(t, m, deployedMsg{})
	if m.step != stepDone || m.cancelled {
		t.Fatalf("got step %d, cancelled %v", m.step, m.cancelled)
	}
	assertQuit(t, cmd)
}

func TestCancel(t *testing.T) {
	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}

	t.Run("while selecting", func(t *testing.T) {
		m, cmd := update(t, newModel(tokens.MonochromeTheme()), ctrlC)
		if cmd == nil {
			t.Fatal("expected a command from the selector")
		}
		m, cmd = update(t, m, cmd())
		if !m.cancelled {
			t.Fatal("expected cancelled")
		}
		assertQuit(t, cmd)
	})

	t.Run("while deploying", func(t *testing.T) {
		m, _ := update(t, newModel(tokens.MonochromeTheme()), inputselect.DoneMsg{Value: "staging"})
		m, cmd := update(t, m, ctrlC)
		if !m.cancelled {
			t.Fatal("expected cancelled")
		}
		assertQuit(t, cmd)
	})
}
