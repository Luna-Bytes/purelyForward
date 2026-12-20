package main

import (
	"fmt"
	"log"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Luna-Bytes/purelyForward/internal/config"
	"github.com/Luna-Bytes/purelyForward/internal/core"
)

func main() {
	defaultPath, err := config.DefaultPath()
	if err != nil {
		panic(err)
	}

	cfg, err := config.Load(defaultPath)

	if err != nil {
		panic(err)
	}
	p := tea.NewProgram(initialModel(cfg.Domains, cfg.APIToken, cfg.ForwardEmail))
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}

type step int

const (
	stepPrefix step = iota
	stepDomain
	stepCreating
	stepDone
)

type createdMsg struct{ err error }

func createCmd(token, domain, prefix, forward string) tea.Cmd {
	return func() tea.Msg {
		return createdMsg{err: core.CreateNewRoute(token, domain, prefix, forward)}
	}
}

type model struct {
	step         step
	prefix       textinput.Model
	cursor       int
	domain       string
	err          error
	domains      []string
	forwardEmail string
	ApiToken     string
}

func initialModel(domains []string, ApiToken, forwardEmail string) model {
	ti := textinput.New()
	ti.Placeholder = "Enter prefix"
	ti.SetVirtualCursor(false)
	ti.Focus()
	return model{prefix: ti, step: stepPrefix, domains: domains, ApiToken: ApiToken, forwardEmail: forwardEmail}
}

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Only ctrl+c is global; esc is per-step
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.step {
	case stepPrefix:
		if k, ok := msg.(tea.KeyPressMsg); ok {
			switch k.String() {
			case "esc":
				return m, tea.Quit
			case "enter":
				if m.prefix.Value() != "" {
					m.step = stepDomain
				}
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.prefix, cmd = m.prefix.Update(msg)
		return m, cmd

	case stepDomain:
		if k, ok := msg.(tea.KeyPressMsg); ok {
			switch k.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.domains)-1 {
					m.cursor++
				}
			case "enter":
				m.domain = m.domains[m.cursor]
				m.step = stepCreating
				return m, createCmd(m.ApiToken, m.domain, m.prefix.Value(), m.forwardEmail)
			case "esc":
				m.step = stepPrefix
			}
		}
		return m, nil

	case stepCreating:
		if r, ok := msg.(createdMsg); ok {
			m.err = r.err
			m.step = stepDone
		}
		return m, nil

	case stepDone:
		if _, ok := msg.(tea.KeyPressMsg); ok {
			return m, tea.Quit
		}
		return m, nil
	}
	return m, nil
}

func (m model) View() tea.View {
	var body string
	var cursor *tea.Cursor

	switch m.step {
	case stepCreating:
		body = "Creating Alias..."

	case stepPrefix:
		body = lipgloss.JoinVertical(lipgloss.Left,
			m.headerView(), m.prefix.View(), m.footerView())
		if c := m.prefix.Cursor(); c != nil {
			c.Y += lipgloss.Height(m.headerView())
			cursor = c
		}

	case stepDomain:
		s := "Choose the domain:\n\n"
		for i, d := range m.domains {
			mark := "[ ] "
			if i == m.cursor {
				mark = "[x] "
			}
			s += mark + d + "\n"
		}
		body = lipgloss.JoinVertical(lipgloss.Left,
			m.headerView(), s, "(↑/↓ move, enter select, esc back)")

	case stepDone:
		if m.err != nil {
			body = fmt.Sprintf("Failed: %v\n\n(any key to quit)", m.err)
		} else {
			body = fmt.Sprintf("Created alias: %s@%s → %s\n\n(any key to quit)",
				m.prefix.Value(), m.domain, m.forwardEmail)
		}
	}

	v := tea.NewView(body)
	v.Cursor = cursor // nil hides the cursor on non-input steps
	return v
}

func (m model) headerView() string { return "Create new Mail Alias\n" }
func (m model) footerView() string { return "\n(esc to quit)" }
