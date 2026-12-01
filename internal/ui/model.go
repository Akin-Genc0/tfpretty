package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
)

type Screen int

const (
	PlanScreen Screen = iota
	DetailScreen
	Help
	Diff
)

type Model struct {
	Plan        terraform.Plan
	Cursor      int
	Screen      Screen
	SearchQuery string
	Searching   bool
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) filteredResources() []terraform.ResourceChange {
	query := strings.ToLower(m.SearchQuery)
	resources := make([]terraform.ResourceChange, 0, len(m.Plan.ResourceChanges))

	for _, resource := range m.Plan.ResourceChanges {
		if query == "" || strings.Contains(strings.ToLower(resource.Name), query) ||
			strings.Contains(strings.ToLower(resource.Type), query) ||
			strings.Contains(strings.ToLower(resource.Address), query) {
			resources = append(resources, resource)
		}
	}

	return resources
}

func (m Model) selectedResource() (terraform.ResourceChange, bool) {
	resources := m.filteredResources()
	if m.Cursor < 0 || m.Cursor >= len(resources) {
		return terraform.ResourceChange{}, false
	}

	return resources[m.Cursor], true
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		if m.Searching {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "enter":
				m.Searching = false
				return m, nil
			case "esc":
				m.SearchQuery = ""
				m.Searching = false
				m.Cursor = 0
				return m, nil
			case "backspace":
				if len(m.SearchQuery) > 0 {
					m.SearchQuery = m.SearchQuery[:len(m.SearchQuery)-1]
					m.Cursor = 0
				}
				return m, nil
			}

			if text := msg.Key().Text; text != "" {
				m.SearchQuery += text
				m.Cursor = 0
			}
			return m, nil
		}

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "/":
			if m.Screen == PlanScreen {
				m.Searching = true
			}
			return m, nil

		case "up":
			if m.Screen == DetailScreen {
				return m, nil
			}
			if m.Cursor > 0 {
				m.Cursor--
			}

		case "down":
			if m.Screen == DetailScreen {
				return m, nil
			}
			if m.Cursor < len(m.filteredResources())-1 {
				m.Cursor++
			}

		case "esc":
			m.Screen = PlanScreen
			return m, tea.ClearScreen

		case "?":
			m.Screen = Help
			return m, tea.ClearScreen

		case "r":
			m.Screen = Diff
			return m, tea.ClearScreen

		case "enter":
			if m.Screen == PlanScreen {
				if _, ok := m.selectedResource(); ok {
					m.Screen = DetailScreen
					return m, tea.ClearScreen
				}
			}
		}

	}

	return m, nil
}
