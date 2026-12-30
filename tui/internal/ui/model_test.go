package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CBYeuler/automation-backend/tui/internal/api"
	"github.com/CBYeuler/automation-backend/tui/internal/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func fixture(t *testing.T) *Model {
	m := New(context.Background(), nil, filepath.Join(t.TempDir(), "settings", "theme"))
	t.Cleanup(m.stop)
	m.Update(snapshot{items: []api.Machine{
		{ID: 1, Input: api.Input{Name: "Mill", Status: "Offline"}},
		{ID: 2, Input: api.Input{Name: "Press", Status: "Idle", Config: "{}"}},
	}})
	return m
}

func key(m *Model, k tea.KeyType) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: k})
	return cmd
}
func typeText(m *Model, s string) tea.Cmd {
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return cmd
}
func click(m *Model, x, y int) {
	m.Update(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
}

func TestThemePreservesEditorAndPersists(t *testing.T) {
	m := fixture(t)
	if m.skin != 0 {
		t.Fatal(m.skin)
	}
	key(m, tea.KeyDown)
	key(m, tea.KeyF3)
	key(m, tea.KeyEnd)
	typeText(m, " II")
	key(m, tea.KeyTab)
	key(m, tea.KeyRight)
	before := ansi.Strip(m.View())
	key(m, tea.KeyF5)
	for _, name := range theme.Names {
		if !strings.Contains(m.View(), name) {
			t.Fatal(m.View())
		}
	}
	key(m, tea.KeyDown)
	key(m, tea.KeyEnter)
	if m.skin != 1 || m.menu || ansi.Strip(m.View()) != before {
		t.Fatal(m.View())
	}
	click(m, m.width-2, 0)
	click(m, m.width-8, 4)
	if m.skin != 2 || m.menu || m.field != 1 || m.page != edit || m.pos != 1 || m.status != "Running" || m.name.Value() != "Press II" {
		t.Fatal(m.View())
	}
	if New(context.Background(), nil, m.config).skin != 2 {
		t.Fatal("preference lost")
	}
}

func TestFilterInspectAndDelete(t *testing.T) {
	m := fixture(t)
	typeText(m, "/")
	typeText(m, "pRe")
	key(m, tea.KeyEnter)
	if len(m.rows) != 1 || m.selected().ID != 2 {
		t.Fatal(m.rows)
	}
	key(m, tea.KeyEnter)
	v := m.selected()
	v.Runs = 22
	m.Update(snapshot{gen: m.generation, items: []api.Machine{v}})
	if m.page != inspect || m.target.Runs != 22 {
		t.Fatal(m.target)
	}
	key(m, tea.KeyF4)
	if m.page != remove || m.saving || key(m, tea.KeyEnter) != nil {
		t.Fatal("delete without confirmation")
	}
	typeText(m, "n")
	if m.page != inspect {
		t.Fatal(m.page)
	}
	key(m, tea.KeyF4)
	if typeText(m, "y") == nil || !m.saving {
		t.Fatal("missing delete command")
	}
	m.Update(result{gen: m.generation})
	if m.page != dashboard || len(m.items) != 0 {
		t.Fatal(m.items)
	}
}

func TestWriteErrorAndCancellation(t *testing.T) {
	m := fixture(t)
	key(m, tea.KeyF2)
	if key(m, tea.KeyEnter) != nil || m.note == "" {
		t.Fatal("empty name")
	}
	typeText(m, "Pump")
	key(m, tea.KeyF2)
	m.Update(result{gen: m.generation, err: errors.New("HTTP 409")})
	if !strings.Contains(m.View(), "409") || m.name.Value() != "Pump" || m.saving {
		t.Fatal(m.View())
	}
	key(m, tea.KeyEnter)
	old := m.generation
	key(m, tea.KeyEsc)
	m.Update(result{gen: old})
	if m.saving || m.page != create || len(m.rows) != 2 {
		t.Fatal("late response changed editor")
	}
	key(m, tea.KeyEsc)
	ctx := m.begin()
	key(m, tea.KeyF10)
	if ctx.Err() == nil {
		t.Fatal("exit did not cancel request")
	}
}

func TestResizeAndMouse(t *testing.T) {
	m := fixture(t)
	click(m, 2, 6)
	if m.selected().ID != 2 {
		t.Fatal(m.pos)
	}
	for _, size := range []tea.WindowSizeMsg{{Width: 68, Height: 18}, {Width: 100, Height: 25}, {Width: 30, Height: 10}, {Width: 8, Height: 3}} {
		m.Update(size)
		for _, p := range []screen{dashboard, create, edit, inspect, remove} {
			m.page = p
			for _, menu := range []bool{false, true} {
				m.menu = menu
				lines := strings.Split(m.View(), "\n")
				if len(lines) != size.Height {
					t.Fatal(len(lines))
				}
				for _, line := range lines {
					if ansi.StringWidth(line) != size.Width {
						t.Fatalf("width %d: %q", size.Width, line)
					}
				}
			}
		}
	}
}

func TestStaleDataAndSelection(t *testing.T) {
	m := fixture(t)
	key(m, tea.KeyDown)
	m.Update(snapshot{gen: m.generation, items: []api.Machine{m.items[1], m.items[0]}})
	if m.pos != 0 || m.selected().ID != 2 {
		t.Fatal(m.rows)
	}
	m.Update(snapshot{gen: m.generation, list: errors.New("offline")})
	if len(m.rows) != 2 || !strings.Contains(m.View(), "STALE DATA") {
		t.Fatal(m.View())
	}
}

func TestEditCommandPreservesServerOwnedFields(t *testing.T) {
	m := fixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var fields map[string]string
		if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
			t.Error(err)
		}
		if r.Method != "PUT" || r.URL.Path != "/api/v1/machines/2" || len(fields) != 2 || fields["name"] != "Press II" || fields["config_json"] != "{\n}" {
			t.Error(r.Method, r.URL, fields)
		}
		fmt.Fprint(w, `{"ID":2,"name":"Press II","status":"Running","simulated_runs":12}`)
	}))
	defer server.Close()
	m.client, _ = api.New(server.URL)
	m.rows[1].Config = "{\n}"
	key(m, tea.KeyDown)
	key(m, tea.KeyF3)
	typeText(m, " II")
	cmd := key(m, tea.KeyEnter)
	if cmd == nil || !m.saving {
		t.Fatal("write not started")
	}
	m.Update(cmd())
	if m.page != dashboard || m.selected().Runs != 12 || m.selected().Status != "Running" {
		t.Fatal(m.View())
	}
}

func TestThemeKeepsScrolledListAndSearch(t *testing.T) {
	m := fixture(t)
	var items []api.Machine
	for i := 1; i <= 50; i++ {
		items = append(items, api.Machine{ID: uint(i), Input: api.Input{Name: fmt.Sprintf("Mill %d", i)}})
	}
	m.Update(snapshot{gen: m.generation, items: items})
	typeText(m, "/")
	typeText(m, "Mill")
	key(m, tea.KeyEnter)
	key(m, tea.KeyEnd)
	top := m.top
	key(m, tea.KeyF5)
	key(m, tea.KeyUp)
	key(m, tea.KeyEnter)
	if m.top != top || top == 0 || m.selected().ID != 50 || m.search.Value() != "Mill" || m.skin != 2 {
		t.Fatal(m.View())
	}
}
