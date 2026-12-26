package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// send passes msg to m and then runs the resulting commands, one at a time,
// until there are none left or the program would quit.
func send(t *testing.T, m demoModel, msg tea.Msg) (demoModel, bool) {
	t.Helper()
	updated, cmd := m.Update(msg)
	m = updated.(demoModel)
	queue := []tea.Cmd{cmd}
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		if next == nil {
			continue
		}
		switch msg := next().(type) {
		case tea.BatchMsg:
			queue = append(queue, msg...)
		case tea.QuitMsg:
			return m, true
		default:
			updated, cmd = m.Update(msg)
			m = updated.(demoModel)
			queue = append(queue, cmd)
		}
	}
	return m, false
}

func assertPlain(t *testing.T, m demoModel) {
	t.Helper()
	if content := m.View().Content; strings.Contains(content, "\x1b[") {
		t.Fatalf("color codes in monochrome view: %q", content)
	}
}

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	down  = tea.KeyPressMsg{Code: tea.KeyDown}
	esc   = tea.KeyPressMsg{Code: tea.KeyEsc}
)

// toConfirm answers the first three prompts.
func toConfirm(t *testing.T) demoModel {
	t.Helper()
	m := newDemoModel(tokens.MonochromeTheme())
	m, _ = send(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, keys := range [][]tea.Msg{{enter}, {down, enter}, {down, enter}} {
		for _, key := range keys {
			assertPlain(t, m)
			m, _ = send(t, m, key)
		}
	}
	if m.step != stepConfirm {
		t.Fatalf("got step %d, want confirm", m.step)
	}
	return m
}

func TestDemo_Deploy(t *testing.T) {
	m := toConfirm(t)
	m, quit := send(t, m, enter)
	if !quit || m.cancelled || m.step != stepDone {
		t.Fatalf("got quit %v, cancelled %v, step %d", quit, m.cancelled, m.step)
	}
	want := demoResult{Project: defaultProject, Environment: "staging", Region: "us-west-2", Deployed: true}
	if m.result != want {
		t.Fatalf("got result %+v, want %+v", m.result, want)
	}
	for _, text := range []string{defaultProject, "staging", "us-west-2", "passed", "complete", "DEPLOYED"} {
		if !strings.Contains(m.View().Content, text) {
			t.Errorf("final view does not contain %q:\n%s", text, m.View().Content)
		}
	}
	assertPlain(t, m)
}

func TestDemo_Abort(t *testing.T) {
	m, quit := send(t, toConfirm(t), tea.KeyPressMsg{Code: 'n', Text: "n"})
	if !quit || m.cancelled || m.result.Deployed {
		t.Fatalf("got quit %v, cancelled %v, deployed %v", quit, m.cancelled, m.result.Deployed)
	}
	if !strings.Contains(m.View().Content, "NOT DEPLOYED") {
		t.Errorf("final view:\n%s", m.View().Content)
	}
}

func TestDemo_Cancel(t *testing.T) {
	t.Run("at a prompt", func(t *testing.T) {
		m, quit := send(t, newDemoModel(tokens.MonochromeTheme()), esc)
		if !quit || !m.cancelled {
			t.Fatalf("got quit %v, cancelled %v", quit, m.cancelled)
		}
	})

	t.Run("while building", func(t *testing.T) {
		updated, _ := toConfirm(t).Update(enter)
		m := updated.(demoModel)
		m.step = stepBuild
		m, quit := send(t, m, esc)
		if !quit || !m.cancelled {
			t.Fatalf("got quit %v, cancelled %v", quit, m.cancelled)
		}
	})
}

func TestDemo_CursorFollowsNameInput(t *testing.T) {
	m := newDemoModel(tokens.MonochromeTheme())
	view := m.View()
	if view.Cursor == nil {
		t.Fatal("no cursor")
	}
	lines := strings.Split(view.Content, "\n")
	if got := lines[view.Cursor.Y]; !strings.HasPrefix(got, "> ") {
		t.Errorf("cursor is on line %q, want the input", got)
	}
}
