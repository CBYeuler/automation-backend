// Package theme owns terminal styling and the user's local preference.
package theme

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	lip "github.com/charmbracelet/lipgloss"
)

var Names = []string{"IBM Green", "Amber CRT", "DOS Blue"}

type Styles struct {
	Base, Label, Bright, Inverse, Bar lip.Style
}

func New(index int) Styles {
	palette := [][4]string{
		{"#030904", "#71ED89", "#3BBE65", "#BEFFBA"},
		{"#100A02", "#FFB53D", "#D88A27", "#FFE697"},
		{"#0000A8", "#55FFFF", "#55DDFF", "#FFFFFF"},
	}[index]
	bg, fg, dim, hi := lip.Color(palette[0]), lip.Color(palette[1]), lip.Color(palette[2]), lip.Color(palette[3])
	base := lip.NewStyle().Background(bg).Foreground(fg)
	return Styles{
		Base:    base,
		Label:   base.Foreground(dim),
		Bright:  base.Foreground(hi).Bold(true),
		Inverse: base.Background(hi).Foreground(bg).Bold(true),
		Bar:     base.Background(fg).Foreground(bg),
	}
}

func (s Styles) Input(t *textinput.Model) {
	t.TextStyle = s.Base
	t.PromptStyle = s.Label
	t.PlaceholderStyle = s.Label
	t.Cursor.Style = s.Bright
	t.Cursor.TextStyle = s.Base
	t.Cursor.SetMode(cursor.CursorStatic)
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "automation-backend", "theme"), nil
}

func Load(path string) (int, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	for i, name := range Names {
		if strings.TrimSpace(string(b)) == name {
			return i, nil
		}
	}
	return 0, err
}

func Save(path string, index int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(Names[index]+"\n"), 0600)
}
