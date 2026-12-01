package cmd

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
	"github.com/Akin-Genc0/tfpretty/internal/ui"
	"github.com/spf13/cobra"
)

var previewCmd = &cobra.Command{
	Use:   "preview",
	Short: "Preview the tfpretty terminal interface with sample data",
	RunE: func(cmd *cobra.Command, args []string) error {
		stop := make(chan struct{})
		go spin(stop)
		time.Sleep(1200 * time.Millisecond)
		close(stop)

		program := tea.NewProgram(ui.Model{
			Plan:   samplePlan(),
			Screen: ui.PlanScreen,
			Cursor: 0,
		})

		_, err := program.Run()
		return err
	},
}

func init() {
	rootCmd.AddCommand(previewCmd)
}

func samplePlan() terraform.Plan {
	return terraform.Plan{
		ResourceChanges: []terraform.ResourceChange{
			{
				Address: "google_cloud_run_v2_service.api",
				Type:    "google_cloud_run_v2_service",
				Name:    "api",
				Action:  terraform.ActionUpdate,
				Change: terraform.Change{
					Before: map[string]any{"memory": "512Mi", "min_instances": 0, "timeout": "30s"},
					After:  map[string]any{"memory": "1Gi", "min_instances": 1, "timeout": "60s"},
				},
			},
			{Address: "google_storage_bucket.assets", Type: "google_storage_bucket", Name: "assets", Action: terraform.ActionCreate, Change: terraform.Change{After: map[string]any{"storage_class": "STANDARD", "uniform_access": true}}},
			{Address: "google_service_account.worker", Type: "google_service_account", Name: "worker", Action: terraform.ActionCreate, Change: terraform.Change{After: map[string]any{"account_id": "worker"}}},
			{Address: "google_compute_network.private", Type: "google_compute_network", Name: "private", Action: terraform.ActionUpdate, Change: terraform.Change{Before: map[string]any{"auto_create_subnetworks": true}, After: map[string]any{"auto_create_subnetworks": false}}},
			{Address: "google_pubsub_topic.events", Type: "google_pubsub_topic", Name: "events", Action: terraform.ActionCreate, Change: terraform.Change{After: map[string]any{"name": "events"}}},
			{Address: "google_secret_manager_secret.api_key", Type: "google_secret_manager_secret", Name: "api_key", Action: terraform.ActionReplace, Change: terraform.Change{Before: map[string]any{"replication": "automatic"}, After: map[string]any{"replication": "user_managed"}}},
			{Address: "google_logging_project_sink.audit", Type: "google_logging_project_sink", Name: "audit", Action: terraform.ActionDelete, Change: terraform.Change{Before: map[string]any{"name": "audit"}}},
		},
	}
}
