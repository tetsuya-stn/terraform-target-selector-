package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tetsuya-stn/terraform-target-selector/internal/resource"
)

// SelectResources provides an interactive UI for selecting terraform resources
func SelectResources(resources []string) []string {
	// リソースを種類別にグループ化
	resourceGroups := resource.GroupResourcesByType(resources)
	var groupKeys []string
	for key := range resourceGroups {
		groupKeys = append(groupKeys, key)
	}

	fmt.Println("Available resource types:")
	for i, groupKey := range groupKeys {
		fmt.Printf("[%d] %s (%d resources)\n", i+1, groupKey, len(resourceGroups[groupKey]))
	}
	fmt.Println("[f] Filter resources")
	fmt.Println("[a] Show all resources")
	fmt.Println("[0] All resources (no target)")
	fmt.Println("[q] Quit")

	reader := bufio.NewReader(os.Stdin)
	var selectedResources []string
	var displayedResources []string = resources

	for {
		fmt.Print("\nSelect option (type f to filter, a to show all, 0 for all resources, q to quit): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			if len(selectedResources) > 0 {
				break
			} else {
				fmt.Println("No resources selected yet. Please make a selection or press 0 for all resources.")
				continue
			}
		}

		if input == "q" {
			break
		}

		if input == "0" {
			return []string{}
		}

		if input == "f" {
			displayedResources = filterResources(resources, reader)
			// 結果表示
			fmt.Println("\nFiltered resources:")
			for i, resource := range displayedResources {
				fmt.Printf("[%d] %s\n", i+1, resource)
			}
			continue
		}

		if input == "a" {
			displayedResources = resources
			// すべてのリソースを表示
			fmt.Println("\nAll resources:")
			for i, resource := range displayedResources {
				fmt.Printf("[%d] %s\n", i+1, resource)
			}
			continue
		}

		// リソースタイプが選択された場合
		idx, err := parseInt(input)
		if err == nil && idx >= 1 && idx <= len(groupKeys) {
			groupKey := groupKeys[idx-1]
			fmt.Printf("\nResources of type %s:\n", groupKey)
			groupResources := resourceGroups[groupKey]
			for i, resource := range groupResources {
				fmt.Printf("[%d] %s\n", i+1, resource)
			}

			fmt.Print("\nSelect resources from this type (comma-separated numbers, 'all' for all of this type): ")
			input, _ = reader.ReadString('\n')
			input = strings.TrimSpace(input)

			if input == "all" {
				// このタイプのすべてのリソースを追加
				for _, resource := range groupResources {
					if !contains(selectedResources, resource) {
						selectedResources = append(selectedResources, resource)
					}
				}
			} else {
				// 選択されたリソースを処理
				selections := strings.Split(input, ",")
				for _, sel := range selections {
					sel = strings.TrimSpace(sel)
					if sel == "" {
						continue
					}
					resIdx, err := parseInt(sel)
					if err != nil || resIdx < 1 || resIdx > len(groupResources) {
						fmt.Printf("Invalid selection: %s\n", sel)
						continue
					}
					resource := groupResources[resIdx-1]
					if !contains(selectedResources, resource) {
						selectedResources = append(selectedResources, resource)
					}
				}
			}
		} else {
			// 個別リソース選択
			selections := strings.Split(input, ",")
			for _, sel := range selections {
				sel = strings.TrimSpace(sel)
				if sel == "" {
					continue
				}
				idx, err := parseInt(sel)
				if err != nil || idx < 1 || idx > len(displayedResources) {
					fmt.Printf("Invalid selection: %s\n", sel)
					continue
				}
				resource := displayedResources[idx-1]
				if !contains(selectedResources, resource) {
					selectedResources = append(selectedResources, resource)
				}
			}
		}

		// 現在の選択リソースを表示
		if len(selectedResources) > 0 {
			fmt.Println("\nCurrently selected resources:")
			for i, r := range selectedResources {
				fmt.Printf("%d. %s\n", i+1, r)
			}

			fmt.Println("\nPress Enter to continue with these selections, or make additional selections")
		}
	}

	return selectedResources
}

// リソースをフィルタリング
func filterResources(resources []string, reader *bufio.Reader) []string {
	fmt.Print("Enter filter term: ")
	filter, _ := reader.ReadString('\n')
	filter = strings.TrimSpace(filter)

	if filter == "" {
		return resources
	}

	var filtered []string
	for _, resource := range resources {
		if strings.Contains(strings.ToLower(resource), strings.ToLower(filter)) {
			filtered = append(filtered, resource)
		}
	}

	return filtered
}

// 文字列をintに変換
func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}

// スライスに要素が含まれているかチェック
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
