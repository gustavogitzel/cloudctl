package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"cloudctl/pkg/providers/aws"
	"cloudctl/pkg/resources"
)

var createCmd = &cobra.Command{
	Use:   "create [resource-type]",
	Short: "Create cloud resources",
	Long:  `Create resources in cloud providers. Supported types: instance, bucket`,
	Args:  cobra.ExactArgs(1),
	RunE:  runCreate,
}

func init() {
	rootCmd.AddCommand(createCmd)

	// Common flags
	createCmd.Flags().StringP("name", "n", "", "Resource name (required)")
	createCmd.Flags().StringP("region", "r", "", "Region to create resource in")
	createCmd.Flags().StringSliceP("tags", "t", []string{}, "Tags to apply (key=value)")

	// Instance-specific flags
	createCmd.Flags().String("instance-type", "t2.micro", "Instance type")
	createCmd.Flags().String("image", "", "Image ID or name")

	// Bucket-specific flags
	createCmd.Flags().Bool("public", false, "Make bucket public")

	createCmd.MarkFlagRequired("name")
}

func runCreate(cmd *cobra.Command, args []string) error {
	resourceType := args[0]
	provider, _ := cmd.Flags().GetString("provider")
	name, _ := cmd.Flags().GetString("name")
	region, _ := cmd.Flags().GetString("region")
	tags, _ := cmd.Flags().GetStringSlice("tags")

	if provider == "" {
		return fmt.Errorf("provider flag is required (--provider aws|gcp|azure)")
	}

	// Parse tags
	tagMap := make(map[string]string)
	for _, tag := range tags {
		parts := strings.SplitN(tag, "=", 2)
		if len(parts) == 2 {
			tagMap[parts[0]] = parts[1]
		}
	}

	ctx := context.Background()

	var resourceProvider resources.Provider

	switch provider {
	case "aws":
		if region == "" {
			region = "us-east-1"
		}
		resourceProvider = aws.NewAWSProvider(region)
	default:
		return fmt.Errorf("unsupported provider: %s", provider)
	}

	if err := resourceProvider.Authenticate(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	var resource *resources.Resource
	var err error

	switch resourceType {
	case "instance":
		instanceType, _ := cmd.Flags().GetString("instance-type")
		image, _ := cmd.Flags().GetString("image")

		if image == "" {
			// Set default AMI for AWS
			if provider == "aws" {
				image = "ami-0c55b159cbfafe1d0" // Amazon Linux 2
			}
		}

		req := &resources.CreateInstanceRequest{
			Name:         name,
			InstanceType: instanceType,
			Image:        image,
			Region:       region,
			Tags:         tagMap,
		}

		resource, err = resourceProvider.CreateInstance(ctx, req)

	case "bucket":
		public, _ := cmd.Flags().GetBool("public")

		req := &resources.CreateBucketRequest{
			Name:   name,
			Region: region,
			Tags:   tagMap,
			Public: public,
		}

		resource, err = resourceProvider.CreateStorageBucket(ctx, req)

	default:
		return fmt.Errorf("unsupported resource type: %s", resourceType)
	}

	if err != nil {
		return fmt.Errorf("failed to create %s: %w", resourceType, err)
	}

	fmt.Printf("✓ Created %s: %s (%s)\n", resourceType, resource.Name, resource.ID)
	return nil
}
