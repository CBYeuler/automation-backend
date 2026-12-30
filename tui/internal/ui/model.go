package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/CBYeuler/automation-backend/tui/internal/api"
	"github.com/CBYeuler/automation-backend/tui/internal/theme"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	dashboard screen = iota
	inspect
	create
	edit
	remove
)

var statuses = []string{"Offline", "Idle", "Running", "Error"}

type Model struct {
	ctx           context.Context
	client        *api.Client
	config        string
	width, height int
	skin          int
	styles        theme.Styles
	menu          bool
	choice        int

	page, back               screen
	items, rows              []api.Machine
	pos, top, scroll         int
	target                   api.Machine
	search, name, configJSON textinput.Model
	searching                bool
	field                    int
	status                   string
	note                     string

	generation         int
	cancel             context.CancelFunc
	saving             bool
	checked            time.Time
	healthErr, listErr error
}

func New(ctx context.Context, c *api.Client, path string) *Model {
	skin, err := theme.Load(path)
	m := &Model{ctx: ctx, client: c, config: path, width: 80, height: 24, search: textinput.New(), name: textinput.New(), configJSON: textinput.New()}
	if err != nil {
		m.note = "CONFIG: " + err.Error()
	}
	for _, t := range []*textinput.Model{&m.search, &m.name, &m.configJSON} {
		t.Prompt = ""
	}
	m.apply(skin)
	m.resize()
	return m
}

func (m *Model) apply(i int) {
	m.skin = i
	m.styles = theme.New(i)
	for _, t := range []*textinput.Model{&m.search, &m.name, &m.configJSON} {
		m.styles.Input(t)
	}
}

func (m *Model) resize() {
	m.name.Width = max(1, m.width-23)
	m.configJSON.Width = m.name.Width
	m.search.Width = max(1, m.width-30)
	for _, t := range []*textinput.Model{&m.search, &m.name, &m.configJSON} {
		t.SetCursor(t.Position())
	}
	m.move(m.pos)
}

func (m *Model) move(pos int) {
	m.pos = max(0, min(pos, len(m.rows)-1))
	n := max(1, m.height-10)
	m.top = max(0, min(m.top, m.pos, len(m.rows)-n))
	if m.pos >= m.top+n {
		m.top = m.pos - n + 1
	}
}

func (m *Model) selected() api.Machine {
	if len(m.rows) == 0 {
		return api.Machine{}
	}
	return m.rows[m.pos]
}

func (m *Model) filter(id uint) {
	query := strings.ToLower(strings.TrimSpace(m.search.Value()))
	m.rows = nil
	for _, v := range m.items {
		if strings.Contains(strings.ToLower(fmt.Sprint(v.ID, " ", v.Name, " ", v.Status)), query) {
			if v.ID == id {
				m.pos = len(m.rows)
			}
			m.rows = append(m.rows, v)
		}
	}
	m.move(m.pos)
}

// Commands capture immutable request data. A cancelled generation may still
// deliver a response, which must never replace a newer snapshot or form.
type tick time.Time
type snapshot struct {
	gen          int
	items        []api.Machine
	list, health error
}
type result struct {
	gen  int
	item api.Machine
	err  error
}

func timer() tea.Cmd { return tea.Tick(3*time.Second, func(t time.Time) tea.Msg { return tick(t) }) }

func (m *Model) Init() tea.Cmd { return tea.Batch(timer(), m.refresh()) }

func (m *Model) stop() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.generation++
	m.saving = false
}

func (m *Model) begin() context.Context {
	m.stop()
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	return ctx
}

func (m *Model) refresh() tea.Cmd {
	if m.saving {
		return nil
	}
	ctx := m.begin()
	c, gen := m.client, m.generation
	return func() tea.Msg {
		health := make(chan error, 1)
		go func() { health <- c.Health(ctx) }()
		items, err := c.List(ctx)
		return snapshot{gen, items, err, <-health}
	}
}

func (m *Model) submit() tea.Cmd {
	in := api.Input{Name: strings.TrimSpace(m.name.Value()), Status: m.status, Config: m.configJSON.Value()}
	if m.page != remove && in.Name == "" {
		m.note = "ERROR: Name is required"
		return nil
	}
	// Do not overwrite a simulator transition when only metadata changed.
	if m.page == edit && in.Status == m.target.Status {
		in.Status = ""
	}
	// Single-line editors flatten whitespace. Preserve unedited API values.
	if m.page == edit {
		if m.configJSON.Value() == clean(m.target.Config) {
			in.Config = m.target.Config
		}
		if m.name.Value() == clean(m.target.Name) {
			in.Name = m.target.Name
		}
	}
	ctx := m.begin()
	m.saving = true
	m.note = ""
	c, gen, op, id := m.client, m.generation, m.page, m.target.ID
	return func() tea.Msg {
		r := result{gen: gen}
		switch op {
		case create:
			r.item, r.err = c.Create(ctx, in)
		case edit:
			r.item, r.err = c.Update(ctx, id, in)
		case remove:
			r.err = c.Delete(ctx, id)
		}
		return r
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		m.resize()
	case tick:
		if m.cancel == nil {
			return m, tea.Batch(timer(), m.refresh())
		}
		return m, timer()
	case snapshot:
		if v.gen != m.generation {
			return m, nil
		}
		m.stop()
		m.listErr, m.healthErr = v.list, v.health
		if v.list == nil {
			id := m.selected().ID
			m.items = v.items
			m.filter(id)
			m.checked = time.Now()
			if m.page == inspect {
				m.syncDetail()
			}
		}
	case result:
		if v.gen != m.generation {
			return m, nil
		}
		m.stop()
		if v.err != nil {
			m.note = "ERROR: " + v.err.Error()
			return m, nil
		}
		id := m.target.ID
		if m.page == create {
			m.search.Reset()
			m.items = append(m.items, v.item)
			id = v.item.ID
		} else {
			for i, item := range m.items {
				if item.ID == id {
					if m.page == remove {
						m.items = append(m.items[:i], m.items[i+1:]...)
					} else {
						m.items[i] = v.item
					}
					break
				}
			}
		}
		m.note = fmt.Sprintf("Machine #%d saved", id)
		if m.page == remove {
			m.note = fmt.Sprintf("Machine #%d deleted", id)
		}
		m.page = dashboard
		m.filter(id)
		return m, m.refresh()
	case tea.MouseMsg:
		return m, m.mouse(v)
	case tea.KeyMsg:
		return m, m.key(v)
	default:
		return m, m.input(msg)
	}
	return m, nil
}

func (m *Model) syncDetail() {
	for _, v := range m.items {
		if v.ID == m.target.ID {
			m.target = v
			return
		}
	}
	m.page = dashboard
	m.note = "Machine no longer available"
}
