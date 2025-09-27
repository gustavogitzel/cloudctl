package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"cloudctl/pkg/providers/aws"
	"cloudctl/pkg/resources"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [resource-type] [resource-id]",
	Short: "Delete cloud resources",
	Long:  `Delete resources from cloud providers. Supported types: instance, bucket`,
	Args:  cobra.ExactArgs(2),
	RunE:  runDelete,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolP("force", "f", false, "Force deletion without confirmation")
}

func runDelete(cmd *cobra.Command, args []string) error {
	resourceType := args[0]
	resourceID := args[1]
	provider, _ := cmd.Flags().GetString("provider")
	force, _ := cmd.Flags().GetBool("force")

	if provider == "" {
		return fmt.Errorf("provider flag is required (--provider aws|gcp|azure)")
	}

	if !force {
		fmt.Printf("Are you sure you want to delete %s '%s'? (y/N): ", resourceType, resourceID)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Deletion cancelled")
			return nil
		}
	}

	ctx := context.Background()

	var resourceProvider resources.Provider

	switch provider {
	case "aws":
		resourceProvider = aws.NewAWSProvider("us-east-1") // Default region for delete operations
	default:
		return fmt.Errorf("unsupported provider: %s", provider)
	}

	if err := resourceProvider.Authenticate(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	var err error

	switch resourceType {
	case "instance":
		err = resourceProvider.DeleteInstance(ctx, resourceID)
	case "bucket":
		err = resourceProvider.DeleteStorageBucket(ctx, resourceID)
	default:
		return fmt.Errorf("unsupported resource type: %s", resourceType)
	}

	if err != nil {
		return fmt.Errorf("failed to delete %s: %w", resourceType, err)
	}

	fmt.Printf("✓ Deleted %s: %s\n", resourceType, resourceID)
	return nil
}
