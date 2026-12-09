package terraform

import (
	"strings"
	"testing"
)

func TestParsePlan(t *testing.T) {
	data := []byte(`{
		"format_version": "1.2",
		"terraform_version": "1.16.0",
		"resource_changes": [
			{
				"address": "google_storage_bucket.assets",
				"type": "google_storage_bucket",
				"name": "assets",
				"change": {"actions": ["create"], "before": null, "after": {"location": "US"}}
			},
			{
				"address": "google_cloud_run_v2_service.api",
				"module_address": "module.services",
				"provider_name": "registry.terraform.io/hashicorp/google",
				"type": "google_cloud_run_v2_service",
				"name": "api",
				"change": {"actions": ["update"], "before": {"memory": "512Mi", "token": "old"}, "after": {"memory": "1Gi", "token": "new"}, "before_sensitive": {"token": true}, "after_sensitive": {"token": true}, "after_unknown": {"endpoint": true}}
			},
			{
				"address": "google_secret_manager_secret.api_key",
				"type": "google_secret_manager_secret",
				"name": "api_key",
				"change": {"actions": ["delete", "create"], "before": {"replication": "automatic"}, "after": {"replication": "user_managed"}}
			}
		]
	}`)

	plan, err := ParsePlan(data)
	if err != nil {
		t.Fatalf("ParsePlan() error = %v", err)
	}

	if plan.FormatVersion != "1.2" || plan.TerraformVersion != "1.16.0" {
		t.Errorf("ParsePlan() versions = %q, %q", plan.FormatVersion, plan.TerraformVersion)
	}

	wantActions := []Action{ActionCreate, ActionUpdate, ActionReplace}
	if len(plan.ResourceChanges) != len(wantActions) {
		t.Fatalf("ParsePlan() returned %d resources, want %d", len(plan.ResourceChanges), len(wantActions))
	}

	for index, want := range wantActions {
		if got := plan.ResourceChanges[index].Action; got != want {
			t.Errorf("resource %d action = %q, want %q", index, got, want)
		}
	}

	if got := plan.ResourceChanges[1].Change.After["memory"]; got != "1Gi" {
		t.Errorf("updated memory = %v, want 1Gi", got)
	}
	if got := plan.ResourceChanges[1].ModuleAddress; got != "module.services" {
		t.Errorf("module address = %q, want module.services", got)
	}
	if got := plan.ResourceChanges[1].Change.AfterSensitive["token"]; got != true {
		t.Errorf("after sensitive token = %v, want true", got)
	}
}

func TestParsePlanRejectsInvalidJSON(t *testing.T) {
	_, err := ParsePlan([]byte(`{"resource_changes":`))
	if err == nil {
		t.Fatal("ParsePlan() error = nil, want invalid JSON error")
	}
	if !strings.Contains(err.Error(), "could not parse Terraform plan JSON") {
		t.Errorf("ParsePlan() error = %q, want parse context", err)
	}
}

func TestParsePlanRejectsUnsupportedAction(t *testing.T) {
	data := []byte(`{
		"resource_changes": [{
			"address": "google_storage_bucket.assets",
			"change": {"actions": ["read"]}
		}]
	}`)

	_, err := ParsePlan(data)
	if err == nil {
		t.Fatal("ParsePlan() error = nil, want unsupported action error")
	}
	if !strings.Contains(err.Error(), "resolve action for google_storage_bucket.assets") {
		t.Errorf("ParsePlan() error = %q, want resource address", err)
	}
}
