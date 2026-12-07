package ui

import (
	"strings"
	"testing"

	"github.com/Akin-Genc0/tfpretty/internal/terraform"
)

func TestResourceDataShowsOnlyChangedAttributes(t *testing.T) {
	resource := terraform.ResourceChange{
		Action: terraform.ActionUpdate,
		Change: terraform.Change{
			Before: map[string]any{"unchanged": "same", "memory": "512Mi", "removed": true},
			After:  map[string]any{"unchanged": "same", "memory": "1Gi", "added": true},
		},
	}

	content := resourceData(resource)
	for _, want := range []string{"added", "memory", "removed", "3 attributes changed"} {
		if !strings.Contains(content, want) {
			t.Errorf("resource data did not contain %q:\n%s", want, content)
		}
	}
	if strings.Contains(content, "unchanged") {
		t.Errorf("resource data included unchanged attribute:\n%s", content)
	}
}

func TestResourceDataRedactsNestedSensitiveValues(t *testing.T) {
	resource := terraform.ResourceChange{
		Action: terraform.ActionCreate,
		Change: terraform.Change{
			After:          map[string]any{"settings": map[string]any{"password": "secret"}},
			AfterSensitive: map[string]any{"settings": map[string]any{"password": true}},
		},
	}

	content := resourceData(resource)
	if strings.Contains(content, "secret") || !strings.Contains(content, "(sensitive)") {
		t.Errorf("resource data did not redact nested sensitive value:\n%s", content)
	}
}

func TestRawResourceRedactsSensitiveValues(t *testing.T) {
	resource := terraform.ResourceChange{
		Change: terraform.Change{
			After:          map[string]any{"token": "secret"},
			AfterSensitive: map[string]any{"token": true},
		},
	}

	content := rawResource(resource)
	if strings.Contains(content, "secret") || !strings.Contains(content, "(sensitive)") {
		t.Errorf("raw resource did not redact sensitive value:\n%s", content)
	}
}
