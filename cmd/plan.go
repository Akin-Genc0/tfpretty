package cmd

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Akin-Genc0/tfpretty/internal/terraform"
	"github.com/Akin-Genc0/tfpretty/internal/ui"
	"github.com/spf13/cobra"
)

// spin shows a simple loading animation until stop is closed.
func spin(stop <-chan struct{}) {
	frames := []string{"/", "-", "\\", "|"}
	for i := 0; ; i++ {
		select {
		case <-stop:
			fmt.Print("\r  \r")
			return
		default:
			fmt.Printf("\r%s running terraform plan...", frames[i%len(frames)])
			time.Sleep(120 * time.Millisecond)
		}
	}
}

var planCmd = &cobra.Command{
	Use:                "plan [terraform plan options]",
	Short:              "Display a formatted Terraform plan",
	Long:               "Runs Terraform plan and displays a clearer, formatted result. Arguments are passed to terraform plan.",
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
			return cmd.Help()
		}
		if err := terraform.ValidatePlanArgs(args); err != nil {
			return err
		}

		stop := make(chan struct{})
		go spin(stop)
		output, err := terraform.RunPlan(args...)
		close(stop)
		if err != nil {
			return err
		}

		plan, err := terraform.ParsePlan(output)
		if err != nil {
			return err
		}

		return displayPlan(plan)
	},
}

var showCmd = &cobra.Command{
	Use:   "show <plan-file|plan.json>",
	Short: "Open a saved Terraform plan or JSON plan",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		output, err := terraform.ReadPlan(args[0])
		if err != nil {
			return err
		}

		plan, err := terraform.ParsePlan(output)
		if err != nil {
			return err
		}

		return displayPlan(plan)
	},
}

func displayPlan(plan terraform.Plan) error {
	program := tea.NewProgram(ui.Model{
		Plan:   plan,
		Screen: ui.PlanScreen,
	})

	_, err := program.Run()
	return err
}

func init() {
	rootCmd.AddCommand(planCmd)
	rootCmd.AddCommand(showCmd)
}
