package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
)

type CountChange struct {
	CountCreate  int
	CountUpdate  int
	CountDelete  int
	CountReplace int
}

func countChanges(plan terraform.Plan) CountChange {
	counts := CountChange{}

	for _, resource := range plan.ResourceChanges {
		switch resource.Action {
		case terraform.ActionCreate:
			counts.CountCreate++
		case terraform.ActionUpdate:
			counts.CountUpdate++
		case terraform.ActionDelete:
			counts.CountDelete++
		case terraform.ActionReplace:
			counts.CountReplace++
		}
	}

	return counts
}

func renderMetric(label string, value int, accent string, icon string) string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(accent)).Bold(true)
	if accent == "#B0B0B0" || accent == "#9C9C9C" {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(accent)).Bold(true)
	}

	return fmt.Sprintf("%s %s %s",
		style.Render(icon),
		style.Render(strings.ToUpper(label)),
		style.Render(fmt.Sprintf("%d", value)),
	)
}

func renderChangeSummary(counts CountChange) string {
	total := counts.CountCreate + counts.CountUpdate + counts.CountDelete + counts.CountReplace
	panel := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#3C3C3C")).
		Padding(0, 1).
		MarginBottom(0)

	content := fmt.Sprintf(
		"%s %s %s %s %s",
		renderMetric("Creates", counts.CountCreate, "#78C850", "＋"),
		renderMetric("Updates", counts.CountUpdate, "#6BA8FF", "↻"),
		renderMetric("Deletes", counts.CountDelete, "#EF6A67", "−"),
		renderMetric("Replaces", counts.CountReplace, "#AA7CFF", "⇄"),
		renderMetric("Total", total, "#A0A0A0", ""),
	)

	return panel.Render(content)
}

func listResources(resources []terraform.ResourceChange, cursor int) string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render("Resources"))
	b.WriteString("\n")
	b.WriteString("ACTION  NAME                             TYPE\n")
	b.WriteString("───────────────────────────────────────────────────────────────\n")
	if len(resources) == 0 {
		b.WriteString("No resources match your search.\n")
		return resourcePanelStyle.Render(b.String())
	}

	const visibleResources = 6
	start := 0
	if cursor >= visibleResources {
		start = cursor - visibleResources + 1
	}

	end := start + visibleResources
	if end > len(resources) {
		end = len(resources)
	}

	if start > 0 {
		b.WriteString(fmt.Sprintf("... %d more above\n", start))
	}

	for index := start; index < end; index++ {
		resource := resources[index]
		row := fmt.Sprintf("%-3s     %-32s %s", renderActionSymbol(resource.Action), resource.Name, resource.Type)

		if index == cursor {
			b.WriteString(selectedStyle.Render(row))
		} else {
			b.WriteString(row)
		}
		b.WriteString("\n")
	}

	if end < len(resources) {
		b.WriteString(fmt.Sprintf("... %d more below\n", len(resources)-end))
	}

	return resourcePanelStyle.Render(b.String())
}

func renderSearch(m Model) string {
	query := m.SearchQuery
	if m.Searching {
		query += "_"
	}

	return fmt.Sprintf("Search: %s", query)
}

func renderPlanScreen(m Model) tea.View {
	header := dashboardHeaderStyle.Render("Terraform Plan Dashboard")
	footer := "↑↓ navigate       / search       enter details       ? help       q quit"
	if m.Searching {
		footer = "type to search       enter apply       esc clear       ctrl+c quit"
	}
	content := fmt.Sprintf(
		"%s\n%s\n%s\n%s\n%s",
		header,
		renderChangeSummary(countChanges(m.Plan)),
		renderSearch(m),
		listResources(m.filteredResources(), m.Cursor),
		renderFooter(footer),
	)

	return tea.NewView(content)
}
