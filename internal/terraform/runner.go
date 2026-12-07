package terraform

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func RunPlan(args ...string) ([]byte, error) {
	if err := ValidatePlanArgs(args); err != nil {
		return nil, err
	}

	planFile, err := os.CreateTemp("", "tfpretty-*.tfplan")
	if err != nil {
		return nil, fmt.Errorf("create temporary plan file: %w", err)
	}
	planPath := planFile.Name()
	if err := planFile.Close(); err != nil {
		os.Remove(planPath)
		return nil, fmt.Errorf("close temporary plan file: %w", err)
	}
	defer os.Remove(planPath)

	planArgs := append([]string{"plan"}, args...)
	planArgs = append(planArgs, "-out="+planPath)
	planOutput, err := exec.Command("terraform", planArgs...).CombinedOutput()
	if err != nil {
		return nil, terraformCommandError("terraform plan failed", planOutput, err)
	}

	return terraformShow(planPath)
}

// ValidatePlanArgs ensures Terraform cannot overwrite tfpretty's temporary plan artifact.
func ValidatePlanArgs(args []string) error {
	for _, arg := range args {
		if arg == "-out" || strings.HasPrefix(arg, "-out=") {
			return fmt.Errorf("do not pass %q; tfpretty manages its temporary plan file", arg)
		}
	}
	return nil
}

// ReadPlan returns Terraform plan JSON from either a JSON artifact or a saved binary plan.
func ReadPlan(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read plan file %q: %w", path, err)
	}
	if json.Valid(data) {
		return data, nil
	}

	return terraformShow(path)
}

func terraformShow(path string) ([]byte, error) {
	jsonOutput, err := exec.Command("terraform", "show", "-json", path).CombinedOutput()
	if err != nil {
		return nil, terraformCommandError("terraform show failed", jsonOutput, err)
	}

	return jsonOutput, nil
}

func terraformCommandError(prefix string, output []byte, err error) error {
	message := strings.TrimSpace(string(output))
	if message == "" {
		return fmt.Errorf("%s: %w", prefix, err)
	}
	return fmt.Errorf("%s: %w\n%s", prefix, err, message)
}
