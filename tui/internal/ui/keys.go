package ui

import (
	"github.com/CBYeuler/automation-backend/tui/internal/api"
	"github.com/CBYeuler/automation-backend/tui/internal/theme"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) focus(i int) {
	m.field = (i + 3) % 3
	m.name.Blur()
	m.configJSON.Blur()
	if m.field == 0 {
		m.name.Focus()
	}
	if m.field == 2 {
		m.configJSON.Focus()
	}
}

func (m *Model) input(msg tea.Msg) tea.Cmd {
	var t *textinput.Model
	switch {
	case m.searching:
		t = &m.search
	case (m.page == edit || m.page == create) && m.field == 0:
		t = &m.name
	case (m.page == edit || m.page == create) && m.field == 2:
		t = &m.configJSON
	default:
		return nil
	}
	var cmd tea.Cmd
	*t, cmd = t.Update(msg)
	if m.searching {
		m.pos = 0
		m.filter(0)
	}
	return cmd
}

func (m *Model) open(page screen) {
	if m.page == dashboard {
		m.target = m.selected()
	}
	if page != create && m.target.ID == 0 {
		return
	}
	m.back, m.page = m.page, page
	m.scroll = 0
	m.note = ""
	if page == create {
		m.target = api.Machine{Input: api.Input{Status: statuses[0]}}
	}
	if page == edit || page == create {
		m.name.SetValue(clean(m.target.Name))
		m.name.CursorEnd()
		m.configJSON.SetValue(clean(m.target.Config))
		m.configJSON.CursorEnd()
		m.status = m.target.Status
		m.focus(0)
	}
}

func (m *Model) choose() {
	m.menu = false
	m.apply(m.choice)
	if err := theme.Save(m.config, m.skin); err != nil {
		m.note = "CONFIG: " + err.Error()
	}
}

func (m *Model) cycle(delta int) {
	for i, s := range statuses {
		if s == m.status {
			m.status = statuses[(i+delta+len(statuses))%len(statuses)]
			return
		}
	}
	m.status = statuses[0]
}

func (m *Model) key(v tea.KeyMsg) tea.Cmd {
	k := v.String()
	if k == "ctrl+c" || k == "f10" {
		m.stop()
		return tea.Quit
	}
	if k == "f5" {
		m.menu = !m.menu
		m.choice = m.skin
		return nil
	}
	if m.menu {
		switch k {
		case "up", "shift+tab":
			m.choice = (m.choice + len(theme.Names) - 1) % len(theme.Names)
		case "down", "tab":
			m.choice = (m.choice + 1) % len(theme.Names)
		case "enter", " ":
			m.choose()
		case "esc":
			m.menu = false
		}
		return nil
	}
	if k == "esc" && m.cancel != nil && (m.saving || (m.page == dashboard && !m.searching)) {
		m.stop()
		m.note = "Request cancelled"
		return nil
	}
	if m.saving || m.small() {
		return nil
	}
	if m.searching {
		switch k {
		case "esc", "enter":
			m.searching = false
			m.search.Blur()
			if k == "esc" {
				id := m.selected().ID
				m.search.Reset()
				m.filter(id)
			}
		default:
			return m.input(v)
		}
		return nil
	}
	if k == "f6" {
		return m.refresh()
	}
	switch m.page {
	case create, edit:
		switch k {
		case "esc":
			m.goBack()
		case "tab", "down":
			m.focus(m.field + 1)
		case "shift+tab", "up":
			m.focus(m.field - 1)
		case "f2", "enter":
			return m.submit()
		default:
			if m.field != 1 {
				return m.input(v)
			}
			switch k {
			case "left":
				m.cycle(-1)
			case "right", " ":
				m.cycle(1)
			}
		}
	case remove:
		switch k {
		case "y", "Y":
			return m.submit()
		case "esc", "n", "N":
			m.goBack()
		}
	case inspect:
		switch k {
		case "esc", "enter":
			m.page = dashboard
		case "f3":
			m.open(edit)
		case "f4":
			m.open(remove)
		case "down":
			m.scroll = min(m.scroll+1, m.maxScroll())
		case "up":
			m.scroll = max(0, m.scroll-1)
		}
	case dashboard:
		switch k {
		case "up":
			m.move(m.pos - 1)
		case "down":
			m.move(m.pos + 1)
		case "pgup":
			m.move(m.pos - m.height + 10)
		case "pgdown":
			m.move(m.pos + m.height - 10)
		case "home":
			m.move(0)
		case "end":
			m.move(len(m.rows) - 1)
		case "/", "ctrl+f":
			m.searching = true
			m.search.Focus()
		case "esc":
			id := m.selected().ID
			m.search.Reset()
			m.filter(id)
			m.note = ""
		case "enter":
			m.open(inspect)
		case "f2":
			m.open(create)
		case "f3":
			m.open(edit)
		case "f4":
			m.open(remove)
		}
	}
	return nil
}

func (m *Model) goBack() {
	m.page = m.back
	m.note = ""
	if m.page == inspect {
		m.syncDetail()
	}
}

func (m *Model) mouse(v tea.MouseMsg) tea.Cmd {
	if v.Action != tea.MouseActionPress {
		return nil
	}
	if v.Button == tea.MouseButtonLeft {
		if v.Y == 0 && v.X >= m.width-len(button) {
			return m.key(tea.KeyMsg{Type: tea.KeyF5})
		}
		if m.menu {
			if v.X >= m.width-menuWidth && v.Y >= 2 && v.Y <= 4 {
				m.choice = v.Y - 2
				m.choose()
			} else {
				m.menu = false
			}
			return nil
		}
		if m.small() || m.saving {
			return nil
		}
		if m.page == dashboard && v.Y == 3 {
			m.searching = true
			return m.search.Focus()
		}
		if m.page == remove && v.Y == (m.height-7)/2+5 {
			x := v.X - (m.width-56)/2
			switch {
			case x >= 2 && x < 12:
				return m.submit()
			case x >= 18 && x < 28:
				m.goBack()
			}
		}
		if m.page == dashboard && v.Y >= 5 && v.Y < m.height-5 {
			i := m.top + v.Y - 5
			if i < len(m.rows) {
				m.move(i)
				m.searching = false
				m.search.Blur()
			}
		}
		if (m.page == edit || m.page == create) && v.Y >= 6 && v.Y <= 10 && v.Y%2 == 0 {
			m.focus((v.Y - 6) / 2)
			if m.field == 1 {
				m.cycle(1)
			}
		}
	}
	if !m.menu && !m.saving && (m.page == dashboard || m.page == inspect) {
		if v.Button == tea.MouseButtonWheelUp {
			return m.key(tea.KeyMsg{Type: tea.KeyUp})
		}
		if v.Button == tea.MouseButtonWheelDown {
			return m.key(tea.KeyMsg{Type: tea.KeyDown})
		}
	}
	return nil
}
