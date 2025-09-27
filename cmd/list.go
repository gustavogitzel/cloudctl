package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"

	"cloudctl/pkg/providers/aws"
	"cloudctl/pkg/resources"
)

var listCmd = &cobra.Command{
	Use:   "list [resource-type]",
	Short: "List cloud resources",
	Long:  `List resources across cloud providers. Supported types: instances, buckets`,
	Args:  cobra.ExactArgs(1),
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringP("region", "r", "", "Filter by region")
	listCmd.Flags().StringSliceP("tags", "t", []string{}, "Filter by tags (key=value)")
}

func runList(cmd *cobra.Command, args []string) error {
	resourceType := args[0]
	provider, _ := cmd.Flags().GetString("provider")
	region, _ := cmd.Flags().GetString("region")
	outputFormat, _ := cmd.Flags().GetString("output")

	if provider == "" {
		return fmt.Errorf("provider flag is required (--provider aws|gcp|azure)")
	}

	ctx := context.Background()

	var resourceProvider resources.Provider

	switch provider {
	case "aws":
		if region == "" {
			region = "us-east-1" // default region
		}
		resourceProvider = aws.NewAWSProvider(region)
	default:
		return fmt.Errorf("unsupported provider: %s", provider)
	}

	if err := resourceProvider.Authenticate(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	var resourceList []*resources.Resource
	var err error

	switch resourceType {
	case "instances":
		resourceList, err = resourceProvider.ListInstances(ctx, region)
	case "buckets":
		resourceList, err = resourceProvider.ListStorageBuckets(ctx)
	default:
		return fmt.Errorf("unsupported resource type: %s", resourceType)
	}

	if err != nil {
		return fmt.Errorf("failed to list %s: %w", resourceType, err)
	}

	return displayResources(resourceList, outputFormat)
}

func displayResources(resources []*resources.Resource, format string) error {
	switch strings.ToLower(format) {
	case "table":
		return displayTable(resources)
	case "json":
		return displayJSON(resources)
	default:
		return displayTable(resources)
	}
}

func displayTable(resources []*resources.Resource) error {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"ID", "Name", "Type", "Provider", "Region", "State", "Created"})

	for _, resource := range resources {
		t.AppendRow(table.Row{
			resource.ID,
			resource.Name,
			resource.Type,
			resource.Provider,
			resource.Region,
			resource.State,
			resource.Created.Format("2006-01-02 15:04"),
		})
	}

	t.Render()
	return nil
}

func displayJSON(resources []*resources.Resource) error {
	// This would use json.Marshal and pretty print
	fmt.Println("JSON output not implemented yet")
	return nil
}
