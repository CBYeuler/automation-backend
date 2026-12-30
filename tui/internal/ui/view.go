package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/CBYeuler/automation-backend/tui/internal/theme"
	"github.com/charmbracelet/x/ansi"
)

const (
	button    = "[ F5 THEME ]"
	menuWidth = 20
)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

func fit(s string, n int) string {
	n = max(0, n)
	s = ansi.Truncate(s, n, "")
	return s + strings.Repeat(" ", max(0, n-ansi.StringWidth(s)))
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return "--"
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

func (m *Model) small() bool { return m.width < 68 || m.height < 18 }

func (m *Model) View() string {
	w, h, s := m.width, m.height, m.styles
	if h <= 0 || w <= 0 {
		return ""
	}
	lines := make([]string, h)
	for i := range lines {
		lines[i] = s.Base.Render(fit("", w))
	}
	title := " AUTOMATION  /  MACHINE CONTROL"
	if w < 52 {
		title = " CONTROL"
	}
	lines[0] = s.Bar.Render(fit(title, w-len(button))) + s.Inverse.Render(button)
	if m.small() {
		if h > 1 {
			lines[h/2] = s.Bright.Render(fit(" Resize to 68 x 18   F10 Exit", w))
		}
	} else {
		state := "CONNECTING"
		switch {
		case m.listErr != nil && m.healthErr != nil:
			state = "OFFLINE"
		case m.listErr != nil:
			state = "DATA ERROR"
		case m.healthErr != nil:
			state = "HEALTH FAIL"
		case !m.checked.IsZero():
			state = "ONLINE"
		}
		last := "--:--:--"
		if !m.checked.IsZero() {
			last = m.checked.Format("15:04:05")
		}
		summary := fmt.Sprintf(" API %-11s  SYNC %s  UNITS %03d  RUN %03d  ERR %03d", state, last, len(m.items), m.count("Running"), m.count("Error"))
		lines[1] = s.Bright.Render(fit(summary, w))
		rule := s.Label.Render(strings.Repeat("─", w))
		lines[2], lines[h-3] = rule, rule
		var keys string
		switch m.page {
		case dashboard:
			keys = m.table(lines)
		case inspect:
			keys = m.detail(lines)
		case edit, create:
			keys = m.form(lines)
		case remove:
			keys = m.confirm(lines)
		}
		message := m.note
		if message == "" {
			message = "READY    F6 Refresh   F10 Exit"
		}
		if m.listErr != nil {
			message = "STALE DATA / " + m.listErr.Error()
		} else if m.healthErr != nil {
			message = "HEALTH / " + m.healthErr.Error()
		}
		if m.saving {
			message = "WRITING...   Esc Cancel request"
		}
		lines[h-2] = s.Base.Render(fit(" "+clean(message), w))
		lines[h-1] = s.Bar.Render(fit(" "+keys, w))
	}
	if m.menu {
		if !m.small() {
			lines[h-1] = s.Bar.Render(fit(" THEME    ↑↓ Select    Enter Apply    Esc Close    * Current", w))
		}
		menu := []string{"┌──────────────────┐"}
		for i, name := range theme.Names {
			mark := " "
			if i == m.skin {
				mark = "*"
			}
			pointer := " "
			if i == m.choice {
				pointer = ">"
			}
			menu = append(menu, "│"+pointer+mark+" "+fit(name, 14)+" │")
		}
		menu = append(menu, "└──────────────────┘")
		for i, line := range menu {
			if i+1 >= h {
				break
			}
			style := s.Bright
			if i == m.choice+1 {
				style = s.Inverse
			}
			lines[i+1] = fit(lines[i+1], w-menuWidth) + style.Render(fit(line, min(menuWidth, w)))
		}
	}
	for i := range lines {
		lines[i] = fit(lines[i], w)
	}
	return strings.Join(lines, "\n")
}

func (m *Model) count(status string) int {
	n := 0
	for _, v := range m.items {
		if v.Status == status {
			n++
		}
	}
	return n
}

func (m *Model) table(lines []string) string {
	w, h, s := m.width, m.height, m.styles
	n := 0
	if len(m.rows) > 0 {
		n = m.pos + 1
	}
	search := s.Base.Render(fit(clean(m.search.Value()), w-28))
	if m.searching {
		search = s.Base.Render(fit(m.search.View(), w-28))
	}
	lines[3] = s.Label.Render(" FIND > ") + search + s.Label.Render(fmt.Sprintf("  RECORD %5d/%5d ", n, len(m.rows)))
	row := func(id, name, status, runs, last string) string {
		return " " + fit(id, 7) + " " + fit(name, w-52) + "  " + fit(status, 10) + fmt.Sprintf("%9s", runs) + "   " + fit(last, 19)
	}
	lines[4] = s.Bar.Render(row("ID", "MACHINE", "STATUS", "RUNS", "LAST CYCLE / LOCAL"))
	for i := 5; i < h-5; i++ {
		idx := m.top + i - 5
		if idx >= len(m.rows) {
			break
		}
		v := m.rows[idx]
		style := s.Base
		name := clean(v.Name)
		if v.Status == "Error" {
			style = s.Bright
		}
		text := row(fmt.Sprint(v.ID), name, clean(v.Status), fmt.Sprint(v.Runs), stamp(v.Last))
		if idx == m.pos {
			style = s.Inverse
			text = ">" + text[1:]
		}
		lines[i] = style.Render(fit(text, w))
	}
	if len(m.rows) == 0 {
		msg := "No matches. Esc clears the filter."
		if len(m.items) == 0 {
			msg = "No machines. F2 creates a machine."
		}
		if m.checked.IsZero() {
			msg = "Waiting for machine data..."
		}
		lines[5] = s.Base.Render(fit(" "+msg, w))
	}
	lines[h-5] = s.Label.Render(strings.Repeat("─", w))
	if v := m.selected(); v.ID != 0 {
		lines[h-4] = s.Label.Render(" CONFIG   ") + s.Base.Render(fit(clean(v.Config), w-10))
	}
	if m.searching {
		return "TYPE TO FILTER    Enter Apply    Esc Clear    F10 Exit"
	}
	return "↑↓ Move  / Find  Enter View  F2 New  F3 Edit  F4 Delete  F10 Exit"
}

func (m *Model) form(lines []string) string {
	w, s := m.width, m.styles
	title := "CREATE MACHINE"
	if m.page == edit {
		title = fmt.Sprintf("EDIT MACHINE  /  #%d", m.target.ID)
	}
	lines[3] = s.Bar.Render(fit(" "+title, w))
	values := []string{m.name.View(), "< " + clean(m.status) + " >", m.configJSON.View()}
	for i, label := range []string{"NAME", "STATUS", "CONFIG JSON"} {
		y := 6 + 2*i
		value := values[i]
		style := s.Label
		if m.field == i {
			label = "> " + label
			style = s.Inverse
		}
		lines[y] = s.Base.Render("  ") + style.Render(fit(" "+label, 15)) + s.Base.Render("  ") + s.Base.Render(fit(value, w-19))
	}
	lines[12] = s.Label.Render(fit("  Status: ← → select     Configuration: single-line JSON text", w))
	return "Tab Next  Shift+Tab Prev  F2/Enter Save  Esc Cancel  F10 Exit"
}

func (m *Model) configLines() []string {
	return strings.Split(ansi.Hardwrap(clean(m.target.Config), max(1, m.width-4), true), "\n")
}
func (m *Model) maxScroll() int { return max(0, len(m.configLines())-max(1, m.height-15)) }

func (m *Model) detail(lines []string) string {
	v, s, w := m.target, m.styles, m.width
	lines[3] = s.Bar.Render(fit(fmt.Sprintf(" MACHINE #%d  /  %s", v.ID, clean(v.Name)), w))
	for i, pair := range [][2]string{{"STATE", fmt.Sprintf("%-12s  RUNS %d", clean(v.Status), v.Runs)}, {"LAST CYCLE", stamp(v.Last)}, {"CREATED", stamp(v.CreatedAt)}, {"UPDATED", stamp(v.UpdatedAt)}} {
		lines[5+i] = s.Label.Render(fit("  "+pair[0], 17)) + s.Bright.Render(fit(pair[1], w-17))
	}
	lines[10] = s.Label.Render(fit("  CONFIGURATION  /  JSON", w))
	cfg := m.configLines()
	start := min(m.scroll, max(0, len(cfg)-(m.height-15)))
	for i := 0; i < m.height-15 && start+i < len(cfg); i++ {
		lines[11+i] = s.Base.Render(fit("  "+cfg[start+i], w))
	}
	return "↑↓ Scroll   F3 Edit   F4 Delete   Esc List   F10 Exit"
}

func (m *Model) confirm(lines []string) string {
	s := m.styles
	x := (m.width - 56) / 2
	y := (m.height - 7) / 2
	for i, text := range []string{" CONFIRM DELETION", "", fmt.Sprintf(" #%d  %s", m.target.ID, clean(m.target.Name)), " Remove this machine from the system?", "", " [Y] DELETE      [N] CANCEL"} {
		style := s.Base
		if i == 0 {
			style = s.Inverse
		}
		lines[y+i] = s.Base.Render(strings.Repeat(" ", x)) + s.Label.Render("│") + style.Render(fit(text, 54)) + s.Label.Render("│") + s.Base.Render(strings.Repeat(" ", m.width-x-56))
	}
	for i, b := range []string{"┌┐", "└┘"} {
		edge := []rune(b)
		lines[y-1+7*i] = s.Label.Render(fit(strings.Repeat(" ", x)+string(edge[0])+strings.Repeat("─", 54)+string(edge[1]), m.width))
	}
	return "Y Confirm deletion   N/Esc Cancel   F10 Exit"
}
