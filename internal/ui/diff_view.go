package ui

import (
	"encoding/json"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
)

func rawResource(resource terraform.ResourceChange) string {
	resource.Change.Before = redactSensitive(resource.Change.Before, resource.Change.BeforeSensitive)
	resource.Change.After = redactSensitive(resource.Change.After, resource.Change.AfterSensitive)
	b, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return fmt.Sprintf("%#v", resource)
	}
	return string(b)
}

func redactSensitive(values, sensitive map[string]any) map[string]any {
	redacted, _ := redactValue(values, sensitive).(map[string]any)
	return redacted
}

func redactValue(value, sensitive any) any {
	if isSensitive(sensitive) {
		return "(sensitive)"
	}

	switch values := value.(type) {
	case map[string]any:
		redacted := make(map[string]any, len(values))
		sensitiveValues, _ := sensitive.(map[string]any)
		for key, nestedValue := range values {
			redacted[key] = redactValue(nestedValue, sensitiveValues[key])
		}
		return redacted
	case []any:
		redacted := make([]any, len(values))
		sensitiveValues, _ := sensitive.([]any)
		for index, nestedValue := range values {
			var nestedSensitive any
			if index < len(sensitiveValues) {
				nestedSensitive = sensitiveValues[index]
			}
			redacted[index] = redactValue(nestedValue, nestedSensitive)
		}
		return redacted
	default:
		return value
	}
}

func renderDiffScreen(m Model) tea.View {
	resource, ok := m.selectedResource()
	if !ok {
		return tea.NewView("No resource selected.")
	}

	content := fmt.Sprintf(
		"%s\n%s\n%s\n\n%s\n%s",
		titleStyle.Render("Resource: "+resource.Name),
		sectionStyle.Render("Raw Terraform Resource"),
		"──────────────────────────────────────────────────────────────",
		valueStyle.Render(rawResource(resource)),
		footerStyle.Render(renderFooter("esc back       ? help       q quit")),
	)

	return tea.NewView(content)
}
