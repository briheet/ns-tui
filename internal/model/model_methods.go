// Also the base model implements the tea.Model interface for functionaing via the bubble tea library.
// Those 3 methods are Init(), Update(), Cmd()

package model

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Init() tea.Cmd {
	return tea.ClearScreen
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, tea.ClearScreen
}

func (m Model) View() string {
	return ""
}
