package ui

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
)

func resourceData(resource terraform.ResourceChange) string {
	var content strings.Builder
	switch resource.Action {
	case terraform.ActionCreate:
		for _, attribute := range sortedKeys(resource.Change.After) {
			content.WriteString(fmt.Sprintf("+  %-38s %v\n", attribute, displayValue(resource.Change.After[attribute], resource.Change.AfterSensitive[attribute], resource.Change.AfterUnknown[attribute])))
		}
	case terraform.ActionDelete:
		for _, attribute := range sortedKeys(resource.Change.Before) {
			content.WriteString(fmt.Sprintf("-  %-38s %v\n", attribute, displayValue(resource.Change.Before[attribute], resource.Change.BeforeSensitive[attribute], nil)))
		}

	default:
		content.WriteString("Changes\n")
		content.WriteString("───────────────────────────────────────────────────────────\n\n")
		content.WriteString("    ATTRIBUTE              BEFORE              AFTER\n\n")

		attributes := changedAttributes(resource.Change)
		changed := 0
		for _, attribute := range attributes {
			before, beforeExists := resource.Change.Before[attribute]
			after, afterExists := resource.Change.After[attribute]
			switch {
			case !beforeExists:
				content.WriteString(fmt.Sprintf("+  %-38s %v\n", attribute, displayValue(after, resource.Change.AfterSensitive[attribute], resource.Change.AfterUnknown[attribute])))
			case !afterExists:
				content.WriteString(fmt.Sprintf("-  %-38s %v\n", attribute, displayValue(before, resource.Change.BeforeSensitive[attribute], nil)))
			default:
				content.WriteString(formatChange(attribute, displayValue(before, resource.Change.BeforeSensitive[attribute], nil), displayValue(after, resource.Change.AfterSensitive[attribute], resource.Change.AfterUnknown[attribute])))
			}
			changed++
		}

		content.WriteString(fmt.Sprintf("\n%d attributes changed\n", changed))
	}

	return content.String()
}

func formatChange(attribute string, before, after any) string {
	return fmt.Sprintf("~  %-22s %-18v ->  %v\n", attribute, before, after)
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func changedAttributes(change terraform.Change) []string {
	attributes := make(map[string]struct{}, len(change.Before)+len(change.After))
	for attribute, before := range change.Before {
		after, exists := change.After[attribute]
		if !exists || !reflect.DeepEqual(before, after) || isUnknown(change.AfterUnknown[attribute]) {
			attributes[attribute] = struct{}{}
		}
	}
	for attribute := range change.After {
		if _, exists := change.Before[attribute]; !exists {
			attributes[attribute] = struct{}{}
		}
	}

	keys := make([]string, 0, len(attributes))
	for attribute := range attributes {
		keys = append(keys, attribute)
	}
	sort.Strings(keys)
	return keys
}

func displayValue(value, sensitive, unknown any) any {
	if isSensitive(sensitive) {
		return "(sensitive)"
	}
	if isUnknown(unknown) {
		return "(known after apply)"
	}
	return redactValue(value, sensitive)
}

func isSensitive(value any) bool {
	sensitive, ok := value.(bool)
	return ok && sensitive
}

func isUnknown(value any) bool {
	unknown, ok := value.(bool)
	return ok && unknown
}

func renderDetailScreen(m Model) tea.View {
	resource, ok := m.selectedResource()
	if !ok {
		return tea.NewView("No resource selected.")
	}

	header := fmt.Sprintf(
		"%s  %s\n%s  %s\n",
		titleStyle.Render("Name"),
		valueStyle.Render(resource.Name),
		titleStyle.Render("Type"),
		valueStyle.Render(resource.Type),
	)

	actionText := fmt.Sprintf("%s  %s", renderActionSymbol(resource.Action), strings.ToUpper(string(resource.Action)))
	body := fmt.Sprintf(
		"%s\n\n%s\n%s\n\n%s",
		header,
		sectionStyle.Render("Change"),
		actionText,
		resourceData(resource),
	)

	content := fmt.Sprintf("%s%s", body, footerStyle.Render(renderFooter("esc back       r raw       ? help       q quit")))
	return tea.NewView(content)
}
