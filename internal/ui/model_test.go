package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
)

func testModel() Model {
	return Model{Plan: terraform.Plan{ResourceChanges: []terraform.ResourceChange{
		{Address: "aws_s3_bucket.assets", Name: "assets", Type: "aws_s3_bucket"},
		{Address: "aws_instance.web", Name: "web", Type: "aws_instance"},
		{Address: "google_storage_bucket.logs", Name: "logs", Type: "google_storage_bucket"},
	}}}
}

func TestFilteredResourcesMatchesNameTypeAndAddress(t *testing.T) {
	model := testModel()

	for query, wantName := range map[string]string{
		"WEB":       "web",
		"storage":   "logs",
		"s3_bucket": "assets",
	} {
		model.SearchQuery = query
		resources := model.filteredResources()
		if len(resources) != 1 || resources[0].Name != wantName {
			t.Errorf("query %q returned %#v; want %q", query, resources, wantName)
		}
	}
}

func TestSearchInputFiltersAndResetsCursor(t *testing.T) {
	model := testModel()
	model.Cursor = 2

	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Text: "/", Code: '/'}))
	model = updated.(Model)
	if !model.Searching {
		t.Fatal("search mode was not enabled")
	}

	updated, _ = model.Update(tea.KeyPressMsg(tea.Key{Text: "web", Code: 'w'}))
	model = updated.(Model)
	if model.SearchQuery != "web" || model.Cursor != 0 {
		t.Fatalf("search state = (%q, %d); want (web, 0)", model.SearchQuery, model.Cursor)
	}

	resource, ok := model.selectedResource()
	if !ok || resource.Name != "web" {
		t.Fatalf("selected resource = (%#v, %t); want web", resource, ok)
	}
}

func TestSearchEscapeClearsFilter(t *testing.T) {
	model := testModel()
	model.Searching = true
	model.SearchQuery = "web"
	model.Cursor = 1

	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape}))
	model = updated.(Model)
	if model.Searching || model.SearchQuery != "" || model.Cursor != 0 {
		t.Fatalf("search state = (%t, %q, %d); want (false, empty, 0)", model.Searching, model.SearchQuery, model.Cursor)
	}
}
