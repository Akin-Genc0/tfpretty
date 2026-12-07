package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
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

func renderChangeSummary(counts CountChange) string {
	return fmt.Sprintf(
		"%s  %s  %s  %s",
		createStyle.Render(fmt.Sprintf("+  %d create", counts.CountCreate)),
		updateStyle.Render(fmt.Sprintf("~  %d update", counts.CountUpdate)),
		deleteStyle.Render(fmt.Sprintf("-  %d delete", counts.CountDelete)),
		replaceStyle.Render(fmt.Sprintf("+/-  %d replace", counts.CountReplace)),
	)
}

func listResources(plan terraform.Plan, cursor int) string {
	output := "ACTION  NAME                             TYPE\n"
	output += "───────────────────────────────────────────────────────────────\n"

	const visibleResources = 6
	if len(plan.ResourceChanges) == 0 {
		return output + "No resources match your search.\n"
	}

	start := 0
	if cursor >= visibleResources {
		start = cursor - visibleResources + 1
	}

	end := start + visibleResources
	if end > len(plan.ResourceChanges) {
		end = len(plan.ResourceChanges)
	}

	if start > 0 {
		output += fmt.Sprintf("... %d more above\n", start)
	}

	for index := start; index < end; index++ {
		resource := plan.ResourceChanges[index]
		row := fmt.Sprintf("%-3s     %-32s %s", renderActionSymbol(resource.Action), resource.Name, resource.Type)

		if index == cursor {
			output += selectedStyle.Render(row) + "\n"
		} else {
			output += row + "\n"
		}
	}

	if end < len(plan.ResourceChanges) {
		output += fmt.Sprintf("... %d more below\n", len(plan.ResourceChanges)-end)
	}

	return output
}

func renderSearch(m Model) string {
	query := m.SearchQuery
	if m.Searching {
		query += "_"
	}

	status := ""
	if query != "" {
		status = fmt.Sprintf("Search: %s", query)
	}
	if m.ActionFilter != "" {
		if status != "" {
			status += "    "
		}
		status += "Filter: " + string(m.ActionFilter)
	}
	if status != "" {
		status += "\n"
	}
	return status
}

func renderPlanScreen(m Model) tea.View {
	filteredPlan := m.Plan
	filteredPlan.ResourceChanges = m.filteredResources()
	footer := "↑↓ navigate       / search       f filter       enter details       ? help       q quit"
	if m.Searching {
		footer = "type to search       enter apply       esc clear       ctrl+c quit"
	}

	content := fmt.Sprintf(
		"%s\n\n%s%s\n%s",
		renderChangeSummary(countChanges(m.Plan)),
		renderSearch(m),
		listResources(filteredPlan, m.Cursor),
		renderFooter(footer),
	)
	return tea.NewView(content)
}
