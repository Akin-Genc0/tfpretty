// Command tfpretty runs Terraform plans and displays their resource changes in
// an interactive terminal interface.
//
// Run "tfpretty plan" from an initialized Terraform workspace. Terraform must
// be installed and available on PATH.
package main

import "github.com/Akin-Genc0/tfpretty/cmd"

func main() {
	cmd.Execute()
}
