package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/tetsuya-stn/terraform-target-selector/internal/resource"
	"github.com/tetsuya-stn/terraform-target-selector/internal/ui"
)

func main() {
	os.Exit(Run(os.Args))
}

func Run(args []string) int {
	var (
		tfCmd   string
		varFile string
	)

	flag.StringVar(&tfCmd, "cmd", "plan", "Terraform command to run (plan, apply, etc.)")
	flag.StringVar(&varFile, "var-file", "", "Path to terraform.tfvars file")
	flag.Parse()

	resources, err := resource.GetResources()
	if err != nil {
		fmt.Printf("Error fetching resources: %v\n", err)
		return 1
	}

	if len(resources) == 0 {
		fmt.Println("No resources found. Make sure you are in a Terraform project directory.")
		return 1
	}

	// リソースの表示と選択
	selectedResources := ui.SelectResources(resources)

	if len(selectedResources) == 0 {
		fmt.Println("No resources selected. Execute terraform plan.")
		return 0
	}

	generateCommand(selectedResources, tfCmd)
	return 0
}

// terraformコマンドを生成して表示
func generateCommand(selectedResources []string, tfCmd string) {
	args := []string{tfCmd}

	// ターゲットオプションの追加
	for _, resource := range selectedResources {
		args = append(args, "-target '"+resource+"'")
	}

	// コマンドを表示
	cmdStr := "terraform " + strings.Join(args, " ")
	fmt.Printf("\nCommand: %s\n", cmdStr)
}
