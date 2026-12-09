package terraform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadPlanReturnsJSONArtifact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.json")
	want := []byte(`{"format_version":"1.2","resource_changes":[]}`)
	if err := os.WriteFile(path, want, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := ReadPlan(path)
	if err != nil {
		t.Fatalf("ReadPlan() error = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("ReadPlan() = %s, want %s", got, want)
	}
}

func TestRunPlanRejectsOutputOption(t *testing.T) {
	for _, arg := range []string{"-out", "-out=custom.tfplan"} {
		_, err := RunPlan(arg)
		if err == nil {
			t.Errorf("RunPlan(%q) error = nil, want error", arg)
			continue
		}
		if !strings.Contains(err.Error(), "tfpretty manages its temporary plan file") {
			t.Errorf("RunPlan(%q) error = %q, want output option guidance", arg, err)
		}
	}
}
